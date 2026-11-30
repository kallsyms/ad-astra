package game

import (
	"embed"
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
)

//go:embed scripts/*.js
var embeddedScripts embed.FS

var (
	scriptsDirMu sync.RWMutex
	scriptsDir   string
)

// SetScriptsDir configures an optional on-disk overlay directory for mission JS
// scripts. Passing an empty string restores embedded-only mode.
func SetScriptsDir(dir string) error {
	if dir == "" {
		scriptsDirMu.Lock()
		scriptsDir = ""
		scriptsDirMu.Unlock()
		return nil
	}
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("scripts directory %q: %w", dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("scripts directory %q is not a directory", dir)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("scripts directory %q: %w", dir, err)
	}
	scriptsDirMu.Lock()
	scriptsDir = abs
	scriptsDirMu.Unlock()
	return nil
}

// ScriptsDir returns the active on-disk script overlay directory, or "" when
// running in embedded-only mode.
func ScriptsDir() string {
	scriptsDirMu.RLock()
	defer scriptsDirMu.RUnlock()
	return scriptsDir
}

func validateScriptFilename(filename string) error {
	if filename == "" || filename == "." || filename == ".." {
		return fmt.Errorf("invalid script filename %q", filename)
	}
	if strings.Contains(filename, "/") || strings.Contains(filename, `\`) || strings.Contains(filename, "..") || strings.ContainsRune(filename, 0) {
		return fmt.Errorf("invalid script filename %q", filename)
	}
	if path.Base(filename) != filename || filepath.Base(filename) != filename {
		return fmt.Errorf("invalid script filename %q", filename)
	}
	return nil
}

// LoadScript loads a script by flat filename (no path separators or traversal).
// When ScriptsDir() is set, it reads from disk first and falls back to the
// embedded scripts FS only when the file does not exist on disk.
func LoadScript(filename string) (string, error) {
	if err := validateScriptFilename(filename); err != nil {
		return "", err
	}
	if dir := ScriptsDir(); dir != "" {
		b, err := os.ReadFile(filepath.Join(dir, filename))
		if err == nil {
			return string(b), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("read overlay script %q: %w", filename, err)
		}
	}
	b, err := embeddedScripts.ReadFile("scripts/" + filename)
	if err != nil {
		return "", fmt.Errorf("read embedded script %q: %w", filename, err)
	}
	return string(b), nil
}

// MustLoadScript loads filename from the active overlay directory when
// configured, falling back to the embedded script and finally to fallback.
// In embedded-only mode, a non-empty fallback is returned directly without FS I/O.
func MustLoadScript(filename, fallback string) string {
	dir := ScriptsDir()
	if dir == "" {
		if fallback != "" {
			return fallback
		}
		source, err := LoadScript(filename)
		if err != nil {
			log.Printf("game: failed to load embedded script %q: %v", filename, err)
			return fallback
		}
		return source
	}
	source, err := LoadScript(filename)
	if err == nil {
		return source
	}
	log.Printf("game: failed to load script %q from overlay %q: %v (using fallback)", filename, dir, err)
	return fallback
}
