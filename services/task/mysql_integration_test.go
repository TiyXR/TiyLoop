package task

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
	mysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var taskTestSchema = regexp.MustCompile(`^tiyloop_task_test_[a-z0-9_]+$`)

func TestTaskMySQL84(t *testing.T) {
	dsn := os.Getenv("TIYLOOP_TASK_TEST_MYSQL_DSN")
	schema := os.Getenv("TIYLOOP_TASK_TEST_MYSQL_SCHEMA")
	if dsn == "" && schema == "" {
		t.Skip("set both Task test MySQL variables to opt in")
	}
	cfg, err := driver.ParseDSN(dsn)
	if dsn == "" || err != nil || !taskTestSchema.MatchString(schema) || len(schema) > 64 ||
		cfg.DBName != schema || cfg.MultiStatements {
		t.Fatal("use a matching, isolated tiyloop_task_test_ schema with multiStatements disabled")
	}
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 5 * time.Second
	cfg.WriteTimeout = 5 * time.Second

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db, connection := openTaskTestMySQL(t, cfg, schema, ctx)
	var objects int
	if err := db.Raw("SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE()").Scan(&objects).Error; err != nil || objects != 0 {
		t.Fatal("expected an empty Task test database before migration")
	}
	store := NewStore(db)
	if err := store.Migrate(ctx); err != nil {
		t.Fatal("cannot migrate the Task test database")
	}

	fixture := newFixture(t)
	fixture.source = "demo"
	fixture.bobCanDevelop.Store(true)
	api := NewHandler(store, fixture.settings)
	const key = "task-mysql-84"
	created := readView(t, perform(api, "alice", "POST", submission, key, sample), http.StatusCreated)
	if created.ID == "" || created.URL != taskURL(created.ID) ||
		created.Status != "blocked" || created.Blocker != "upstream_unavailable" {
		t.Fatalf("expected a saved Task with native execution blocked: %+v", created)
	}
	repeated := readView(t, perform(api, "alice", "POST", submission, key, sample), http.StatusOK)
	if !reflect.DeepEqual(created, repeated) {
		t.Fatalf("same-key submission did not return the stored Task: %+v", repeated)
	}
	changed := strings.Replace(sample, "检查乙", "其他条件", 1)
	if resp := perform(api, "alice", "POST", submission, key, changed); resp.Code != http.StatusConflict ||
		strings.TrimSpace(resp.Body.String()) != `{"code":"submission_key_conflict"}` {
		t.Fatalf("changed same-key submission: HTTP %d %s", resp.Code, resp.Body)
	}

	if err := connection.Close(); err != nil {
		t.Fatal("cannot close the initial Task database connection")
	}
	// Reopen a fresh connection pool and handler without rerunning migration.
	db, _ = openTaskTestMySQL(t, cfg, schema, ctx)
	api = NewHandler(NewStore(db), fixture.settings)
	for _, got := range []view{
		readView(t, perform(api, "alice", "GET", created.URL, "", ""), http.StatusOK),
		readView(t, perform(api, "alice", "POST", submission, key, recoverBody), http.StatusOK),
	} {
		if !reflect.DeepEqual(created, got) {
			t.Fatalf("reopened Task differs from the saved Task: %+v", got)
		}
	}
	for _, body := range []string{recoverBody, continueBody} {
		if resp := perform(api, "bob", "POST", submission, key, body); resp.Code != http.StatusNotFound ||
			strings.TrimSpace(resp.Body.String()) != `{"code":"task_not_found"}` {
			t.Fatalf("another actor could recover the Task: HTTP %d %s", resp.Code, resp.Body)
		}
	}
	if resp := perform(api, "denied", "GET", created.URL, "", ""); resp.Code != http.StatusNotFound {
		t.Fatalf("reader without product access saw the Task: HTTP %d", resp.Code)
	}

	var rows int64
	if err := db.Model(&record{}).Count(&rows).Error; err != nil || rows != 1 {
		t.Fatal("expected exactly one Task record in MySQL")
	}
	if fixture.creates.Load() != 0 || fixture.preflights.Load() != 0 ||
		fixture.dispatches.Load() != 0 || fixture.nativeReads.Load() != 0 {
		t.Fatal("Task persistence fixture called LoopForge")
	}
}

func openTaskTestMySQL(t *testing.T, cfg *driver.Config, schema string, ctx context.Context) (*gorm.DB, *sql.DB) {
	t.Helper()
	db, err := gorm.Open(mysql.New(mysql.Config{DSNConfig: cfg.Clone(), SkipInitializeWithVersion: true}),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("cannot open the Task test database")
	}
	connection, err := db.DB()
	if err != nil {
		t.Fatal("cannot access the Task database connection")
	}
	t.Cleanup(func() { _ = connection.Close() })

	db = db.WithContext(ctx)
	var version, selected string
	if db.Raw("SELECT VERSION()").Scan(&version).Error != nil || !strings.HasPrefix(version, "8.4.") ||
		db.Raw("SELECT DATABASE()").Scan(&selected).Error != nil || selected != schema {
		t.Fatal("expected the specified MySQL 8.4 Task test database")
	}
	return db, connection
}
