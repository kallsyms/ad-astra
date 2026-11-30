package bap

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

func gunzipContentBytes(compressed []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, fmt.Errorf("open embedded gzip stream: %w", err)
	}
	defer reader.Close()
	raw, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("read embedded gzip stream: %w", err)
	}
	return raw, nil
}

// readEmbeddedContentJSON reads a JSON catalog from fsys, transparently
// decompressing `.json.gz` files. When name ends in `.json.gz` and is absent,
// it falls back to the uncompressed `.json` path; when name ends in `.json`,
// it prefers `name + ".gz"` before falling back to `name`.
func readEmbeddedContentJSON(fsys fs.FS, name string) ([]byte, error) {
	if strings.HasSuffix(name, ".gz") {
		blob, err := fs.ReadFile(fsys, name)
		if err == nil {
			return gunzipContentBytes(blob)
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		return fs.ReadFile(fsys, strings.TrimSuffix(name, ".gz"))
	}
	if blob, err := fs.ReadFile(fsys, name+".gz"); err == nil {
		return gunzipContentBytes(blob)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return fs.ReadFile(fsys, name)
}

func embeddedContentExists(fsys fs.FS, name string) bool {
	if _, err := fs.Stat(fsys, name); err == nil {
		return true
	}
	if strings.HasSuffix(name, ".gz") {
		_, err := fs.Stat(fsys, strings.TrimSuffix(name, ".gz"))
		return err == nil
	}
	_, err := fs.Stat(fsys, name+".gz")
	return err == nil
}

func globEmbeddedContentJSON(fsys fs.FS, basePattern string) ([]string, error) {
	gzPaths, err := fs.Glob(fsys, basePattern+".gz")
	if err != nil {
		return nil, err
	}
	if len(gzPaths) > 0 {
		return gzPaths, nil
	}
	return fs.Glob(fsys, basePattern)
}

func trimEmbeddedContentSuffix(name, baseSuffix string) string {
	return strings.TrimSuffix(strings.TrimSuffix(name, ".gz"), baseSuffix)
}

// readDiskContentJSON reads a JSON content file from disk, transparently
// decompressing `.json.gz` so callers and source-contract checks receive the
// canonical uncompressed JSON bytes.
func readDiskContentJSON(path string) ([]byte, error) {
	if strings.HasSuffix(path, ".gz") {
		blob, err := os.ReadFile(path)
		if err == nil {
			return gunzipContentBytes(blob)
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		return os.ReadFile(strings.TrimSuffix(path, ".gz"))
	}
	if blob, err := os.ReadFile(path + ".gz"); err == nil {
		return gunzipContentBytes(blob)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return os.ReadFile(path)
}
