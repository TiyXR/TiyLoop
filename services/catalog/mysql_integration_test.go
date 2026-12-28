package catalog

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
	mysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestCatalogMySQL84(t *testing.T) {
	dsn, schema := os.Getenv("TIYLOOP_CATALOG_TEST_MYSQL_DSN"), os.Getenv("TIYLOOP_CATALOG_TEST_MYSQL_SCHEMA")
	if dsn == "" && schema == "" {
		t.Skip("set both Catalog test MySQL variables to opt in")
	}
	cfg, err := driver.ParseDSN(dsn)
	if err != nil || !strings.HasPrefix(schema, "tiyloop_catalog_test_") || !productSegment(schema) ||
		len(schema) > 64 || cfg.DBName != schema || cfg.MultiStatements {
		t.Fatal("use a matching, isolated tiyloop_catalog_test_ schema with multiStatements disabled")
	}
	cfg.Timeout = 5 * time.Second
	db, err := gorm.Open(mysql.New(mysql.Config{DSNConfig: cfg, SkipInitializeWithVersion: true}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal("cannot open Catalog test database")
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db = db.WithContext(ctx)

	var version, selected string
	var objects int
	if db.Raw("SELECT VERSION()").Scan(&version).Error != nil || !strings.HasPrefix(version, "8.4.") ||
		db.Raw("SELECT DATABASE()").Scan(&selected).Error != nil || selected != schema ||
		db.Raw("SELECT COUNT(*) FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE()").Scan(&objects).Error != nil || objects != 0 {
		t.Fatal("expected an empty MySQL 8.4 Catalog test database before migration")
	}
	store := NewStore(db)
	if err := store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}

	upstream := catalogMySQLNative(t)
	c := NewStoredCatalog(store, upstream)
	first := Caller{UserID: 11, LoopForgeSession: firstSession}
	second := Caller{UserID: 22, LoopForgeSession: secondSession}
	input := ProductRegistration{ID: "demo", Name: "持久化产品", ProjectID: "development", RepositoryID: "repository"}
	approve := func(context.Context, int64, ProductRegistration) error { return nil }
	verify := func(context.Context, int64, string) error { return nil }
	for range 2 {
		if err := c.ImportProduct(ctx, first, input, approve); err != nil {
			t.Fatal(err)
		}
		if err := c.SavePersonalBinding(ctx, first, "offline", true, verify); err != nil {
			t.Fatal(err)
		}
	}
	conflicting := input
	conflicting.Name = "不同记录"
	if err := c.ImportProduct(ctx, first, conflicting, approve); !errors.Is(err, ErrProductImportConflict) {
		t.Fatalf("conflicting import: %v", err)
	}
	if err := c.SavePersonalBinding(ctx, second, "other", true, verify); err != nil {
		t.Fatal(err)
	}
	var fk *driver.MySQLError
	if err := db.Create(&defaultRecord{UserID: 99, RunnerID: "offline"}).Error; !errors.As(err, &fk) || fk.Number != 1452 {
		t.Fatalf("expected composite foreign key rejection, got %v", err)
	}

	rollback := errors.New("test default write failure")
	const callback = "catalog:test_default_rollback"
	if err := db.Callback().Create().Before("gorm:create").Register(callback, func(tx *gorm.DB) {
		if tx.Statement.Table == "catalog_personal_defaults" {
			tx.AddError(rollback)
		}
	}); err != nil {
		t.Fatal(err)
	}
	err = c.SavePersonalBinding(ctx, first, "unverified", true, verify)
	if removeErr := db.Callback().Create().Remove(callback); removeErr != nil {
		t.Fatal(removeErr)
	}
	if !errors.Is(err, rollback) {
		t.Fatalf("expected atomic binding write failure, got %v", err)
	}

	rebuiltStore := NewStore(db)
	if err := rebuiltStore.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	rebuilt := NewStoredCatalog(rebuiltStore, upstream)
	if got := browserProducts(t, rebuilt, 200); got != `{"products":[{"id":"demo","name":"持久化产品"}],"actorId":"11"}` {
		t.Fatalf("persistent products: %s", got)
	}
	for _, tc := range []struct{ token, id, denied string }{
		{firstSession, "offline", "unverified"},
		{secondSession, "other", "offline"},
	} {
		resolve := func(*http.Request) (Caller, error) {
			if tc.token == firstSession {
				return first, nil
			}
			return second, nil
		}
		// The same mounts run against the persisted store, with a test-only trusted resolver.
		resp := perform(t, rebuilt.DevelopmentHandler(resolve), contextPath, 200)
		body := resp.Body.String()
		if !strings.Contains(body, `"defaultMachineId":"`+tc.id+`"`) || strings.Contains(body, `"id":"`+tc.denied+`"`) ||
			strings.Contains(body, `"state":"selectable"`) {
			t.Fatalf("persistent personal projection: %s", body)
		}
	}
}

func catalogMySQLNative(t *testing.T) *LoopForge {
	t.Helper()
	return browserNative(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.RequestURI() {
		case currentSessionPath:
			cookie, err := r.Cookie(authCookieName)
			if err != nil {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			switch cookie.Value {
			case firstSession:
				writeBrowserIdentity(w, 11)
			case secondSession:
				writeBrowserIdentity(w, 22)
			default:
				w.WriteHeader(http.StatusUnauthorized)
			}
		case "/api/runners?mine=1":
			_, _ = w.Write([]byte(runnersJSON))
		case "/api/projects":
			_, _ = w.Write([]byte("[" + projectJSON + "]"))
		default:
			serveFixture(w, r)
		}
	})
}

func TestCatalogMySQLBrowserFixture(t *testing.T) {
	project, repo := "development", "repository"
	store := &memoryCatalog{
		rows:     []productRecord{{ID: "demo", Name: "持久化产品", ProjectID: &project, RepositoryID: &repo}},
		ids:      map[int64][]string{11: {"offline"}, 22: {"other"}},
		defaults: map[int64]string{11: "offline", 22: "other"},
	}
	c := &StoredCatalog{store: store, upstream: catalogMySQLNative(t)}
	if got := browserProducts(t, c, 200); got != `{"products":[{"id":"demo","name":"持久化产品"}],"actorId":"11"}` {
		t.Fatalf("fixture product list: %s", got)
	}
	for _, tc := range []struct{ token, want, other string }{
		{firstSession, "offline", "other"},
		{secondSession, "other", "offline"},
	} {
		resp := browserRequest(t, c.BrowserHandler(), "agentflow_user="+tc.token, 200)
		body := resp.Body.String()
		if !strings.Contains(body, `"defaultMachineId":"`+tc.want+`"`) || strings.Contains(body, `"id":"`+tc.other+`"`) {
			t.Fatalf("fixture returned the wrong personal binding: %s", body)
		}
	}
}
