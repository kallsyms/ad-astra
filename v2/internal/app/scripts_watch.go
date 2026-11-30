package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
)

type scriptReloader interface {
	ReloadMissionScripts(ctx context.Context) (bap.ScriptReloadReport, error)
}

// watchScriptsDir polls dir at interval for changes to *.js files (names,
// modification times, and sizes) and triggers live script reload on reloader
// whenever the directory fingerprint changes.
func watchScriptsDir(ctx context.Context, dir string, interval time.Duration, reloader scriptReloader) {
	if dir == "" || reloader == nil {
		return
	}
	if interval <= 0 {
		interval = 500 * time.Millisecond
	}

	lastHash, hasBaseline, err := hashScriptsDir(dir)
	if err != nil {
		slog.Warn("mission script watcher initial scan failed", "dir", dir, "error", err)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			currentHash, ok, err := hashScriptsDir(dir)
			if err != nil {
				slog.Warn("mission script watcher scan failed", "dir", dir, "error", err)
				continue
			}
			if !ok {
				continue
			}
			if hasBaseline && currentHash == lastHash {
				continue
			}
			lastHash = currentHash
			hasBaseline = true
			triggerScriptReload(ctx, reloader, "watch")
		}
	}
}

func triggerScriptReload(ctx context.Context, reloader scriptReloader, trigger string) {
	if reloader == nil || ctx.Err() != nil {
		return
	}
	report, err := reloader.ReloadMissionScripts(ctx)
	if err != nil {
		slog.Warn("mission script reload failed", "trigger", trigger, "error", err)
		return
	}
	slog.Info("mission script reload completed",
		"trigger", trigger,
		"checked", report.Checked,
		"reloaded", report.Reloaded,
		"unchanged", report.Unchanged,
		"failed", report.Failed,
	)
}

func hashScriptsDir(dir string) ([32]byte, bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return [32]byte{}, false, err
	}
	h := sha256.New()
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".js") {
			continue
		}
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return [32]byte{}, false, err
		}
		if info.IsDir() {
			continue
		}
		_, _ = fmt.Fprintf(h, "%s\x00%d\x00%d\n", name, info.ModTime().UnixNano(), info.Size())
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum, true, nil
}
