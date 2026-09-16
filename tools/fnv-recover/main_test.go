package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKnownHashes(t *testing.T) {
	for _, tc := range []struct {
		name string
		a    bool
		want uint32
	}{
		{"", false, 0x811c9dc5},
		{"titan", false, 0xd9e0e1e1},
		{"action_mock_objective_type", false, 0x66a8938f},
		{"hello", true, 0x4f9f2cab},
	} {
		if got := hash(tc.name, tc.a); got != tc.want {
			t.Fatalf("%q = %08x, want %08x", tc.name, got, tc.want)
		}
	}
	for _, suffix := range []string{"", "_common", "é", "\x00\xff"} {
		if got := reverse(extend(0x12345678, suffix, false), suffix); got != 0x12345678 {
			t.Fatalf("reverse %q = %08x", suffix, got)
		}
	}
}

func TestSearchAndCollisionRetention(t *testing.T) {
	// These prefixes collide; the search must preserve both candidates.
	words := []string{"titan", "eflg", "crossing", "tank", "tower", "common"}
	for _, triple := range []bool{false, true} {
		targets := map[uint32]*target{}
		for _, a := range words {
			for _, b := range words {
				if triple {
					for _, c := range words {
						targets[hash(a+"_"+b+"_"+c, false)] = &target{}
					}
				} else {
					targets[hash(a+"_"+b, false)] = &target{}
				}
			}
		}
		meet(targets, words, triple, "_")
		for h, tgt := range targets {
			if len(tgt.Matches) == 0 {
				t.Fatalf("missed %08x", h)
			}
			for _, m := range tgt.Matches {
				if hash(m.Name, false) != h {
					t.Fatalf("bad match %+v", m)
				}
			}
		}
	}
	// Empty string and eflg_crossing_tank are a real 32-bit FNV1 collision.
	targets := map[uint32]*target{hash("_common", false): {}}
	meet(targets, []string{"", "eflg_crossing_tank", "common"}, false, "_")
	if len(targets[hash("_common", false)].Matches) != 2 {
		t.Fatal("lost colliding prefix")
	}
}

func TestDictionaryAndAffixes(t *testing.T) {
	targets := map[uint32]*target{0x40aebf90: {}, hash("gv_tower_common_0", false): {}}
	counts := map[string]int{}
	n, err := dictionary(strings.NewReader("ACT_tower_common\r\n"), targets, counts)
	if err != nil || n != 1 || counts["tower"] != 1 || len(targets[0x40aebf90].Matches) != 1 {
		t.Fatalf("dictionary: %d %v %+v", n, err, counts)
	}
	if err := affixes(strings.NewReader("tower_common\n"), targets, []string{"gv_"}, []string{"_0"}); err != nil {
		t.Fatal(err)
	}
	if len(targets[hash("gv_tower_common_0", false)].Matches) != 1 {
		t.Fatal("missed affixed word")
	}
}

func TestInventory(t *testing.T) {
	dir := t.TempDir()
	source := "package sample\n// 0xdeadbeef\nconst a = 0xd9e0e1e1\nconst b = 14239492\nconst c = \"0x40aebf90\"\nconst d = 0x60000019d4579372\n"
	if err := os.WriteFile(filepath.Join(dir, "source.go"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "source_test.go"), []byte("package sample\nconst excluded = 0xdeadbeef\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := inventory([]string{dir})
	if err != nil || len(got) != 3 || got[0xd9e0e1e1] == nil || got[14239492] == nil || got[0x40aebf90] == nil {
		t.Fatalf("inventory: %v %+v", err, got)
	}
}
