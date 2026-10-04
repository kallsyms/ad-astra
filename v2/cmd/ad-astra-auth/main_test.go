package main

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestShutdownWaitsForActiveRequestAndClosesOnExpiry(t *testing.T) {
	for _, expire := range []bool{false, true} {
		name := "drain"
		if expire {
			name = "deadline"
		}
		t.Run(name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			entered, release, exited := make(chan struct{}), make(chan struct{}), make(chan struct{})
			srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				close(entered)
				defer close(exited)
				select {
				case <-release:
					io.WriteString(w, "committed")
				case <-r.Context().Done():
				}
			})}
			defer srv.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			grace := time.Second
			if expire {
				grace = 30 * time.Millisecond
			}
			done := make(chan error, 1)
			go func() { done <- serveHTTP(ctx, srv, func() error { return srv.Serve(listener) }, grace) }()
			response := make(chan string, 1)
			go func() {
				r, err := http.Get("http://" + listener.Addr().String())
				if err != nil {
					response <- ""
					return
				}
				defer r.Body.Close()
				body, _ := io.ReadAll(r.Body)
				response <- string(body)
			}()
			select {
			case <-entered:
			case <-time.After(2 * time.Second):
				t.Fatal("request never entered")
			}
			cancel()
			if !expire {
				select {
				case err := <-done:
					t.Fatalf("shutdown returned before request completed: %v", err)
				case <-time.After(20 * time.Millisecond):
				}
				close(release)
			}
			select {
			case err := <-done:
				if expire && !errors.Is(err, context.DeadlineExceeded) || !expire && err != nil {
					t.Fatal(err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("shutdown did not finish")
			}
			select {
			case <-exited:
			case <-time.After(time.Second):
				t.Fatal("expired shutdown left handler running")
			}
			if body := <-response; !expire && body != "committed" {
				t.Fatalf("drain lost response: %q", body)
			}
		})
	}
}
