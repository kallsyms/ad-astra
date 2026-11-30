package bap

import (
	"bufio"
	"os"
	"testing"
)

func TestNativeActorSensedArrayPreservesFollowingFields(t *testing.T) {
	t.Parallel()
	// Independent May28 Guardian and June16 Tower initializations. Native
	// 808047ac at0115ebf8 contains four optional u31 entries (4x4-byte stride).
	// The actor authority ends at550 in these full native records; the sensed
	// schema starts at554 after its own presence/flag/reset/state-presence bits.
	for _, test := range []struct {
		name, source string
		frame        int
		key          StorySensorKey
	}{
		{"guardian", guardianSource, 2225, StorySensorKey{0x9243dffb, 2, 5}},
		{"tower", "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl", 840, StorySensorKey{0x8cc31436, 2, 45}},
	} {
		t.Run(test.name, func(t *testing.T) {
			path, err := resolveRepoRelativePath(test.source)
			if err != nil {
				t.Fatal(err)
			}
			file, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			scanner := bufio.NewScanner(file)
			scanner.Buffer(make([]byte, 65536), 4<<20)
			var record initialSensorRecord
			for scanner.Scan() {
				frame, err := parseFixtureFrame(scanner.Bytes())
				if err != nil {
					t.Fatal(err)
				}
				if frame.FrameOrder != test.frame || frame.ID != int(MsgSelectedAccountResp) {
					continue
				}
				response, err := ParseSelectedAccountResponse(frame.Payload)
				if err != nil {
					t.Fatal(err)
				}
				if response.RowKind != SASensorAuthUpdate {
					continue
				}
				records, err := readInitialSensorRecords(response.Body)
				if err != nil {
					continue
				}
				if found, ok := records[test.key]; ok {
					record = found
					break
				}
			}
			if err := scanner.Err(); err != nil {
				t.Fatal(err)
			}
			if record.Bits != 974 {
				t.Fatalf("native actor record missing or changed: %d bits", record.Bits)
			}
			r := newBubbleReader(record.Data)
			r.Position = 550
			if !r.bit() || r.bit() || !r.bit() || !r.bit() {
				t.Fatal("native sensed initialization header changed")
			}
			state := readOpaqueBits(r, 388)
			sequence := r.u(32)
			if r.err != nil || r.Position != record.Bits {
				t.Fatal("native sensed extent", r.err, r.Position)
			}
			// Place the independent native sensed state into its C06 framing.
			var writer SchemaBitWriter
			writer.WriteUint(0, 10)
			writer.WriteBit(true)
			writer.WriteUint(uint64(test.key.Key), 32)
			writer.WriteUint(3, 7)
			writer.WriteUint(uint64(test.key.Index+32768), 16)
			writer.WriteBit(true)
			writeOpaqueBits(&writer, state, 388)
			writer.WriteUint(sequence, 32)
			writer.WriteBit(false)
			update, err := DecodeStorySense(writer.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			if len(update.Records) != 1 || update.Records[0].Sensor != test.key {
				t.Fatal("native actor identity lost")
			}
			actor := update.Records[0]
			entries := actor.SchemaFields[4].Children[0].Children
			if len(entries) != 4 {
				t.Fatalf("native actor array has%d entries", len(entries))
			}
			if actor.NativeFields[6] != 1 || actor.NativeFields[8] != 15 || actor.NativeFields[9] != 15 || actor.Sequence != 0 {
				t.Fatalf("actor fields after array shifted: %#v sequence%d", actor.NativeFields, actor.Sequence)
			}
			if _, err := DecodeStorySense(writer.Bytes()[:len(writer.Bytes())-1]); err == nil {
				t.Fatal("truncated actor sequence accepted")
			}
		})
	}
}
