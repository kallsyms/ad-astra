package manifest

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/internal/wire"
)

func TestDefaultAuthenticatesRegisteredContentWithoutCaptureFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	data, stats, err := Response(Options{})
	if err != nil {
		t.Fatal(err)
	}
	d, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if d.Signature == nil || stats.Packages != 855 || len(d.Content.Entitlements) != 35 || d.Content.GUID != "02d60127-64c7-4bdb-92fd-f1178b961bfa" {
		t.Fatalf("incomplete default metadata: %+v", stats)
	}
	var names []string
	for _, p := range d.Content.Packages {
		if p.ID == 0x25c {
			names = append(names, p.Name)
		}
	}
	if strings.Join(names, ",") != "ps3_cosmo_activities_activity_025c_0.pkg,ps3_cosmo_activities_activity_025c_1.pkg,ps3_cosmo_activities_activity_025c_2.pkg" {
		t.Fatalf("active Cosmodrome patch chain changed: %v", names)
	}
}

func TestSignedMetadataRejectsTampering(t *testing.T) {
	mutations := map[string]func(*Document){
		"registration": func(d *Document) { d.Content.Packages[0].HeaderID64++ },
		"ordering": func(d *Document) {
			d.Content.Packages[0], d.Content.Packages[1] = d.Content.Packages[1], d.Content.Packages[0]
		},
		"entitlement": func(d *Document) { d.Content.Entitlements[0].UnknownB0 = true },
		"signature":   func(d *Document) { d.Signature.RSAPSSSHA256 = strings.Repeat("00", 256) },
		"header":      func(d *Document) { d.Signature.Unknown04 = 1 },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			d, err := Default()
			if err != nil {
				t.Fatal(err)
			}
			mutate(&d)
			if _, err := d.Marshal(); err == nil {
				t.Fatal("accepted unauthenticated change")
			}
		})
	}
	d, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	body, err := d.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []int{0, 4, 8, 263, 264, len(body) - 1} {
		if _, err := Parse(body[:size]); err == nil {
			t.Fatalf("accepted truncated manifest size%d", size)
		}
	}
}

func TestCustomUnsignedCatalogPreservesNamespaceAndLicensePolicy(t *testing.T) {
	product := "local-store-product"
	d := Document{Content: Content{
		Namespaces:   []Namespace{{ID: 0xb0000002, Path: "custom-packages"}},
		Entitlements: []Entitlement{{ID: 0xe0100042, UnknownAC: 2, StoreProductID: &product}},
		Packages:     []Package{{Namespace: 0xb0000002, ID: 0x25c, Name: "ps3_cosmo_025c_2.pkg", HeaderID64: 123}}, GUID: "custom-content",
	}}
	data, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "content.json")
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	response, stats, err := Response(Options{File: file})
	if err != nil {
		t.Fatal(err)
	}
	fields, err := wire.Parse(response)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Packages != 1 || len(fields) != 4 {
		t.Fatalf("custom content omitted: %s", wire.Summary(fields))
	}
	ns, err := wire.Parse(fields[0].Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if ns[0].Value != 0xb0000002 || string(ns[1].Bytes) != "custom-packages" {
		t.Fatal("custom namespace changed")
	}
	entitlement, err := wire.Parse(fields[1].Bytes)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range entitlement {
		if f.Number == 3 {
			t.Fatal("invented platform license requirement")
		}
	}
	if string(entitlement[len(entitlement)-1].Bytes) != product {
		t.Fatal("store product lost")
	}
}

