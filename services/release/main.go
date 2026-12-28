package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Same transport boundary as Catalog task-internal. Only the dedicated
// Task CA is trusted. There is no public or plaintext listener.
func listener(getenv func(string) string) (*http.Server, error) {
	address := getenv("TIYLOOP_RELEASE_LISTEN")
	if address == "" {
		address = "127.0.0.1:8086"
	}
	cert, err := tls.LoadX509KeyPair(getenv("TIYLOOP_RELEASE_TLS_CERT_FILE"), getenv("TIYLOOP_RELEASE_TLS_KEY_FILE"))
	if err != nil {
		return nil, errors.New("release: cannot load server certificate pair")
	}
	roots := x509.NewCertPool()
	ca, err := os.ReadFile(getenv("TIYLOOP_RELEASE_TLS_CLIENT_CA_FILE"))
	if err != nil || !roots.AppendCertsFromPEM(ca) {
		return nil, errors.New("release: cannot load dedicated Task client CA")
	}
	return &http.Server{
		Addr:              address,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{cert}, ClientCAs: roots, ClientAuth: tls.RequireAndVerifyClientCert},
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: time.Minute,
		ErrorLog: log.New(io.Discard, "", 0), DisableGeneralOptionsHandler: true,
	}, nil
}

func open(cfg *driver.Config) (*gorm.DB, error) {
	cfg.Logger = &driver.NopLogger{}
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 10 * time.Second
	cfg.WriteTimeout = 5 * time.Second
	connector, err := driver.NewConnector(cfg)
	if err != nil {
		return nil, err
	}
	pool := sql.OpenDB(connector)
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: pool, SkipInitializeWithVersion: true}),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		_ = pool.Close()
	}
	return db, err
}

func run(migrate bool) error {
	var server *http.Server
	var err error
	if !migrate {
		server, err = listener(os.Getenv)
		if err != nil {
			return err
		}
	}
	cfg, err := driver.ParseDSN(os.Getenv("TIYLOOP_RELEASE_MYSQL_DSN"))
	if err != nil || cfg.DBName == "" || cfg.MultiStatements {
		return errors.New("release: supply a dedicated database with multiStatements disabled")
	}
	db, err := open(cfg)
	if err != nil {
		return errors.New("release: cannot open database")
	}
	pool, err := db.DB()
	if err != nil {
		return errors.New("release: missing connection pool")
	}
	defer pool.Close()
	s := store{db}
	if migrate {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := s.migrate(ctx); err != nil {
			return errors.New("release: migration failed")
		}
		return nil
	}
	server.Handler = handler(s)
	if err := server.ListenAndServeTLS("", ""); err != nil {
		return errors.New("release: TLS listener stopped")
	}
	return nil
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	migrate := flag.Bool("migrate", false, "migrate the Release database and exit")
	flag.Parse()
	if err := run(*migrate); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
