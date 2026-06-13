package manifest

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kallsyms/d1-server/v2/internal/wire"
)

const SecondaryToken = "d1-local-config"

type Options struct {
	PackageDir     string
	SecondaryToken string
	Locale         string
	File           string
}

type Stats struct {
	PackageDir string
	File       string
	Packages   int
}

type Package struct {
	ID         uint32
	Name       string
	HeaderID64 uint64
}

func Response(opts Options) ([]byte, Stats, error) {
	if opts.File != "" {
		body, err := os.ReadFile(opts.File)
		return body, Stats{File: opts.File}, err
	}

	token := opts.SecondaryToken
	if token == "" {
		token = SecondaryToken
	}

	var (
		packages []Package
		err      error
	)
	if opts.PackageDir != "" {
		packages, err = LoadPackages(opts.PackageDir)
		packages = selectLocalePackages(packages, opts.Locale)
		if len(packages) > 0x320 {
			packages = packages[:0x320]
		}
	}

	enc := wire.NewEncoder()
	for _, pkg := range packages {
		entry := wire.NewEncoder()
		entry.Varint(1, uint64(pkg.ID))
		entry.Bytes(2, []byte(pkg.Name))
		entry.Varint(3, uint64(pkg.ID))
		entry.Varint(4, pkg.HeaderID64)
		enc.Bytes(3, entry.BytesValue())
	}
	enc.Bytes(5, []byte(token))
	return enc.BytesValue(), Stats{
		PackageDir: opts.PackageDir,
		Packages:   len(packages),
	}, err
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
			continue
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

	selected := make(map[uint32]Package, len(packages))
	for _, pkg := range packages {
		current, ok := selected[pkg.ID]
		if !ok || packagePreference(pkg, locale) < packagePreference(current, locale) {
			selected[pkg.ID] = pkg
		}
	}

	out := make([]Package, 0, len(selected))
	for _, pkg := range selected {
		out = append(out, pkg)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ID != out[j].ID {
			return out[i].ID < out[j].ID
		}
		return out[i].Name < out[j].Name
	})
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
	if _, err := file.Read(header[:]); err != nil {
		return Package{}, err
	}
	id := uint32(binary.BigEndian.Uint16(header[4:6]))
	headerID64 := binary.BigEndian.Uint64(header[8:16])
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return Package{ID: id, Name: name, HeaderID64: headerID64}, nil
}
