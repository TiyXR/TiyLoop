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

// Requires a separately provisioned, empty test schema. No production DSN,
// automatic schema creation, data deletion, or network fallback.
func TestReleaseMySQL84(t *testing.T) {
	dsn, schema := os.Getenv("TIYLOOP_RELEASE_TEST_MYSQL_DSN"), os.Getenv("TIYLOOP_RELEASE_TEST_MYSQL_SCHEMA")
	if dsn == "" && schema == "" {
		t.Skip("opt in with both Release test database variables")
	}
	cfg, err := driver.ParseDSN(dsn)
	if err != nil || cfg.DBName != schema || cfg.MultiStatements || len(schema) > 64 || !regexp.MustCompile(`^tiyloop_release_test_[a-z0-9_]+$`).MatchString(schema) {
		t.Fatal("require matching isolated tiyloop_release_test_ schema and multiStatements disabled")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	connect := func() store {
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
		var selected, v string
		if db.Raw("SELECT DATABASE()").Scan(&selected).Error != nil || selected != schema ||
			db.Raw("SELECT VERSION()").Scan(&v).Error != nil || !strings.HasPrefix(v, "8.4.") {
			t.Fatal("require the named MySQL 8.4 test database")
		}
		return store{db}
	}
	a, b := connect(), connect()
	var n int64
	if a.db.Raw("SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA=DATABASE()").Scan(&n).Error != nil || n != 0 {
		t.Fatal("expected an empty test database before migration")
	}
	if a.migrate(ctx) != nil {
		t.Fatal("cannot migrate Release test schema")
	}
	lines := fixtures()
	if a.db.Create(&lines).Error != nil {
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
