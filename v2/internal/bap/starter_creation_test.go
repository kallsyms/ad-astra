package bap

import (
	"bytes"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

//go:embed testdata/starter-native-creation-retail.json
var starterNativeCreationRetail []byte

func TestCreatedStarterArmorAndGhostMatchCompleteRetailBodies(t *testing.T) {
	t.Parallel()

	var fixture struct {
		Records []struct {
			Class   string `json:"class"`
			RawKind uint16 `json:"raw_kind"`
			BodyHex string `json:"body_hex"`
		} `json:"records"`
	}
	if err := json.Unmarshal(starterNativeCreationRetail, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, class := range []string{"titan", "warlock"} {
		t.Run(class, func(t *testing.T) {
			bodies := make(map[uint16][]byte)
			for _, record := range fixture.Records {
				if record.Class != class {
					continue
				}
				body, err := hex.DecodeString(record.BodyHex)
				if err != nil || len(body) != 155 || bodies[record.RawKind] != nil {
					t.Fatal("invalid/duplicate complete native starter fixture", err)
				}
				bodies[record.RawKind] = body
			}
			if len(bodies) != 6 {
				t.Fatal("expected five armor and one Ghost retail body")
			}
			store, err := dbfixture.Open(t.Context(), filepath.Join(t.TempDir(), "starter.sqlite"), "account")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			created, err := store.CreateCharacter(t.Context(), db.CreateCharacterInput{Class: class, Race: "human", Gender: "masculine"})
			if err != nil {
				t.Fatal(err)
			}
			payload, err := ProjectCharacterInventory(t.Context(), store, created.Character.ID, 1)
			if err != nil {
				t.Fatal(err)
			}
			list, err := ParseResourceListPayload(payload)
			if err != nil {
				t.Fatal(err)
			}
			matched := make(map[uint16]bool)
			for _, parent := range list.Parents {
				for _, child := range parent.Children {
					if child.Token != runtimeItemChildToken {
						continue
					}
					actual, err := DecodeRuntimeItemState(child.Body)
					if err != nil {
						t.Fatal(err)
					}
					body, relevant := bodies[actual.RawKind]
					if !relevant {
						continue
					}
					if actual.Key != child.Key || matched[actual.RawKind] {
						t.Fatal("native starter identity mismatch/duplicate")
					}
					// Normalize only the captured 64-bit key after presence bit0.
					// Every other retail bit, including all talent state, stays held.
					want := bytes.Clone(body)
					for bit := 0; bit < 64; bit++ {
						position := bit + 1
						mask := byte(1 << (7 - position%8))
						want[position/8] &^= mask
						if child.Key&(uint64(1)<<uint(63-bit)) != 0 {
							want[position/8] |= mask
						}
					}
					if !bytes.Equal(child.Body, want) {
						expected, _ := DecodeRuntimeItemState(want)
						t.Fatalf("kind%d differs from complete retail body: actual%+v expected%+v", actual.RawKind, actual, expected)
					}
					matched[actual.RawKind] = true
				}
			}
			if len(matched) != 6 {
				t.Fatalf("matched %d complete starter bodies, want6", len(matched))
			}
		})
	}
}
