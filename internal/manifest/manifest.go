package manifest

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const SecondaryToken = "d1-local-config"

type Options struct {
	PackageDir       string
	SecondaryToken   string
	Locale           string
	PackageNamespace uint32
	File             string
}

type Stats struct {
	PackageDir string
	File       string
	Packages   int
}

type Package struct {
	Namespace  uint32 `json:"namespace"`
	ID         uint32 `json:"id"`
	Name       string `json:"name"`
	HeaderID64 uint64 `json:"header_id"`
}

func Response(opts Options) ([]byte, Stats, error) {
	stats := Stats{File: opts.File, PackageDir: opts.PackageDir}
	switch {
	case opts.File != "":
		if opts.PackageDir != "" {
			return nil, stats, fmt.Errorf("manifest file and package synthesis are mutually exclusive")
		}
		file, err := os.Open(opts.File)
		if err != nil {
			return nil, stats, err
		}
		data, err := io.ReadAll(io.LimitReader(file, maxManifestSize+1))
		file.Close()
		if err != nil {
			return nil, stats, err
		}
		var (
			document Document
			body     []byte
		)
		if bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
			document, body, err = parseJSONWithBody(data)
		} else {
			document, body, err = parseWithBody(data)
		}
		if err != nil {
			return nil, stats, err
		}
		stats.Packages = len(document.Content.Packages)
		return body, stats, nil
	case opts.PackageDir != "":
		packages, err := LoadPackages(opts.PackageDir)
		if err != nil {
			return nil, stats, err
		}
		packages = selectLocalePackages(packages, opts.Locale)
		namespace := opts.PackageNamespace
		if namespace == 0 {
			namespace = BasePackageNamespace
		}
		for i := range packages {
			packages[i].Namespace = namespace
		}
		token := opts.SecondaryToken
		if token == "" {
			token = SecondaryToken
		}
		document := Document{Content: Content{Packages: packages, GUID: token}}
		stats.Packages = len(document.Content.Packages)
		body, err := document.Marshal()
		return body, stats, err
	default:
		body, pkgCount, err := cachedDefaultResponse()
		if err != nil {
			return nil, stats, err
		}
		stats.Packages = pkgCount
		return body, stats, nil
	}
}

func LoadPackages(dir string) ([]Package, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	packages := make([]Package, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".pkg") {
			continue
		}
		pkg, err := readPackage(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("package %s: %w", entry.Name(), err)
		}
		packages = append(packages, pkg)
	}

	sort.Slice(packages, func(i, j int) bool {
		if packages[i].ID != packages[j].ID {
			return packages[i].ID < packages[j].ID
		}
		return packages[i].Name < packages[j].Name
	})
	return packages, nil
}

func selectLocalePackages(packages []Package, locale string) []Package {
	if locale == "" {
		locale = "en"
	}
	// Select a locale per package ID, then retain every registered revision in
	// that locale. One package per ID would discard its patch dependencies.
	selected := make(map[uint32]int)
	for _, p := range packages {
		rank := packagePreference(p, locale)
		if old, ok := selected[p.ID]; !ok || rank < old {
			selected[p.ID] = rank
		}
	}
	var out []Package
	for _, p := range packages {
		if packagePreference(p, locale) == selected[p.ID] {
			out = append(out, p)
		}
	}
	return out
}

func packagePreference(pkg Package, locale string) int {
	pkgLocale := packageLocale(pkg.Name)
	switch {
	case pkgLocale == locale:
		return 0
	case pkgLocale == "":
		return 1
	default:
		return 2
	}
}

func packageLocale(name string) string {
	parts := strings.Split(name, "_")
	if len(parts) < 3 {
		return ""
	}
	locale := parts[len(parts)-2]
	switch locale {
	case "de", "en", "fr", "it", "jpn", "pt", "sp":
		return locale
	default:
		return ""
	}
}

func readPackage(path string) (Package, error) {
	file, err := os.Open(path)
	if err != nil {
		return Package{}, err
	}
	defer file.Close()

	var header [16]byte
	if _, err := io.ReadFull(file, header[:]); err != nil {
		return Package{}, err
	}
	id := uint32(binary.BigEndian.Uint16(header[4:6]))
	headerID64 := binary.BigEndian.Uint64(header[8:16])
	name := filepath.Base(path)
	return Package{ID: id, Name: name, HeaderID64: headerID64}, nil
}
