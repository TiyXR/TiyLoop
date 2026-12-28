package catalog

import (
	"context"
	"errors"
)

// Migrate explicitly installs the additive Catalog schema on MySQL 8.4.
// It is separate from handler construction and runtime access.
func (s *Store) Migrate(ctx context.Context) error {
	if s == nil || s.db == nil || s.db.Config == nil || s.db.Dialector == nil || s.db.Dialector.Name() != "mysql" {
		return errors.New("catalog: migration requires a Catalog MySQL database")
	}
	db := s.db.WithContext(ctx)
	for _, statement := range []string{
		`CREATE TABLE IF NOT EXISTS catalog_products (
			id VARBINARY(128) NOT NULL PRIMARY KEY,
			name VARCHAR(128) NOT NULL,
			native_project_id VARBINARY(128) NULL,
			native_repository_id VARBINARY(128) NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS catalog_development_bindings (
			user_id BIGINT NOT NULL,
			runner_id VARBINARY(128) NOT NULL,
			PRIMARY KEY (user_id, runner_id)
		) ENGINE=InnoDB`,
		`CREATE TABLE IF NOT EXISTS catalog_personal_defaults (
			user_id BIGINT NOT NULL PRIMARY KEY,
			runner_id VARBINARY(128) NOT NULL,
			CONSTRAINT catalog_default_own_binding FOREIGN KEY (user_id, runner_id)
				REFERENCES catalog_development_bindings (user_id, runner_id)
		) ENGINE=InnoDB`,
		`CREATE TABLE IF NOT EXISTS catalog_capacity_volumes (
			runner_id VARBINARY(128) NOT NULL,
			volume_id VARBINARY(128) NOT NULL,
			active_operation_id VARBINARY(128) NOT NULL,
			measured_at BIGINT NOT NULL,
			used_bytes BIGINT UNSIGNED NOT NULL,
			PRIMARY KEY (runner_id, volume_id)
		) ENGINE=InnoDB`,
		`CREATE TABLE IF NOT EXISTS catalog_capacity_reservations (
			operation_id VARBINARY(128) NOT NULL PRIMARY KEY,
			product_id VARBINARY(128) NOT NULL,
			project_id VARBINARY(128) NOT NULL,
			user_id BIGINT NOT NULL,
			runner_id VARBINARY(128) NOT NULL,
			volume_id VARBINARY(128) NOT NULL,
			template_id VARBINARY(128) NOT NULL,
			binding_revision VARBINARY(128) NOT NULL,
			directory BLOB NOT NULL,
			account_ref BLOB NOT NULL,
			budget_bytes BIGINT UNSIGNED NOT NULL,
			state VARBINARY(16) NOT NULL,
			outcome VARBINARY(16) NOT NULL,
			reserved_at BIGINT NOT NULL,
			finish_confirmation_id VARBINARY(128) NOT NULL DEFAULT '',
			finish_confirmed_at BIGINT NOT NULL DEFAULT 0
		) ENGINE=InnoDB`,
	} {
		if err := db.Exec(statement).Error; err != nil {
			return err
		}
	}
	migrator := db.Migrator()
	for _, field := range []string{"FinishConfirmationID", "FinishConfirmedAt"} {
		if !migrator.HasColumn(&capacityReservation{}, field) {
			if err := migrator.AddColumn(&capacityReservation{}, field); err != nil {
				return err
			}
		}
	}
	return nil
}
