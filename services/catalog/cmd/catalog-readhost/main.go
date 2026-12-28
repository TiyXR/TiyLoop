package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	driver "github.com/go-sql-driver/mysql"
	mysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"tiyloop/services/catalog"
)

type config struct {
	address           string
	database          *driver.Config
	upstream          *catalog.LoopForge
	taskTLS           *tls.Config
	enrollment        *catalog.EnrollmentApproval
	readinessFile     string
	capacityProductID string
}

func configure(getenv func(string) string) (config, error) {
	var taskTLS *tls.Config
	var enrollment *catalog.EnrollmentApproval
	defaultListen := "127.0.0.1:8082"
	switch getenv("TIYLOOP_CATALOG_READHOST_MODE") {
	case "", "browser":
	case "task-internal":
		var err error
		taskTLS, err = loadTaskTLS(getenv)
		if err != nil {
			return config{}, err
		}
		defaultListen = "127.0.0.1:8084"
	case "enrollment":
		approval, err := configureEnrollment(getenv)
		if err != nil {
			return config{}, err
		}
		enrollment = &approval
		defaultListen = "127.0.0.1:8085"
	default:
		return config{}, errors.New("catalog: host mode must be browser, task-internal, or enrollment")
	}

	address := getenv("TIYLOOP_CATALOG_READHOST_LISTEN")
	if address == "" {
		address = defaultListen
	}
	database, err := driver.ParseDSN(getenv("TIYLOOP_CATALOG_MYSQL_DSN"))
	if err != nil || database.DBName == "" || database.MultiStatements {
		return config{}, errors.New("catalog: supply a database-specific MySQL DSN with multiStatements disabled")
	}
	database.Logger = &driver.NopLogger{}
	upstream, err := catalog.NewLoopForge(getenv("TIYLOOP_CATALOG_LOOPFORGE_ORIGIN"))
	if err != nil {
		return config{}, errors.New("catalog: supply a trusted internal LoopForge origin")
	}
	capacityProductID := getenv("TIYLOOP_CATALOG_TASK_CAPACITY_PRODUCT_ID")
	if capacityProductID != "" && taskTLS == nil {
		return config{}, errors.New("catalog: capacity requires the task-internal host mode")
	}
	return config{
		address: address, database: database, upstream: upstream, taskTLS: taskTLS, enrollment: enrollment,
		readinessFile: getenv("TIYLOOP_CATALOG_READINESS_FILE"), capacityProductID: capacityProductID,
	}, nil
}

func configureEnrollment(getenv func(string) string) (catalog.EnrollmentApproval, error) {
	rawUserID := getenv("TIYLOOP_CATALOG_ENROLLMENT_USER_ID")
	userID, err := strconv.ParseInt(rawUserID, 10, 64)
	if err != nil || userID <= 0 || strconv.FormatInt(userID, 10) != rawUserID {
		return catalog.EnrollmentApproval{}, errors.New("catalog: supply an approved enrollment user ID as a positive decimal integer")
	}
	return catalog.EnrollmentApproval{
		UserID: userID,
		Product: catalog.ProductRegistration{
			ID:           getenv("TIYLOOP_CATALOG_ENROLLMENT_PRODUCT_ID"),
			Name:         getenv("TIYLOOP_CATALOG_ENROLLMENT_PRODUCT_NAME"),
			ProjectID:    getenv("TIYLOOP_CATALOG_ENROLLMENT_PROJECT_ID"),
			RepositoryID: getenv("TIYLOOP_CATALOG_ENROLLMENT_REPOSITORY_ID"),
		},
		RunnerID: getenv("TIYLOOP_CATALOG_ENROLLMENT_RUNNER_ID"),
		Origin:   getenv("TIYLOOP_CATALOG_ENROLLMENT_ORIGIN"),
	}, nil
}

func hostHandler(pool *sql.DB, settings config) (http.Handler, error) {
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: pool, SkipInitializeWithVersion: true}), &gorm.Config{
		DisableAutomaticPing: true,
		Logger:               logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, errors.New("catalog: cannot initialize the database adapter")
	}
	stored := catalog.NewStoredCatalog(catalog.NewStore(db), settings.upstream)
	if settings.enrollment != nil {
		return stored.EnrollmentHandler(*settings.enrollment)
	}
	if settings.readinessFile != "" {
		stored = stored.WithReadinessFile(settings.readinessFile)
	}
	if settings.taskTLS != nil {
		if settings.capacityProductID != "" {
			withCapacity, err := stored.WithTaskCapacity(settings.capacityProductID)
			if err != nil {
				return nil, err
			}
			stored = withCapacity
		}
		return stored.TaskReadHandler(), nil
	}
	return stored.BrowserHandler(), nil
}

func run(ctx context.Context, settings config) error {
	connector, err := driver.NewConnector(settings.database)
	if err != nil {
		return errors.New("catalog: cannot initialize the database connection")
	}
	pool := sql.OpenDB(connector)
	defer pool.Close()

	pingContext, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = pool.PingContext(pingContext)
	cancel()
	if err != nil {
		return errors.New("catalog: database is unavailable")
	}

	handler, err := hostHandler(pool, settings)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", settings.address)
	if err != nil {
		return errors.New("catalog: cannot start the configured HTTP listener")
	}
	return serve(ctx, listener, handler, settings.taskTLS)
}

func serve(ctx context.Context, listener net.Listener, handler http.Handler, taskTLS *tls.Config) error {
	server := &http.Server{
		Handler:                      handler,
		TLSConfig:                    taskTLS,
		ErrorLog:                     log.New(io.Discard, "", 0),
		ReadHeaderTimeout:            5 * time.Second,
		ReadTimeout:                  10 * time.Second,
		WriteTimeout:                 15 * time.Second,
		IdleTimeout:                  time.Minute,
		DisableGeneralOptionsHandler: true,
	}
	done := make(chan error, 1)
	go func() {
		if taskTLS != nil {
			done <- server.ServeTLS(listener, "", "")
			return
		}
		done <- server.Serve(listener)
	}()

	var err error
	select {
	case err = <-done:
	case <-ctx.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if server.Shutdown(shutdownContext) != nil {
			_ = server.Close()
			return errors.New("catalog: HTTP shutdown did not complete")
		}
		err = <-done
	}
	if !errors.Is(err, http.ErrServerClosed) {
		return errors.New("catalog: HTTP server stopped unexpectedly")
	}
	return nil
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	settings, err := configure(os.Getenv)
	if err == nil {
		err = run(ctx, settings)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
