package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTaskListener(t *testing.T) {
	ca := fixtureTLSCertificate(t, 1, nil)
	server := fixtureTLSCertificate(t, 2, &ca, x509.ExtKeyUsageServerAuth)
	task := fixtureTLSCertificate(t, 3, &ca, x509.ExtKeyUsageClientAuth)
	other := fixtureTLSCertificate(t, 4, nil)
	foreign := fixtureTLSCertificate(t, 5, &other, x509.ExtKeyUsageClientAuth)
	key, err := x509.MarshalPKCS8PrivateKey(server.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	file := func(name, kind string, data []byte) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: data}), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	env := map[string]string{
		"TIYLOOP_RELEASE_TLS_CERT_FILE": file("server", "CERTIFICATE", server.Certificate[0]),
		"TIYLOOP_RELEASE_TLS_KEY_FILE":  file("key", "PRIVATE KEY", key),
	}
	get := func(s string) string { return env[s] }
	if _, err := listener(get); err == nil {
		t.Fatal("missing Task CA accepted")
	}
	env["TIYLOOP_RELEASE_TLS_CLIENT_CA_FILE"] = file("ca", "CERTIFICATE", ca.Certificate[0])
	s, err := listener(get)
	if err != nil || s.Addr != "127.0.0.1:8086" {
		t.Fatalf("unexpected internal listener: %v", err)
	}
	s.Handler = handler(&memory{lines: fixtures(), rows: map[string]write{}})
	ts := httptest.NewUnstartedServer(s.Handler)
	ts.Config.ErrorLog = s.ErrorLog
	ts.TLS = s.TLSConfig
	ts.StartTLS()
	defer ts.Close()

	for _, cert := range []*tls.Certificate{nil, &foreign, &task} {
		cfg := &tls.Config{RootCAs: s.TLSConfig.ClientCAs}
		if cert != nil {
			cfg.GetClientCertificate = func(*tls.CertificateRequestInfo) (*tls.Certificate, error) { return cert, nil }
		}
		tr := &http.Transport{TLSClientConfig: cfg}
		defer tr.CloseIdleConnections()
		client := &http.Client{Transport: tr, Timeout: 3 * time.Second}
		req, err := http.NewRequestWithContext(t.Context(), "GET", ts.URL+first+"unknown", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Caller", "Task")
		resp, err := client.Do(req)
		if resp != nil {
			resp.Body.Close()
		}
		if cert != &task {
			if err == nil {
				t.Fatal("request without a trusted client certificate reached HTTP")
			}
		} else if err != nil || resp.StatusCode != 404 || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("trusted Task could not query original operation: %v", err)
		}
	}
}

// Same short-lived in-test TLS fixture as Catalog task-internal.
func fixtureTLSCertificate(t *testing.T, serial int64, issuer *tls.Certificate, usages ...x509.ExtKeyUsage) tls.Certificate {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(serial),
		NotBefore:             now.Add(-time.Minute),
		NotAfter:              now.Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           usages,
		BasicConstraintsValid: true,
		IPAddresses:           []net.IP{net.IPv4(127, 0, 0, 1)},
	}
	parent, signingKey := template, key
	if issuer == nil {
		template.IsCA = true
		template.KeyUsage |= x509.KeyUsageCertSign
	} else {
		parent = issuer.Leaf
		signingKey = issuer.PrivateKey.(ed25519.PrivateKey)
	}
	der, err := x509.CreateCertificate(rand.Reader, template, parent, pub, signingKey)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}
}
