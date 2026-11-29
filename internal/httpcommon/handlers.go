package httpcommon

import (
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/internal/manifest"
)

const MaxRequestBody = 4096

func ContentManifest(w http.ResponseWriter, options manifest.Options) {
	response, stats, err := manifest.Response(options)
	if err != nil {
		slog.Warn("content manifest generation failed",
			"package_dir", stats.PackageDir,
			"err", err,
		)
		http.Error(w, "content manifest unavailable", http.StatusInternalServerError)
		return
	}
	slog.Info("content manifest response",
		"package_dir", stats.PackageDir,
		"file", stats.File,
		"package_count", stats.Packages,
		"bytes", len(response),
	)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(response)))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-D1-Private-Server", "content-manifest")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(response)
}

func Fallback(w http.ResponseWriter, r *http.Request, contentVersion string) {
	path := strings.ToLower(r.URL.EscapedPath())
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch FallbackRoute(path) {
	case "upload":
		w.WriteHeader(http.StatusNoContent)
	case "motd":
		WriteJSON(w, http.StatusOK, map[string]any{
			"motd":    "Destiny private server development environment",
			"enabled": true,
		})
	case "version":
		WriteJSON(w, http.StatusOK, map[string]any{
			"version": contentVersion,
			"status":  "ok",
		})
	default:
		WriteJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"host":   NormalizeHost(r.Host),
			"path":   r.URL.EscapedPath(),
		})
	}
}

// FallbackRoute is the bounded label for the actual fallback response policy.
func FallbackRoute(path string) string {
	path = strings.ToLower(path)
	switch {
	case strings.Contains(path, "ticket_drop") || strings.Contains(path, "upload"):
		return "upload"
	case strings.Contains(path, "motd"):
		return "motd"
	case strings.Contains(path, "version") || strings.Contains(path, "manifest") || strings.Contains(path, "content"):
		return "version"
	default:
		return "unmatched"
	}
}

func IsSignOnRequest(host, path string) bool {
	lowerPath := strings.ToLower(path)
	return strings.Contains(host, "signon.") || lowerPath == "/signon" || strings.HasSuffix(lowerPath, "/signon")
}

func IsContentManifestRequest(path string) bool {
	lowerPath := strings.ToLower(path)
	return lowerPath == "/m" || strings.Contains(lowerPath, "manifest")
}

func IsDemonwareAuthRequest(host, path string) bool {
	lowerPath := strings.ToLower(path)
	return strings.Contains(host, "demonware.net") && strings.Contains(lowerPath, "/auth")
}

func NormalizeHost(host string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	if h, _, err := net.SplitHostPort(host); err == nil {
		return h
	}
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		return host[1 : len(host)-1]
	}
	if strings.Count(host, ":") == 1 {
		if h, _, found := strings.Cut(host, ":"); found {
			return h
		}
	}
	return host
}

func ReadBody(r *http.Request) ([]byte, bool, error) {
	if r.Body == nil {
		return nil, false, nil
	}
	limited := io.LimitReader(r.Body, MaxRequestBody+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return nil, false, err
	}
	if len(body) > MaxRequestBody {
		return body[:MaxRequestBody], true, nil
	}
	return body, false, nil
}

func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Warn("failed to write json response", "err", err)
	}
}

type StatusRecorder struct {
	http.ResponseWriter
	Status int
}

func (r *StatusRecorder) WriteHeader(status int) {
	r.Status = status
	r.ResponseWriter.WriteHeader(status)
}
func (r *StatusRecorder) Write(body []byte) (int, error) {
	if r.Status == 0 {
		r.Status = http.StatusOK
	}
	return r.ResponseWriter.Write(body)
}
