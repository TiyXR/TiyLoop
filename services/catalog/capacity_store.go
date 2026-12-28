package catalog

import (
	"context"
	"crypto/rand"
	"errors"
	"time"

	mysql "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	errCapacityNotFound   = errors.New("catalog: capacity reservation not found")
	errCapacityConflict   = errors.New("catalog: capacity operation conflict")
	errCapacityNotReady   = errors.New("catalog: capacity not ready")
	errCapacityVolumeBusy = errors.New("catalog: capacity volume busy")
	errCapacityFinish     = errors.New("catalog: capacity finish unverified")
)

type capacityReservation struct {
	OperationID          string `gorm:"primaryKey" json:"operationId"`
	ProductID            string `json:"productId"`
	ProjectID            string `json:"-"`
	UserID               int64  `json:"-"`
	RunnerID             string `json:"runnerId"`
	VolumeID             string `json:"-"`
	TemplateID           string `json:"-"`
	BindingRevision      string `json:"bindingRevision"`
	Directory            string `json:"-"`
	AccountRef           string `json:"-"`
	BudgetBytes          uint64 `json:"budgetBytes"`
	State                string `json:"state"`
	Outcome              string `json:"-"`
	ReservedAt           int64  `json:"-"` // Unix microseconds.
	FinishConfirmationID string `gorm:"type:varbinary(128);not null;default:''" json:"-"`
	FinishConfirmedAt    int64  `gorm:"type:bigint;not null;default:0" json:"-"` // Unix microseconds.
}

func (capacityReservation) TableName() string { return "catalog_capacity_reservations" }

type capacityVolume struct {
	RunnerID          string `gorm:"primaryKey"`
	VolumeID          string `gorm:"primaryKey"`
	ActiveOperationID string
	MeasuredAt        int64
	UsedBytes         uint64
}

func (capacityVolume) TableName() string { return "catalog_capacity_volumes" }

type capacityUsage struct {
	measuredAt int64
	usedBytes  uint64
}

func (v capacityVolume) accepts(usage capacityUsage) bool {
	return usage.measuredAt > v.MeasuredAt || usage.measuredAt == v.MeasuredAt && usage.usedBytes == v.UsedBytes
}

func (r capacityReservation) accessible(userID int64, productID, projectID string) bool {
	return r.UserID == userID && r.ProductID == productID && r.ProjectID == projectID
}

func (r capacityReservation) replay(input capacityReservation) error {
	if !r.accessible(input.UserID, input.ProductID, input.ProjectID) {
		return errCapacityNotFound
	}
	if r.RunnerID != input.RunnerID || r.TemplateID != input.TemplateID {
		return errCapacityConflict
	}
	return nil
}

func (s *Store) capacity(ctx context.Context, operationID string) (capacityReservation, error) {
	return findCapacity(s.db.WithContext(ctx), operationID)
}

func findCapacity(db *gorm.DB, operationID string) (capacityReservation, error) {
	var row capacityReservation
	err := db.Where("operation_id = ?", operationID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = errCapacityNotFound
	}
	return row, err
}

func lockCapacityVolume(tx *gorm.DB, row capacityReservation) (capacityVolume, error) {
	var volume capacityVolume
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("runner_id = ? AND volume_id = ?", row.RunnerID, row.VolumeID).Take(&volume).Error
	return volume, err
}

func lockCapacityProduct(tx *gorm.DB, row capacityReservation) (productRecord, error) {
	var product productRecord
	err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("id = ?", row.ProductID).Take(&product).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || err == nil && referenceID(product.ProjectID) != row.ProjectID {
		err = errCapacityNotReady
	}
	return product, err
}

func verifyCapacityBinding(tx *gorm.DB, row capacityReservation, repositoryID string) error {
	product, err := lockCapacityProduct(tx, row)
	if err != nil {
		return err
	}
	if referenceID(product.RepositoryID) != repositoryID {
		return errCapacityNotReady
	}
	var binding bindingRecord
	err = tx.Clauses(clause.Locking{Strength: "SHARE"}).
		Where("user_id = ? AND runner_id = ?", row.UserID, row.RunnerID).Take(&binding).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errCapacityNotReady
	}
	return err
}

