package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestEchoNativeCarryParentCycle(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/echo_charge_parent_cycle.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Records []struct {
			Sequence           uint32 `json:"sequence"`
			HasParent          bool   `json:"has_parent"`
			ParentCharacterKey string `json:"parent_character_key"`
			BodyHex            string `json:"body_hex"`
		} `json:"records"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Records) != 6 {
		t.Fatal("native fixture lost a pickup/drop transition")
	}
	for _, sample := range fixture.Records {
		body, err := hex.DecodeString(sample.BodyHex)
		if err != nil {
			t.Fatal(err)
		}
		update, err := DecodeStorySense(body)
		if err != nil {
			t.Fatalf("native sequence %d: %v", sample.Sequence, err)
		}
		wantKey, err := strconv.ParseUint(sample.ParentCharacterKey, 16, 64)
		if err != nil {
			t.Fatal(err)
		}
		matched := 0
		for _, record := range update.Records {
			if record.Sensor != (StorySensorKey{0x8e24a7e8, 4, 122}) {
				continue
			}
			matched++
			object, ok := record.ObjectState()
			if !ok || object.Generation != 1 || !object.HasLiveEntity || record.Sequence != sample.Sequence {
				t.Fatalf("native carry lifetime changed: %+v", record)
			}
			parent, ok := object.BoundEntity()
			if !ok || parent.HasParent != sample.HasParent || parent.ParentCharacterKey != wantKey {
				t.Fatalf("native parent identity changed at sequence %d: %+v", sample.Sequence, parent)
			}
		}
		if matched != 1 {
			t.Fatalf("sequence %d has %d matching carry records", sample.Sequence, matched)
		}
	}
}

func TestEchoNativeCarryDepositAcknowledgment(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/echo_charge_deposit_ack.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Records []struct {
			Sequence uint32 `json:"sequence"`
			Revision int32  `json:"interaction_revision"`
			Active   bool   `json:"active"`
			BodyHex  string `json:"body_hex"`
		} `json:"records"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Records) != 2 {
		t.Fatal("native fixture lost the acknowledgment or withdrawal")
	}
	for _, sample := range fixture.Records {
		body, err := hex.DecodeString(sample.BodyHex)
		if err != nil {
			t.Fatal(err)
		}
		update, err := DecodeStorySense(body)
		if err != nil {
			t.Fatalf("native revision %d: %v", sample.Revision, err)
		}
		matched := 0
		for _, record := range update.Records {
			if record.Sensor != (StorySensorKey{0x8e24a7e8, 4, 125}) {
				continue
			}
			matched++
			object, ok := record.ObjectState()
			if !ok || object.Generation != 2 || !object.HasLiveEntity || record.Sequence != sample.Sequence {
				t.Fatalf("native socket lifetime changed: %+v", record)
			}
			interaction, ok := object.Interaction()
			if !ok || interaction.Revision != sample.Revision || interaction.Active != sample.Active {
				t.Fatalf("native interaction changed: %+v", interaction)
			}
		}
		if matched != 1 {
			t.Fatalf("revision %d has %d matching socket records", sample.Revision, matched)
		}
	}
}
