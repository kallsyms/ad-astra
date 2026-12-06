package manifest

import (
	"encoding/json"
	"testing"

	"github.com/kallsyms/ad-astra/internal/wire"
)

func TestCustomUnsignedCatalogPreservesNamespaceAndLicensePolicy(t *testing.T) {
	product := "local-store-product"
	d := Document{Content: Content{
		Namespaces:   []Namespace{{ID: 0xb0000002, Path: "custom-packages"}},
		Entitlements: []Entitlement{{ID: 0xe0100042, UnknownAC: 2, StoreProductID: &product}},
		Packages:     []Package{{Namespace: 0xb0000002, ID: 0x25c, Name: "ps4_cosmo_025c_2.pkg", HeaderID64: 123}}, GUID: "custom-content",
	}}
	data, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := ParseJSON(data)
	if err != nil {
		t.Fatal(err)
	}
	response, err := doc.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	fields, err := wire.Parse(response)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Content.Packages) != 1 || len(fields) != 4 {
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
			d := Document{Content: Content{GUID: "orbis", Entitlements: []Entitlement{{ID: 1}}, Packages: []Package{{Namespace: BasePackageNamespace, ID: 101, HeaderID64: 12345, Name: "ps4_test_0065_0.pkg"}}}}
			if err := d.Content.Validate(); err != nil {
				t.Fatal(err)
			}
			mutate(&d.Content)
			if _, err := d.Marshal(); err == nil {
				t.Fatal("accepted invalid content")
			}
		})
	}
	// Independent malformed wire: duplicate root token and an unsupported field.
	for _, data := range [][]byte{{0x2a, 1, 'a', 0x2a, 1, 'b'}, {0x32, 0}} {
		if _, err := Parse(data); err == nil {
			t.Fatal("accepted unsupported or duplicate field")
		}
	}
}
