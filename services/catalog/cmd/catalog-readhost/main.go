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
	address  string
	database *driver.Config
	upstream *catalog.LoopForge
	taskTLS  *tls.Config
}

func configure(getenv func(string) string) (config, error) {
	var taskTLS *tls.Config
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
	default:
		return config{}, errors.New("catalog: read host mode must be browser or task-internal")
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
	return config{address: address, database: database, upstream: upstream, taskTLS: taskTLS}, nil
}

func readHandler(pool *sql.DB, settings config) (http.Handler, error) {
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: pool, SkipInitializeWithVersion: true}), &gorm.Config{
		DisableAutomaticPing: true,
		Logger:               logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, errors.New("catalog: cannot initialize the database adapter")
	}
	stored := catalog.NewStoredCatalog(catalog.NewStore(db), settings.upstream)
	if settings.taskTLS != nil {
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

	handler, err := readHandler(pool, settings)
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
