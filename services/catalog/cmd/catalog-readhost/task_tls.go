package main

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"os"
)

func loadTaskTLS(getenv func(string) string) (*tls.Config, error) {
	certFile := getenv("TIYLOOP_CATALOG_TASK_TLS_CERT_FILE")
	keyFile := getenv("TIYLOOP_CATALOG_TASK_TLS_KEY_FILE")
	caFile := getenv("TIYLOOP_CATALOG_TASK_TLS_CLIENT_CA_FILE")
	if certFile == "" || keyFile == "" || caFile == "" {
		return nil, errors.New("catalog: task-internal mode requires a server certificate pair and dedicated Task client CA")
	}
	certificate, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, errors.New("catalog: cannot load the Task listener server certificate pair")
	}
	caPEM, err := os.ReadFile(caFile)
	clientRoots := x509.NewCertPool()
	if err != nil || !clientRoots.AppendCertsFromPEM(caPEM) {
		return nil, errors.New("catalog: cannot load the dedicated Task client CA")
	}

	return &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{certificate},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    clientRoots,
	}, nil
}
