package catalog

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrProductImportConflict = errors.New("catalog: existing product differs from approved import")

// ProductRegistration describes an existing, approved product association.
type ProductRegistration struct {
	ID, Name, ProjectID, RepositoryID string
}

type productRecord struct {
	ID, Name     string
	ProjectID    *string `gorm:"column:native_project_id"`
	RepositoryID *string `gorm:"column:native_repository_id"`
}

func (productRecord) TableName() string { return "catalog_products" }

type bindingRecord struct {
	UserID   int64  `gorm:"primaryKey;autoIncrement:false"`
	RunnerID string `gorm:"primaryKey"`
}

func (bindingRecord) TableName() string { return "catalog_development_bindings" }

type defaultRecord struct {
	UserID   int64 `gorm:"primaryKey;autoIncrement:false"`
	RunnerID string
}

func (defaultRecord) TableName() string { return "catalog_personal_defaults" }

// Store owns Catalog's tables. Give it a handle connected to the Catalog database.
type Store struct{ db *gorm.DB }

func NewStore(db *gorm.DB) *Store { return &Store{db: db} }

func (s *Store) products(ctx context.Context) ([]productRecord, error) {
	var items []productRecord
	err := s.db.WithContext(ctx).Order("id").Find(&items).Error
	return items, err
}

func (s *Store) product(ctx context.Context, id string) (productRecord, error) {
	var row productRecord
	err := s.db.WithContext(ctx).Take(&row, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = ErrProductNotFound
	}
	return row, err
}

func (s *Store) importProduct(ctx context.Context, input ProductRegistration) error {
	row := productRecord{ID: input.ID, Name: input.Name, ProjectID: &input.ProjectID, RepositoryID: &input.RepositoryID}
	if err := s.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
		return err
	}
	stored, err := s.product(ctx, input.ID)
	if err != nil {
		return err
	}
	if !stored.matches(input) {
		return ErrProductImportConflict
	}
	return nil
}

func (p productRecord) matches(input ProductRegistration) bool {
	return p.ID == input.ID && p.Name == input.Name && referenceID(p.ProjectID) == input.ProjectID && referenceID(p.RepositoryID) == input.RepositoryID
}

func (s *Store) bindings(ctx context.Context, userID int64) ([]string, string, error) {
	var rows []struct {
		RunnerID  string
		IsDefault bool
	}
	err := s.db.WithContext(ctx).Table("catalog_development_bindings AS b").
		Select("b.runner_id, d.runner_id IS NOT NULL AS is_default").
		Joins("LEFT JOIN catalog_personal_defaults AS d ON d.user_id = b.user_id AND d.runner_id = b.runner_id").
		Where("b.user_id = ?", userID).Order("b.runner_id").Scan(&rows).Error
	if err != nil {
		return nil, "", err
	}
	ids := make([]string, 0, len(rows))
	var defaultID string
	for _, row := range rows {
		ids = append(ids, row.RunnerID)
		if row.IsDefault {
			defaultID = row.RunnerID
		}
	}
	return ids, defaultID, nil
}

func (s *Store) saveBinding(ctx context.Context, userID int64, runnerID string, makeDefault bool) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return saveBindingRows(tx, userID, runnerID, makeDefault)
	})
}

func (s *Store) enroll(ctx context.Context, userID int64, product ProductRegistration, runnerID string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := (&Store{db: tx}).importProduct(ctx, product); err != nil {
			return err
		}
		return saveBindingRows(tx, userID, runnerID, true)
	})
}

func saveBindingRows(db *gorm.DB, userID int64, runnerID string, makeDefault bool) error {
	row := bindingRecord{UserID: userID, RunnerID: runnerID}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil || !makeDefault {
		return err
	}
	preference := defaultRecord(row)
	return db.Clauses(clause.OnConflict{DoUpdates: clause.AssignmentColumns([]string{"runner_id"})}).
		Create(&preference).Error
}

func referenceID(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
