package manifest

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kallsyms/d1-server/internal/wire"
)

const SecondaryToken = "d1-local-config"

type Options struct {
	PackageDir     string
	SecondaryToken string
}

type Stats struct {
	PackageDir string
	Packages   int
}

type Package struct {
	ID   uint32
	Name string
}

func Response(opts Options) ([]byte, Stats, error) {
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

func readPackage(path string) (Package, error) {
	file, err := os.Open(path)
	if err != nil {
		return Package{}, err
	}
	defer file.Close()

	var header [8]byte
	if _, err := file.Read(header[:]); err != nil {
		return Package{}, err
	}
	id := uint32(binary.BigEndian.Uint16(header[4:6]))
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return Package{ID: id, Name: name}, nil
}
