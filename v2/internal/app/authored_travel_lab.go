//go:build d1labtravel

package app

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
)

func startAuthoredTravel(path string, registry *bap.Registry) (func(), error) {
	if path == "" {
		return func() {}, nil
	}
	parent, err := os.Stat(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(path) || !parent.IsDir() || parent.Mode().Perm() != 0o700 {
		return nil, fmt.Errorf("authored travel requires an absolute Unix socket path in a 0700 directory")
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		_ = listener.Close()
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(registry.AuthoredTravelStatus())
	})
	mux.HandleFunc("POST /travel", func(w http.ResponseWriter, r *http.Request) {
		var request bap.AuthoredTravelRequest
		body := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		body.DisallowUnknownFields()
		if err := body.Decode(&request); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := registry.RequestAuthoredTravel(request); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	server := &http.Server{Handler: mux, ReadTimeout: 3 * time.Second, WriteTimeout: 8 * time.Second}
	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			slog.Error("authored travel socket stopped", "err", err)
		}
	}()
	return func() { _ = server.Close() }, nil
}
