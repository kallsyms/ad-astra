package manifest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kallsyms/d1-server/internal/wire"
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
	if len(entry) != 3 || entry[0].Number != 1 || entry[0].Value != 0x42 {
		t.Fatalf("first package entry = %s", wire.Summary(entry))
	}
	if entry[1].Number != 2 || string(entry[1].Bytes) != "ps3_ui_startup_unpatchable_0" {
		t.Fatalf("first package name = %s", wire.Summary(entry))
	}
	if entry[2].Number != 3 || entry[2].Value != 0x42 {
		t.Fatalf("first package registration id = %s", wire.Summary(entry))
	}
}

func writeTestPackage(t *testing.T, dir, name string, id uint16) {
	t.Helper()
	header := []byte{0x00, 0x18, 0x00, 0x04, byte(id >> 8), byte(id), 0x00, 0x01}
	if err := os.WriteFile(filepath.Join(dir, name), header, 0o644); err != nil {
		t.Fatal(err)
	}
}
