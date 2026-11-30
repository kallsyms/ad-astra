package bap

import (
	"bytes"
	"context"

	"encoding/hex"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"
)

func TestNativeLootPickupRequestAndBounds(t *testing.T) {
	t.Parallel()
	for _, allocation := range []int32{6, 7} {
		payload, err := hex.DecodeString(fmt.Sprintf("02596a3f8fe13200000000ef35ec88000000%x0", allocation))
		if err != nil {
			t.Fatal(err)
		}
		request, valid := ParseLootPickupRequest(payload)
		if !valid || request != (LootPickupRequest{Category: 5, SourceSerial: 0x23f8fe13, SourceCharacter: 0x200000000ef35ec8, AllocationID: allocation}) {
			t.Fatal("actual native allocation pickup changed", request, valid)
		}
		for length := 0; length < len(payload); length++ {
			if _, valid := ParseLootPickupRequest(payload[:length]); valid {
				t.Fatal("accepted truncated loot pickup", length)
			}
		}
		for _, mutate := range []func([]byte){
			func(p []byte) { p[1]++ },
			func(p []byte) { p[2] ^= 0x10 },
			func(p []byte) { p[18] |= 1 },
		} {
			bad := append([]byte(nil), payload...)
			mutate(bad)
			if _, valid := ParseLootPickupRequest(bad); valid {
				t.Fatal("accepted unsupported loot request", bad)
			}
		}
	}
}

func TestNativeLootPickupCompletionIncludesRequiredZeroNonce(t *testing.T) {
	t.Parallel()
	for _, fixture := range []struct {
		sequence uint32
		body     string
	}{
		{67, "00c80259180000043800000000000000000000000800000000"},
		{68, "00c80259180000044800000000000000000000000800000000"},
	} {
		body := buildLootPickupCompletion(fixture.sequence << 4)
		if hex.EncodeToString(body) != fixture.body {
			t.Fatal("typed pickup completion differs from native5348/5356", hex.EncodeToString(body))
		}
		reader := newBubbleReader(body)
		if reader.u(16) != uint64(StatusOK) || reader.u(16) != uint64(GeneratedTokenLootPickup) || reader.u(4) != 1 ||
			int32(uint32(reader.u(32))^0x80000000) != int32(fixture.sequence) ||
			reader.u(32) != 0x80000000 || reader.u(64) != 0 || reader.u(32) != 0x80000000 || !reader.padding() {
			t.Fatal("pickup completion omitted or repurposed its required native nonce")
		}
	}
}

func TestQuestLootRejectedPickupUsesNonSuccessAndRequiredNonce(t *testing.T) {
	t.Parallel()
	validRequest, err := hex.DecodeString("02596a3f8fe13200000000ef35ec8800000060")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name    string
		payload []byte
	}{
		{"malformed-request", []byte{0x02, 0x59}},
		{"unavailable-owned-store", validRequest},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			main := &Session{id: "rejected-loot", role: "main", outbound: make(chan outboundBatch, 1)}
			const requestContext = 734
			batch := runGeneratedMutationRequest(t, ctx, main, requestContext, test.payload, nil)
			if len(batch.messages) != 1 || batch.messages[0].msgID != MsgGeneratedResponse || batch.messages[0].context != requestContext {
				t.Fatal("rejected pickup did not retain its request context", batch)
			}
			body := batch.messages[0].payload
			if len(body) != 25 {
				t.Fatal("rejected pickup omitted its required nonce", len(body))
			}
			reader := newBubbleReader(body)
			if reader.u(16) != uint64(StatusOK) || reader.u(16) != uint64(GeneratedTokenLootPickup) {
				t.Fatal("rejected pickup changed its transport or method header")
			}
			if reader.u(4)-1 != uint64(lootPickupRejected) || reader.u(32) != 0x80000000 {
				t.Fatal("rejected pickup encoded success or a fabricated family version")
			}
			if reader.u(32) != 0x80000000 || reader.u(64) != 0 || reader.u(32) != 0x80000000 || !reader.padding() {
				t.Fatal("rejected pickup invented a reward nonce or nonzero padding")
			}
		})
	}
}

func TestNativeLootAllocationHardwareCreateAndClear(t *testing.T) {
	t.Parallel()
	const root = "../../../testdata/research/ps3/analysis/20261014-scattered-pack-loot-producer/"
	for _, fixture := range []struct {
		name, digest string
		counter      *int32
		slots        []lootAllocation
	}{
		{"selected-5136.bin", "2d124325e0c37cf63e35d16901c6bb058a787c95e505db078ee6da23943f1314", resourcePointer(int32(8)), []lootAllocation{
			{Slot: 1, RawKind: 0x87af, Quantity: 1, Category: 5, SourceSerial: 0x23f8fe13, SourceCharacter: 0x200000000ef35ec8, AllocationID: 6},
			{Slot: 2, RawKind: 0x82e2, Quantity: 1, Category: 5, SourceSerial: 0x23f8fe13, SourceCharacter: 0x200000000ef35ec8, AllocationID: 7, HasExtras: true},
		}},
		{"selected-5347.bin", "de00f6155ef47509b05eb0698307ec1cc0d71488ed4890c46c2d744453a67db8", nil, []lootAllocation{{Slot: 1, RawKind: -1}}},
		{"selected-5355.bin", "5612e800ef616c808de83ce05d140cf5bacaffc1aa1256816da4aa8b3f651335", nil, []lootAllocation{{Slot: 2, RawKind: -1, HasExtras: true}}},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			body, err := os.ReadFile(root + fixture.name)
			if err != nil {
				t.Fatal("independent native allocation fixture changed", err)
			}
			decoded, err := decodeLootAllocationDelta(body)
			if err != nil || !reflect.DeepEqual(decoded, lootAllocationDelta{Counter: fixture.counter, Slots: fixture.slots}) {
				t.Fatalf("native allocation mismatch: %+v %v", decoded, err)
			}
		})
	}
}

