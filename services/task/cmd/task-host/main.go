package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/TiyXR/TiyLoop/services/task"
	"github.com/gin-gonic/gin"
	driver "github.com/go-sql-driver/mysql"
	mysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type config struct {
	address  string
	database *driver.Config
	host     task.BrowserHostConfig
}

func configure(getenv func(string) string) (config, error) {
	address := getenv("TIYLOOP_TASK_HOST_LISTEN")
	if address == "" {
		address = "127.0.0.1:8083"
	}
	database, err := driver.ParseDSN(getenv("TIYLOOP_TASK_MYSQL_DSN"))
	if err != nil || database.DBName == "" || database.MultiStatements {
		return config{}, errors.New("task: supply a database-specific MySQL DSN with multiStatements disabled")
	}
	database.Logger = &driver.NopLogger{}

	catalog := getenv("TIYLOOP_TASK_CATALOG_ORIGIN")
	native := getenv("TIYLOOP_TASK_LOOPFORGE_ORIGIN")
	catalogURL, err := internalOrigin(catalog)
	if err != nil {
		return config{}, errors.New("task: supply a trusted internal Catalog origin")
	}
	if _, err := internalOrigin(native); err != nil {
		return config{}, errors.New("task: supply a trusted internal LoopForge origin")
	}
	transport, err := catalogTransport(catalogURL, getenv)
	if err != nil {
		return config{}, err
	}
	return config{address: address, database: database, host: task.BrowserHostConfig{
		CatalogOrigin: catalog, LoopForgeOrigin: native, CatalogTransport: transport,
	}}, nil
}

func internalOrigin(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		u.User != nil || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" ||
		u.RawPath != "" || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("invalid HTTP(S) origin")
	}
	return u, nil
}

func catalogTransport(origin *url.URL, getenv func(string) string) (*http.Transport, error) {
	certFile := getenv("TIYLOOP_TASK_CATALOG_TLS_CERT_FILE")
	keyFile := getenv("TIYLOOP_TASK_CATALOG_TLS_KEY_FILE")
	caFile := getenv("TIYLOOP_TASK_CATALOG_TLS_CA_FILE")
	transport := &http.Transport{IdleConnTimeout: 90 * time.Second}
	if certFile == "" && keyFile == "" && caFile == "" {
		return transport, nil
	}
	if origin.Scheme != "https" || (certFile == "") != (keyFile == "") {
		return nil, errors.New("task: Catalog TLS files require HTTPS and a complete client certificate pair")
	}
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	if certFile != "" {
		cert, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			return nil, errors.New("task: cannot load the Catalog client certificate")
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	}
	if caFile != "" {
		pem, err := os.ReadFile(caFile)
		roots := x509.NewCertPool()
		if err != nil || !roots.AppendCertsFromPEM(pem) {
			return nil, errors.New("task: cannot load the Catalog trust roots")
		}
		tlsConfig.RootCAs = roots
	}
	transport.TLSClientConfig = tlsConfig
	return transport, nil
}

func run(ctx context.Context, settings config) error {
	connector, err := driver.NewConnector(settings.database)
	if err != nil {
		return errors.New("task: cannot initialize the database connection")
	}
	pool := sql.OpenDB(connector)
	defer pool.Close()
	pingContext, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = pool.PingContext(pingContext)
	cancel()
	if err != nil {
		return errors.New("task: database is unavailable")
	}

	db, err := gorm.Open(mysql.New(mysql.Config{Conn: pool, SkipInitializeWithVersion: true}), &gorm.Config{
		DisableAutomaticPing: true,
		Logger:               logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return errors.New("task: cannot initialize the database adapter")
	}
	handler, err := task.NewBrowserHost(task.NewStore(db), settings.host)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", settings.address)
	if err != nil {
		return errors.New("task: cannot start the configured HTTP listener")
	}
	return serve(ctx, listener, handler)
}

func serve(ctx context.Context, listener net.Listener, handler http.Handler) error {
	server := &http.Server{
		Handler:                      handler,
		ErrorLog:                     log.New(io.Discard, "", 0),
		ReadHeaderTimeout:            5 * time.Second,
		ReadTimeout:                  10 * time.Second,
		WriteTimeout:                 60 * time.Second,
		IdleTimeout:                  time.Minute,
		DisableGeneralOptionsHandler: true,
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	var err error
	select {
	case err = <-done:
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if server.Shutdown(shutdown) != nil {
			_ = server.Close()
			return errors.New("task: HTTP shutdown did not complete")
		}
		err = <-done
	}
	if !errors.Is(err, http.ErrServerClosed) {
		return errors.New("task: HTTP server stopped unexpectedly")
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
