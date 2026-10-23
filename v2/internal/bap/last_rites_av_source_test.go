package bap

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestLastRitesAVMusicAndDoorMatchIndependentRawSource(t *testing.T) {
	data, err := os.ReadFile("testdata/last-rites-av-source.json")
	if err != nil {
		t.Fatal(err)
	}
	// Raw field offsets are verified below independently of this proposal's
	// parsed choice rows; the fixture pins complete source bytes and hashes.
	var raw struct {
		Sources []struct {
			Tag    string `json:"tag"`
			SHA256 string `json:"sha256"`
			Hex    string `json:"raw_hex"`
		} `json:"sources"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	blobs := map[string][]byte{}
	for _, row := range raw.Sources {
		blob, err := hex.DecodeString(row.Hex)
		hash := sha256.Sum256(blob)
		if err != nil || hex.EncodeToString(hash[:]) != row.SHA256 || int(binary.BigEndian.Uint32(blob)) != len(blob) {
			t.Fatal("independent source bytes changed", row.Tag, err)
		}
		blobs[row.Tag] = blob
	}
	config := blobs["81096088"]
	word := func(blob []byte, offset int) uint32 { return binary.BigEndian.Uint32(blob[offset:]) }
	if len(config) != 815 || word(config, 376) != 0x8080307e || word(config, 464) != 63 ||
		word(config, 468) != 0xd72f1b3f || word(config, 472) != 0x6277173e {
		t.Fatal("music definition/State classification differs")
	}
	values := []uint32{0xb7ef9e4a, 0x3ee48b7c, 0xdd287424, 0x0b65f03f, 0x20b44e64, 0x817834ef}
	switches := []uint32{0x44ed3f6c, 0x44ed3f6f, 0x44ed3f6e, 0x44ed3f69, 0x44ed3f68, 0x44ed3f6b}
	for index := range values {
		choice, action := 528+index*12, 624+index*12
		if word(config, choice) != values[index] || word(config, choice+4) != EmptyDefinitionHash ||
			word(config, choice+8) != 0xff00ffff || word(config, action) != 0x810960c1 ||
			word(config, action+4) != 0x4a467c68 || word(config, action+8) != switches[index] {
			t.Fatal("raw authored choice/predicate/descriptor changed", index)
		}
	}
	descriptor := blobs["810960c1"]
	if word(descriptor, 4) != 0x52e3a9fe || word(descriptor, 8) != 0x90f8581e || word(descriptor, 32) != 0x810960c9 {
		t.Fatal("exact descriptor/bank events changed")
	}
	controller, err := musicControllerFor(lastRitesAudio, "souvenir_music")
	if err != nil || len(controller.Parameters) != 1 || controller.Parameters[0].DeclaredMask != 63 || len(controller.Parameters[0].Choices) != 6 {
		t.Fatal("typed complete-vector metadata disagrees with raw source", controller, err)
	}
	door := blobs["8108ee88"]
	if word(door, 448) != lastRitesMission || word(door, 452) != 0x3a00004b {
		t.Fatal("door trigger lost its own authored F58:75 volume")
	}
	scenes, err := lastRitesSpec().resolve()
	if err != nil || scenes[32].bindings[StorySensorKey{lastRitesMission, 29, 42}].ID != "door-approach" {
		t.Fatal("registered door input substituted another source", err)
	}
}