func TestInvalidContentIsRejected(t *testing.T) {
	mutations := map[string]func(*Content){
		"undeclared namespace":  func(c *Content) { c.Packages[0].Namespace = 17 },
		"duplicate package":     func(c *Content) { c.Packages = append(c.Packages, c.Packages[0]) },
		"duplicate entitlement": func(c *Content) { c.Entitlements = append(c.Entitlements, c.Entitlements[0]) },
		"path escape":           func(c *Content) { c.Packages[0].Name = "../outside.pkg" },
		"pkg dot":               func(c *Content) { c.Packages[0].Name = "." },
		"pkg dotdot":            func(c *Content) { c.Packages[0].Name = ".." },
		"pkg slash":             func(c *Content) { c.Packages[0].Name = "/" },
		"pkg subdir":            func(c *Content) { c.Packages[0].Name = "sub/a.pkg" },
		"pkg backslash":         func(c *Content) { c.Packages[0].Name = `sub\a.pkg` },
		"file dot":              func(c *Content) { c.Files = []ContentFile{{Name: "."}} },
		"file dotdot":           func(c *Content) { c.Files = []ContentFile{{Name: ".."}} },
		"file slash":            func(c *Content) { c.Files = []ContentFile{{Name: "/"}} },
		"file subdir":           func(c *Content) { c.Files = []ContentFile{{Name: "dir/file.bin"}} },
		"file backslash":        func(c *Content) { c.Files = []ContentFile{{Name: `dir\file.bin`}} },
		"invalid package ID":    func(c *Content) { c.Packages[0].ID = 0xffffffff },
		"capacity":              func(c *Content) { c.Packages = make([]Package, 1326) },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			d, err := Default()
			if err != nil {
				t.Fatal(err)
			}
			d.Signature = nil
			mutate(&d.Content)
			if _, err := d.Marshal(); err == nil {
				t.Fatal("accepted invalid content")
			}
		})
	}
	file := filepath.Join(t.TempDir(), "not-a-manifest.pb")
	if err := os.WriteFile(file, []byte("opaque replay bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	if data, _, err := Response(Options{File: file}); err == nil || len(data) != 0 {
		t.Fatal("blindly returned malformed custom file")
	}
	// Independent malformed wire: duplicate root token and an unsupported field.
	for _, data := range [][]byte{{0x2a, 1, 'a', 0x2a, 1, 'b'}, {0x32, 0}} {
		if _, err := Parse(data); err == nil {
			t.Fatal("accepted unsupported or duplicate field")
		}
	}
}

func TestPackageSynthesisKeepsPatchChainAndSelectsLocale(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"ps3_globals_0153_fr_0.pkg", "ps3_globals_0153_en_0.pkg", "ps3_globals_0153_en_2.pkg"} {
		writeTestPackage(t, dir, name, 0x153)
	}
	data, stats, err := Response(Options{PackageDir: dir, PackageNamespace: UpdatePackageNamespace})
	if err != nil {
		t.Fatal(err)
	}
	d, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if d.Signature != nil || stats.Packages != 2 {
		t.Fatalf("unsigned patch chain: %+v", stats)
	}
	for _, p := range d.Content.Packages {
		if p.Namespace != UpdatePackageNamespace || !strings.Contains(p.Name, "_en_") {
			t.Fatalf("wrong source: %+v", p)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "broken.pkg"), []byte{1, 2}, 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Response(Options{PackageDir: dir}); err == nil {
		t.Fatal("silently skipped broken package")
	}
}

func TestDefaultResponseIsCachedAndUnaliased(t *testing.T) {
	first, firstStats, err := Response(Options{})
	if err != nil {
		t.Fatal(err)
	}
	wantFirstByte := first[0]
	first[0] ^= 0xff

	second, secondStats, err := Response(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if second[0] != wantFirstByte || firstStats.Packages != secondStats.Packages {
		t.Fatalf("cached default response was mutated or inconsistent")
	}
	k1, err := loadManifestPublicKey()
	if err != nil {
		t.Fatal(err)
	}
	k2, err := loadManifestPublicKey()
	if err != nil || k1 != k2 {
		t.Fatalf("manifest RSA public key was not cached via sync.Once")
	}
}

func writeTestPackage(t *testing.T, dir, name string, id uint16) {
	t.Helper()
	header := make([]byte, 16)
	binary.BigEndian.PutUint16(header, 0x18)
	binary.BigEndian.PutUint16(header[2:], 4)
	binary.BigEndian.PutUint16(header[4:], id)
	binary.BigEndian.PutUint64(header[8:], 0x1122334455667788)
	if err := os.WriteFile(filepath.Join(dir, name), header, 0600); err != nil {
		t.Fatal(err)
	}
}
