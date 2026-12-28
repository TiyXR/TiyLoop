package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTaskReadHostRequiresTaskClientCAAndDelegatedUser(t *testing.T) {
	native, nativeReads := readHostNativeFixture(t)
	taskCA := fixtureTLSCertificate(t, 1, nil)
	foreignCA := fixtureTLSCertificate(t, 2, nil)
	serverCert := fixtureTLSCertificate(t, 3, &taskCA, x509.ExtKeyUsageServerAuth)
	taskClient := fixtureTLSCertificate(t, 4, &taskCA, x509.ExtKeyUsageClientAuth)
	foreignClient := fixtureTLSCertificate(t, 5, &foreignCA, x509.ExtKeyUsageClientAuth)
	privateDER, err := x509.MarshalPKCS8PrivateKey(serverCert.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}

	fixtures := t.TempDir()
	writePEM := func(name, kind string, der []byte) string {
		t.Helper()
		path := filepath.Join(fixtures, name)
		if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	env := map[string]string{
		"TIYLOOP_CATALOG_READHOST_MODE":           "task-internal",
		"TIYLOOP_CATALOG_MYSQL_DSN":               "test:fixture-only@tcp(127.0.0.1:3306)/catalog",
		"TIYLOOP_CATALOG_LOOPFORGE_ORIGIN":        native.URL,
		"TIYLOOP_CATALOG_TASK_TLS_CERT_FILE":      writePEM("server.pem", "CERTIFICATE", serverCert.Certificate[0]),
		"TIYLOOP_CATALOG_TASK_TLS_KEY_FILE":       writePEM("server-key.pem", "PRIVATE KEY", privateDER),
		"TIYLOOP_CATALOG_TASK_TLS_CLIENT_CA_FILE": writePEM("task-ca.pem", "CERTIFICATE", taskCA.Certificate[0]),
	}
	settings, err := configure(func(name string) string { return env[name] })
	if err != nil {
		t.Fatal(err)
	}
	if settings.address != "127.0.0.1:8084" {
		t.Fatalf("unexpected private listener default: %q", settings.address)
	}

	pool := sql.OpenDB(fixtureConnector{})
	t.Cleanup(func() { _ = pool.Close() })
	handler, err := hostHandler(pool, settings)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	stopped := make(chan error, 1)
	go func() { stopped <- serve(ctx, listener, handler, settings.taskTLS) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-stopped:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(6 * time.Second):
			t.Error("Task listener did not stop")
		}
	})

	clientFor := func(certificate *tls.Certificate) *http.Client {
		config := &tls.Config{RootCAs: settings.taskTLS.ClientCAs}
		if certificate != nil {
			config.GetClientCertificate = func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
				return certificate, nil
			}
		}
		transport := &http.Transport{TLSClientConfig: config}
		t.Cleanup(transport.CloseIdleConnections)
		return &http.Client{Transport: transport, Timeout: 2 * time.Second}
	}
	const readScopePath = "/internal/catalog/v1/products/sample/read-scope"
	const contextPath = "/api/catalog/v1/products/sample/development-context"
	origin := "https://" + listener.Addr().String()
	for _, fixture := range []struct {
		name        string
		certificate *tls.Certificate
	}{{"without a certificate", nil}, {"with a foreign client chain", &foreignClient}} {
		res, err := clientFor(fixture.certificate).Get(origin + readScopePath)
		if err == nil {
			res.Body.Close()
			t.Fatalf("listener accepted a connection %s: HTTP %d", fixture.name, res.StatusCode)
		}
	}
	if nativeReads.Load() != 0 {
		t.Fatal("rejected TLS connections reached the identity source")
	}

	task := clientFor(&taskClient)
	request := func(method, path, session string, want int) string {
		t.Helper()
		req, err := http.NewRequest(method, origin+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if session != "" {
			req.AddCookie(&http.Cookie{Name: "agentflow_user", Value: session})
		}
		res, err := task.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != want {
			t.Fatalf("%s %s: HTTP %d %s, expected %d (%v)", method, path, res.StatusCode, body, want, err)
		}
		return string(body)
	}
	request(http.MethodGet, readScopePath, "", 401)
	request(http.MethodGet, "/api/catalog/v1/products", "first", 404)
	request(http.MethodPost, contextPath, "first", 404)
	request(http.MethodGet, enrollHostPath, "first", 404)
	request(http.MethodPost, enrollHostPath, "first", 404)
	const capacityPath = "/internal/catalog/v1/products/sample/capacity-reservations/operation-a"
	request(http.MethodPut, capacityPath, "first", 404)
	request(http.MethodGet, capacityPath, "first", 404)
	request(http.MethodPost, capacityPath+"/finish", "first", 404)
	if nativeReads.Load() != 0 {
		t.Fatal("an unauthenticated or unmounted request reached the identity source")
	}
	request(http.MethodGet, readScopePath, "guest", 401)
	request(http.MethodGet, readScopePath, "unavailable", 503)
	if body := request(http.MethodGet, readScopePath, "first", 200); body != `{"productId":"sample","developmentProjectId":"dev"}` {
		t.Fatalf("wrong read scope: %s", body)
	}
	for _, user := range []struct{ session, other string }{{"first", "second"}, {"second", "first"}} {
		body := request(http.MethodGet, contextPath, user.session, 200)
		if !strings.Contains(body, `"defaultMachineId":"`+user.session+`-machine"`) ||
			strings.Contains(body, user.other+"-machine") || !strings.Contains(body, `"reason":"unverified"`) {
			t.Fatalf("incorrect delegated scope for %s: %s", user.session, body)
		}
	}
}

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