func TestQuestLootDeltaIsSparseAndRetiresConsumedSlots(t *testing.T) {
	t.Parallel()
	state := lootAllocationDelta{Counter: resourcePointer(int32(9)), Slots: []lootAllocation{
		{Slot: 0, RawKind: -1},
		{Slot: 1, RawKind: 0x8c35, Quantity: 4, Category: 5, SourceSerial: 0x23f8fe13, SourceCharacter: 0x200000000ef35ec8, AllocationID: 8},
	}}
	body, err := buildLootAllocationDelta(state)
	if err != nil {
		t.Fatal(err)
	}
	spans, err := selectedFieldSpans(body)
	if err != nil {
		t.Fatal(err)
	}
	for field, span := range spans {
		if span.Present != (field == 10) {
			t.Fatal("loot publication changed unrelated selected state", field)
		}
	}
	decoded, err := decodeLootAllocationDelta(body)
	if err != nil || !reflect.DeepEqual(decoded, state) {
		t.Fatal("current active and consumed allocation state did not roundtrip", decoded, err)
	}
	for _, bad := range []lootAllocation{
		{Slot: 64, RawKind: -1},
		{Slot: 1, RawKind: -1, Quantity: 4},
		{Slot: 1, RawKind: 0x8c35, Quantity: 4, Category: 5},
		{Slot: 1, RawKind: 0x8c35, Quantity: 4, Category: 5, SourceCharacter: 0x200000000ef35ec8, AllocationID: 8, HasExtras: true},
	} {
		if _, err := buildLootAllocationDelta(lootAllocationDelta{Slots: []lootAllocation{bad}}); err == nil {
			t.Fatal("accepted unsupported native loot allocation", bad)
		}
	}
}

// Independently compare the encoder's allocation field bits to hardware, rather
// than relying only on a decoder/encoder round trip using shared metadata.
func TestNativeLootAllocationEncoderUsesHardwareFieldBits(t *testing.T) {
	t.Parallel()
	const root = "../../../testdata/research/ps3/analysis/20261014-scattered-pack-loot-producer/"
	for _, fixture := range []struct {
		name  string
		state lootAllocationDelta
		clear bool
	}{
		{
			name: "selected-5136.bin",
			state: lootAllocationDelta{
				Counter: resourcePointer(int32(8)),
				Slots: []lootAllocation{{Slot: 1, RawKind: 0x87af, Quantity: 1, Category: 5,
					SourceSerial: 0x23f8fe13, SourceCharacter: 0x200000000ef35ec8, AllocationID: 6}},
			},
		},
		{
			name: "selected-5347.bin", clear: true,
			state: lootAllocationDelta{Slots: []lootAllocation{{Slot: 1, RawKind: -1}}},
		},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			native, err := os.ReadFile(root + fixture.name)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := buildLootAllocationDelta(fixture.state)
			if err != nil {
				t.Fatal(err)
			}
			read := func(body []byte) []selectedFieldSpan {
				fields, err := scanSelectedSchemaState(newBubbleReader(body), SchemaSelectedCharacter, -1, 0, true)
				if err != nil {
					t.Fatal(err)
				}
				return fields
			}
			nativeFields, encodedFields := read(native), read(encoded)
			var want, got SchemaBitWriter
			if fixture.clear {
				copySchemaBits(&want, native, nativeFields[10].Start, nativeFields[10].End)
				copySchemaBits(&got, encoded, encodedFields[10].Start, encodedFields[10].End)
			} else {
				// Hardware also updates another slot with optional weapon extras.
				// Compare the counter and exact complete no-extras slot1 only.
				nativeCounter, encodedCounter := nativeFields[10].Children[0], encodedFields[10].Children[0]
				copySchemaBits(&want, native, nativeCounter.Start, nativeCounter.End)
				copySchemaBits(&got, encoded, encodedCounter.Start, encodedCounter.End)
				nativeSlot, encodedSlot := nativeFields[10].Children[1].Children[1], encodedFields[10].Children[1].Children[1]
				copySchemaBits(&want, native, nativeSlot.Start, nativeSlot.End)
				copySchemaBits(&got, encoded, encodedSlot.Start, encodedSlot.End)
			}
			if !bytes.Equal(want.Bytes(), got.Bytes()) {
				t.Fatalf("native allocation field bits changed: %x != %x", got.Bytes(), want.Bytes())
			}
		})
	}
}
