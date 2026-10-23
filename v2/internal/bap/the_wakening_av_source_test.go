package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestWakeningAVIndependentRouteGeometryAndReachedMusicBranches(t *testing.T) {
	raw, err := os.ReadFile("testdata/the-wakening-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Sources []struct {
			Tag, SHA256 string
			Hex         string `json:"raw_hex"`
		}
		Routes []struct {
			Key, Name, Config string
			Index             int
			Offset            int    `json:"volume_reference_offset"`
			Hex               string `json:"volume_reference_hex"`
			Volume            struct {
				Key              string
				Minimum, Maximum [3]float64
			}
		}
		MusicParameters []struct {
			Index      int
			Config     string
			Parameters []struct {
				Offset  int
				Name    string `json:"name_hash"`
				Choices []struct {
					Offset int
					Mask   uint32 `json:"mask_bit"`
					Value  string `json:"value_hash"`
				}
			}
		} `json:"music_parameters"`
		MusicBranches []struct {
			Controller string
			Bit        uint32 `json:"allowed_bit"`
			Value      string
			Media      []string `json:"reachable_media"`
			BankHash   string   `json:"bank_sha256"`
		} `json:"music_branches"`
		Rejected struct {
			Positions [][3]float64
			Predicate struct{ Minimum, Maximum [3]float64 }
		} `json:"rejected_ritual_anchor"`
	}
	if err = json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	blobs := map[string][]byte{}
	for _, row := range source.Sources {
		b, err := hex.DecodeString(row.Hex)
		if err != nil {
			t.Fatal(err)
		}
		h := sha256.Sum256(b)
		if hex.EncodeToString(h[:]) != row.SHA256 {
			t.Fatal("independent source hash changed", row.Tag)
		}
		blobs[row.Tag] = b
	}
	for _, route := range theWakeningAVRoutes {
		found := false
		for _, row := range source.Routes {
			if row.Key != fmt.Sprintf("%08x", route.Registry) || row.Name != route.Name {
				continue
			}
			found = true
			b := blobs[row.Config]
			ref, err := hex.DecodeString(row.Hex)
			if err != nil || row.Offset != 448 || len(b) < 456 || len(ref) != 8 || hex.EncodeToString(b[448:456]) != row.Hex || ref[4] != 58 || row.Volume.Key != fmt.Sprintf("%08x:58:%d", binary.BigEndian.Uint32(ref), binary.BigEndian.Uint16(ref[6:])) {
				t.Fatal("route lost installed volume binding", route, row)
			}
			for i := range 3 {
				if row.Volume.Minimum[i] >= row.Volume.Maximum[i] {
					t.Fatal("invalid source geometry", row)
				}
			}
		}
		if !found {
			t.Fatal("new route has no independent source", route)
		}
	}
	for _, controller := range source.MusicParameters {
		b := blobs[controller.Config]
		for _, param := range controller.Parameters {
			if binary.BigEndian.Uint32(b[param.Offset:]) != 0xa26a34dd {
				t.Fatal("source parameter is not native music Switch", controller.Index)
			}
			for _, choice := range param.Choices {
				if fmt.Sprintf("%08x", binary.BigEndian.Uint32(b[choice.Offset:])) != choice.Value {
					t.Fatal("source choice differs", choice)
				}
				reached := false
				for _, branch := range source.MusicBranches {
					if branch.Controller == fmt.Sprintf("995fbd7f:5:%d", controller.Index) && branch.Bit == choice.Mask {
						reached = len(branch.Media) > 0 && branch.Value == choice.Value && len(branch.BankHash) == 64
					}
				}
				if reached != (choice.Mask != 8) {
					t.Fatal("music policy confused reached normal arrangements with unsupported8", controller.Index, choice.Mask, reached)
				}
			}
		}
	}
	for _, p := range source.Rejected.Positions {
		inside := true
		for i := range 3 {
			inside = inside && p[i] >= source.Rejected.Predicate.Minimum[i] && p[i] <= source.Rejected.Predicate.Maximum[i]
		}
		if inside {
			t.Fatal("known-bad Grave anchor no longer outside native ritual predicate", p)
		}
	}
}
