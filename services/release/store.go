package main

import (
	"context"
	"errors"

	driver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type store struct{ db *gorm.DB }

func (line) TableName() string  { return "maintenance_lines" }
func (write) TableName() string { return "line_writes" }

func (s store) migrate(ctx context.Context) error {
	return s.db.WithContext(ctx).Set("gorm:table_options", "ENGINE=InnoDB").AutoMigrate(&line{}, &write{})
}

func (s store) read(ctx context.Context, k key) (write, error) {
	var w write
	err := s.db.WithContext(ctx).Take(&w, "product_id = ? AND maintenance_line = ? AND operation_id = ?", k.product, k.line, k.operation).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return write{}, problem{Code: "operation_not_found"}
	}
	return w, err
}

func (s store) apply(ctx context.Context, c change) (result write, created bool, err error) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// First read is a locking read. Same-line contenders establish their
		// snapshot only after the previous transaction has committed.
		var l line
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Take(&l, "product_id = ? AND maintenance_line = ?", c.product, c.line).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return problem{Code: "line_not_found"}
		}
		if err != nil {
			return err
		}
		var old, holder write
		if err = tx.Where("operation_id = ?", c.operation).Limit(1).Find(&old).Error; err != nil {
			return err
		}
		if err = tx.Where("product_id = ? AND maintenance_line = ? AND active = 1", c.product, c.line).Limit(1).Find(&holder).Error; err != nil {
			return err
		}

		result, err = c.decide(l, old, holder)
		if err != nil {
			return err
		}
		if old.OperationID == "" {
			created = true
			err = tx.Create(&result).Error
			var duplicate *driver.MySQLError
			if errors.As(err, &duplicate) && duplicate.Number == 1062 {
				return problem{Code: "operation_conflict"}
			}
			return err
		}
		if old.Finish != nil || result.Finish == nil {
			return nil
		}
		update := tx.Model(&write{}).
			Where("product_id = ? AND maintenance_line = ? AND operation_id = ? AND task_id = ? AND active = 1 AND finish IS NULL", c.product, c.line, c.operation, c.finish.TaskID).
			Select("Active", "Finish").Updates(&result)
		if update.Error != nil {
			return update.Error
		}
		if update.RowsAffected != 1 {
			return problem{Code: "finish_conflict"}
		}
		return nil
	})
	return
}
