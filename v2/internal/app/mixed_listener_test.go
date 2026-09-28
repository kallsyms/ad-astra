package app

import (
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestMixedListenerIdlePeerDoesNotBlockHTTPOrTLS(t *testing.T) {
	cert, err := loadOrGenerateCertificate("", "")
	if err != nil {
		t.Fatal(err)
	}
	ln, err := listenHTTPWithOptionalCleartext("127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}}, true)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	idle, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer idle.Close()
	srv := &http.Server{ReadHeaderTimeout: time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS != nil {
			_, _ = io.WriteString(w, "tls")
		} else {
			_, _ = io.WriteString(w, "http")
		}
	})}
	go srv.Serve(ln)
	defer srv.Close()
	transport := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 2 * time.Second}
	for _, scheme := range []string{"http", "https"} {
		resp, err := client.Get(scheme + "://" + ln.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		want := "http"
		if scheme == "https" {
			want = "tls"
		}
		if err != nil || string(body) != want {
			t.Fatalf("%s: %q %v", scheme, body, err)
		}
	}
	if err = ln.Close(); err != nil {
		t.Fatal(err)
	}
	_ = idle.SetReadDeadline(time.Now().Add(time.Second))
	if _, err = idle.Read(make([]byte, 1)); err != io.EOF {
		t.Fatalf("unclassified connection leaked: %v", err)
	}
}
