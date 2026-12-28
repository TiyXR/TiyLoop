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
	} {
		if err := db.Exec(statement).Error; err != nil {
			return err
		}
	}
	return nil
}
