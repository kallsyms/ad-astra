package investment

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestInstalledGhostPatternsMatchIndependentPackageFields(t *testing.T) {
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261010-installed-ghost-pattern/contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Count          int    `json:"installed_metadata_count"`
		MetadataPrefix string `json:"installed_metadata_prefix_hex"`
		Items          []struct {
			Kind       uint16 `json:"compact_kind"`
			Hash       uint32 `json:"public_hash"`
			Definition string `json:"definition_body_hex"`
			SHA        string `json:"sha256"`
			KindRecord string `json:"kind_record_hex"`
			Tag        string `json:"tag"`
			Offset     int    `json:"offset"`
			Metadata   string `json:"installed_metadata_row"`
			APIPattern int    `json:"public_manifest_pattern"`
		} `json:"items"`
		Controls []struct {
			Definition string `json:"definition_body_hex"`
			Pattern    int    `json:"hardware_pattern"`
		} `json:"hardware_controls"`
	}
	if err = json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Count != InstalledGhostPatternCount || len(fixture.Items) != 3 || len(fixture.Controls) != 3 {
		t.Fatal("incomplete installed-pattern evidence")
	}
	decode := func(encoded string) []byte {
		t.Helper()
		b, e := hex.DecodeString(encoded)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	prefix := decode(fixture.MetadataPrefix)
	if len(prefix) != 32 || binary.BigEndian.Uint32(prefix[12:]) != 0x80800184 || binary.BigEndian.Uint32(prefix[20:]) != 0x808033bc || binary.BigEndian.Uint32(prefix[4:]) != uint32(fixture.Count) || binary.BigEndian.Uint32(prefix[16:]) != uint32(fixture.Count) || binary.BigEndian.Uint32(prefix) < uint32(32+fixture.Count*24) {
		t.Fatal("installed raw table schema/count/extent differs")
	}
	patternField := func(b []byte) int {
		t.Helper()
		payload := 12 + int(binary.BigEndian.Uint32(b[12:]))
		if payload < 4 || payload+72 > len(b) || binary.BigEndian.Uint32(b[payload-4:]) != 0x80801706 {
			t.Fatal("wrong installed equipping extent/schema")
		}
		return int(int16(binary.BigEndian.Uint16(b[payload+0x38:])))
	}
	for _, item := range fixture.Items {
		definition, kind := decode(item.Definition), decode(item.KindRecord)
		if fmt.Sprintf("%x", sha256.Sum256(definition)) != item.SHA || len(kind) != 12 || binary.BigEndian.Uint32(kind) != item.Hash || binary.BigEndian.Uint32(definition[0x30:]) != item.Hash {
			t.Fatal("installed identity/hash differs")
		}
		if fmt.Sprintf("%08x", binary.BigEndian.Uint32(kind[8:])) != item.Tag || item.Offset != 32+int(item.Kind-0x8000)*12 {
			t.Fatal("wrong active kind-to-definition join")
		}
		pattern := patternField(definition)
		got, ok := InstalledGhostWeaponPattern(item.Kind, item.Hash)
		if !ok || got != pattern || got < 0 || got >= fixture.Count || len(decode(item.Metadata)) != 24 {
			t.Fatalf("installed %04x pattern=%d, package=%d", item.Kind, got, pattern)
		}
		api, ok := APIItemByRawKind(item.Kind)
		if !ok || api.Hash != item.Hash || api.Visual.WeaponPattern != item.APIPattern || item.APIPattern < fixture.Count {
			t.Fatal("public API metadata changed or does not reproduce the mismatch")
		}
		for _, foreign := range []uint32{0, item.Hash ^ 1, 0xffffffff} {
			if _, ok := InstalledGhostWeaponPattern(item.Kind, foreign); ok {
				t.Fatal("substituted foreign public identity")
			}
		}
	}
	for _, control := range fixture.Controls {
		if got := patternField(decode(control.Definition)); got != control.Pattern {
			t.Fatalf("package field disagrees with independent hardware control %d/%d", got, control.Pattern)
		}
	}
	for _, kind := range []uint16{0x835e, 0x8e0e, 0x8dbd, 0x91c9, 0xffff} {
		if _, ok := InstalledGhostWeaponPattern(kind, 523184150); ok {
			t.Fatal("manufactured installed mapping for an unjoined item")
		}
	}
}
