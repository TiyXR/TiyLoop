package main

import (
	"context"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
)

// Requires a migrated, empty test schema and two independently granted accounts.
func TestReleaseMySQL84(t *testing.T) {
	schema := os.Getenv("TIYLOOP_RELEASE_TEST_MYSQL_SCHEMA")
	setupDSN := os.Getenv("TIYLOOP_RELEASE_TEST_MYSQL_DSN")
	runtimeDSN := os.Getenv("TIYLOOP_RELEASE_TEST_MYSQL_RUNTIME_DSN")
	if schema == "" && setupDSN == "" && runtimeDSN == "" {
		t.Skip("opt in with the schema, setup DSN, and runtime DSN")
	}
	if setupDSN == "" || runtimeDSN == "" || len(schema) > 64 || !regexp.MustCompile(`^tiyloop_release_test_[a-z0-9_]+$`).MatchString(schema) {
		t.Fatal("require both DSNs and an isolated tiyloop_release_test_ schema")
	}
	parse := func(dsn string) *driver.Config {
		t.Helper()
		cfg, err := driver.ParseDSN(dsn)
		if err != nil || cfg.DBName != schema || cfg.MultiStatements || cfg.User == "" {
			t.Fatal("require a named account and matching test schema with multiStatements disabled")
		}
		return cfg
	}
	setupCfg, runtimeCfg := parse(setupDSN), parse(runtimeDSN)
	if setupCfg.Net != runtimeCfg.Net || setupCfg.Addr != runtimeCfg.Addr || setupCfg.User == runtimeCfg.User {
		t.Fatal("require the same MySQL endpoint and separate setup and runtime accounts")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	connect := func(cfg *driver.Config) (store, string) {
		t.Helper()
		db, err := open(cfg.Clone())
		if err != nil {
			t.Fatal("could not open Release test database")
		}
		pool, err := db.DB()
		if err != nil {
			t.Fatal("no connection pool")
		}
		t.Cleanup(func() { _ = pool.Close() })
		db = db.WithContext(ctx)
		var selected, v, account string
		if db.Raw("SELECT DATABASE()").Scan(&selected).Error != nil || selected != schema ||
			db.Raw("SELECT VERSION()").Scan(&v).Error != nil || !strings.HasPrefix(v, "8.4.") ||
			db.Raw("SELECT CURRENT_USER()").Scan(&account).Error != nil || account == "" || strings.HasPrefix(account, "@") {
			t.Fatal("require the named account on the MySQL 8.4 test database")
		}
		return store{db}, account
	}
	setup, setupAccount := connect(setupCfg)
	a, runtimeAccount := connect(runtimeCfg)
	b, secondAccount := connect(runtimeCfg)
	if runtimeAccount == setupAccount || secondAccount != runtimeAccount {
		t.Fatal("both runtime connections must authenticate as the separate runtime account")
	}

	var n int64
	if setup.db.Model(&line{}).Count(&n).Error != nil || n != 0 ||
		setup.db.Model(&write{}).Count(&n).Error != nil || n != 0 {
		t.Fatal("expected both Release tables migrated and empty before seeding")
	}
	// The DB checks privileges even though these statements match no rows.
	for _, probe := range []struct{ privilege, sql string }{
		{"INSERT", "INSERT INTO maintenance_lines SELECT * FROM maintenance_lines WHERE 1=0"},
		{"UPDATE", "UPDATE maintenance_lines SET start_version = '0.0.0.0' WHERE 1=0"},
		{"DELETE", "DELETE FROM maintenance_lines WHERE 1=0"},
	} {
		var denied *driver.MySQLError
		err := a.db.Exec(probe.sql).Error
		if !errors.As(err, &denied) || (denied.Number != 1142 && denied.Number != 1143) {
			t.Fatalf("expected runtime account to lack %s on maintenance_lines", probe.privilege)
		}
	}
	lines := fixtures()
	if setup.db.Create(&lines).Error != nil {
		t.Fatal("could not provision test lines")
	}
	exercise(t, handler(a), handler(b))
	if b.db.Model(&write{}).Count(&n).Error != nil || n != 5 {
		t.Fatal("unexpected operation history")
	}
	if b.db.Model(&write{}).Where("active = 1").Count(&n).Error != nil || n != 3 {
		t.Fatal("expected one holder per test line")
	}
	duplicate := write{OperationID: "duplicate", ProductID: "p", MaintenanceLine: "1.2.3", Active: new(true)}
	var mysqlErr *driver.MySQLError
	if err := b.db.Create(&duplicate).Error; !errors.As(err, &mysqlErr) || mysqlErr.Number != 1062 {
		t.Fatal("unique index allowed a second holder")
	}
}
