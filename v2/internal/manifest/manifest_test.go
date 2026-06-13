package manifest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kallsyms/d1-server/v2/internal/wire"
)

func TestResponseIncludesPackageRegistrationEntries(t *testing.T) {
	dir := t.TempDir()
	writeTestPackage(t, dir, "ps3_ui_startup_unpatchable_0.pkg", 0x42)
	writeTestPackage(t, dir, "ps3_shared_manifest_0431_0.pkg", 0x431)

	response, stats, err := Response(Options{PackageDir: dir})
	if err != nil {
		t.Fatalf("response: %v", err)
	}
	if stats.Packages != 2 {
		t.Fatalf("package count = %d, want 2", stats.Packages)
	}

	fields, err := wire.Parse(response)
	if err != nil {
		t.Fatalf("parse response: %v", err)
	}
	if len(fields) != 3 {
		t.Fatalf("fields = %s", wire.Summary(fields))
	}
	if fields[0].Number != 3 || fields[1].Number != 3 || fields[2].Number != 5 {
		t.Fatalf("field ordering = %s", wire.Summary(fields))
	}

	entry, err := wire.Parse(fields[0].Bytes)
	if err != nil {
		t.Fatalf("parse package entry: %v", err)
	}
	if len(entry) != 4 || entry[0].Number != 1 || entry[0].Value != 0x42 {
		t.Fatalf("first package entry = %s", wire.Summary(entry))
	}
	if entry[1].Number != 2 || string(entry[1].Bytes) != "ps3_ui_startup_unpatchable_0" {
		t.Fatalf("first package name = %s", wire.Summary(entry))
	}
	if entry[2].Number != 3 || entry[2].Value != 0x42 {
		t.Fatalf("first package registration id = %s", wire.Summary(entry))
	}
	if entry[3].Number != 4 || entry[3].Type != wire.TypeVarint {
		t.Fatalf("first package header id field = %s", wire.Summary(entry))
	}
	if got := entry[3].Value; got != 0x1122334455667788 {
		t.Fatalf("first package header id = %#x, want %#x", got, uint64(0x1122334455667788))
	}
}

func TestResponseSelectsOneLocalePackagePerID(t *testing.T) {
	dir := t.TempDir()
	writeTestPackage(t, dir, "ps3_globals_0153_fr_0.pkg", 0x153)
	writeTestPackage(t, dir, "ps3_globals_0153_en_0.pkg", 0x153)
	writeTestPackage(t, dir, "ps3_globals_0153_de_0.pkg", 0x153)

	response, stats, err := Response(Options{PackageDir: dir})
	if err != nil {
		t.Fatalf("response: %v", err)
	}
	if stats.Packages != 1 {
		t.Fatalf("package count = %d, want 1", stats.Packages)
	}

	fields, err := wire.Parse(response)
	if err != nil {
		t.Fatalf("parse response: %v", err)
	}
	entry, err := wire.Parse(fields[0].Bytes)
	if err != nil {
		t.Fatalf("parse package entry: %v", err)
	}
	if entry[1].Number != 2 || string(entry[1].Bytes) != "ps3_globals_0153_en_0" {
		t.Fatalf("selected package = %s", wire.Summary(entry))
	}
}

func TestResponseServesRawManifestFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "retail.pb")
	want := []byte{0, 0, 0, 0, 0, 0, 0, 0x93, 0xd8, 0x03}
	if err := os.WriteFile(path, want, 0o644); err != nil {
		t.Fatal(err)
	}

	response, stats, err := Response(Options{File: path})
	if err != nil {
		t.Fatalf("response: %v", err)
	}
	if string(response) != string(want) {
		t.Fatalf("response = %x, want raw file %x", response, want)
	}
	if stats.File != path || stats.Packages != 0 {
		t.Fatalf("stats = %+v", stats)
	}
}

func writeTestPackage(t *testing.T, dir, name string, id uint16) {
	t.Helper()
	header := []byte{
		0x00, 0x18, 0x00, 0x04,
		byte(id >> 8), byte(id), 0x00, 0x01,
		0x11, 0x22, 0x33, 0x44,
		0x55, 0x66, 0x77, 0x88,
	}
	if err := os.WriteFile(filepath.Join(dir, name), header, 0o644); err != nil {
		t.Fatal(err)
	}
}
