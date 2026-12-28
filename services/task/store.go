package task

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var errMissing = errors.New("task not found")

type record struct {
	ID        string `gorm:"type:varbinary(36);primaryKey"`
	Actor     string `gorm:"type:varbinary(128);not null;uniqueIndex:submission"`
	ProductID string `gorm:"type:varbinary(128);not null;uniqueIndex:submission"`
	Key       string `gorm:"type:varbinary(128);not null;uniqueIndex:submission"`
	Revision  uint64 `gorm:"not null"`
	Data      data   `gorm:"type:json;serializer:json;not null"`
}

type data struct {
	Request          Input
	Status           string
	Blocker          string
	Result           *Result
	Phase            string
	ExecutionEnd     string `json:",omitempty"`
	Scope            Selection
	Plan             ReadOnlyPlan
	IssueID          string
	NativeTaskID     string
	RunID            string
	RunRevision      int
	ResultArtifactID string
	ResultAttempt    int
	CheckedAt        *time.Time
	NextCheck        time.Time
}

type storage interface {
	find(context.Context, string) (record, error)
	findSubmission(context.Context, string, string, string) (record, error)
	create(context.Context, record) (record, error)
	replace(context.Context, record) (bool, error)
}

// Store owns only Task records. Use a handle connected to the Task database.
type Store struct{ db *gorm.DB }

func NewStore(db *gorm.DB) *Store { return &Store{db: db} }

func (s *Store) Migrate(ctx context.Context) error {
	return s.db.WithContext(ctx).AutoMigrate(&record{})
}

func (s *Store) find(ctx context.Context, id string) (record, error) {
	var row record
	err := s.db.WithContext(ctx).Take(&row, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return record{}, errMissing
	}
	return row, err
}

func (s *Store) findSubmission(ctx context.Context, actor, product, key string) (record, error) {
	var row record
	err := s.db.WithContext(ctx).Where("`actor` = ? AND `product_id` = ? AND `key` = ?", actor, product, key).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return record{}, errMissing
	}
	return row, err
}

func (s *Store) create(ctx context.Context, row record) (record, error) {
	db := s.db.WithContext(ctx)
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
		return record{}, err
	}
	return s.findSubmission(ctx, row.Actor, row.ProductID, row.Key)
}

func (s *Store) replace(ctx context.Context, row record) (bool, error) {
	result := s.db.WithContext(ctx).Model(&record{}).
		Where("id = ? AND revision = ?", row.ID, row.Revision).
		Select("Data", "Revision").
		Updates(record{Data: row.Data, Revision: row.Revision + 1})
	return result.RowsAffected == 1, result.Error
}