func (s *Store) reserveCapacity(ctx context.Context, input capacityReservation, repositoryID string, refresh func() (capacityUsage, error)) (capacityReservation, bool, error) {
	var result capacityReservation
	created := false
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		volume := capacityVolume{RunnerID: input.RunnerID, VolumeID: input.VolumeID}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&volume).Error; err != nil {
			return err
		}
		volume, err := lockCapacityVolume(tx, input)
		if err != nil {
			return err
		}
		result, err = findCapacity(tx, input.OperationID)
		switch {
		case err == nil:
			return result.replay(input)
		case !errors.Is(err, errCapacityNotFound):
			return err
		case volume.ActiveOperationID != "":
			return errCapacityVolumeBusy
		}
		if err := verifyCapacityBinding(tx, input, repositoryID); err != nil {
			return err
		}
		usage, err := refresh()
		if err != nil {
			return err
		}
		if !volume.accepts(usage) {
			return errCapacityNotReady
		}
		input.State, input.ReservedAt = "held", time.Now().UnixMicro()
		if err := tx.Create(&input).Error; err != nil {
			return err
		}
		if err := tx.Model(&volume).Update("active_operation_id", input.OperationID).Error; err != nil {
			return err
		}
		result, created = input, true
		return nil
	})
	var duplicate *mysql.MySQLError
	if errors.As(err, &duplicate) && duplicate.Number == 1062 {
		// The same operation can race across two different volume rows.
		result, err = s.capacity(ctx, input.OperationID)
		if err == nil {
			err = result.replay(input)
		}
	}
	return result, created, err
}

func (r capacityReservation) checkFinish(input capacityFinishRequest) error {
	switch r.State {
	case "held":
		if input.Phase == "confirm" && r.FinishConfirmationID == "" && r.FinishConfirmedAt == 0 && r.Outcome == "" {
			return nil
		}
	case "finishing", "finished":
		if r.FinishConfirmationID == "" || r.FinishConfirmedAt <= r.ReservedAt {
			return errCapacityFinish
		}
		if r.Outcome != input.Outcome || input.Phase == "settle" && r.FinishConfirmationID != input.ConfirmationID {
			return errCapacityConflict
		}
		return nil
	}
	return errCapacityFinish
}

func (s *Store) finishCapacity(ctx context.Context, original capacityReservation, input capacityFinishRequest, reconcile func(capacityReservation) (capacityUsage, error)) (capacityReservation, error) {
	var result capacityReservation
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		volume, err := lockCapacityVolume(tx, original)
		if err != nil {
			return err
		}
		result, err = findCapacity(tx, original.OperationID)
		if err != nil {
			return err
		}
		if err := result.checkFinish(input); err != nil {
			return err
		}
		if result.State == "finished" {
			return nil
		}
		if volume.ActiveOperationID != result.OperationID {
			return errCapacityFinish
		}
		if result.State == "finishing" && input.Phase == "confirm" {
			return nil
		}
		if _, err := lockCapacityProduct(tx, result); err != nil {
			return err
		}
		if input.Phase == "confirm" {
			confirmedAt := time.Now().UnixMicro()
			if confirmedAt <= result.ReservedAt {
				return errCapacityFinish
			}
			confirmationID := rand.Text()
			if err := tx.Model(&result).Updates(map[string]any{
				"state": "finishing", "outcome": input.Outcome,
				"finish_confirmation_id": confirmationID, "finish_confirmed_at": confirmedAt,
			}).Error; err != nil {
				return err
			}
			result.State, result.Outcome = "finishing", input.Outcome
			result.FinishConfirmationID, result.FinishConfirmedAt = confirmationID, confirmedAt
			return nil
		}
		usage, err := reconcile(result)
		if err != nil {
			return err
		}
		if usage.measuredAt <= result.FinishConfirmedAt || !volume.accepts(usage) {
			return errCapacityFinish
		}
		if err := tx.Model(&result).Update("state", "finished").Error; err != nil {
			return err
		}
		if err := tx.Model(&volume).Updates(map[string]any{
			"active_operation_id": "", "measured_at": usage.measuredAt, "used_bytes": usage.usedBytes,
		}).Error; err != nil {
			return err
		}
		result.State = "finished"
		return nil
	})
	return result, err
}
