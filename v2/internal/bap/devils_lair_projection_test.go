package bap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func strikeProjectionFixture(t *testing.T) []byte {
	t.Helper()
	path, err := resolveRepoRelativePath(devilsLairProjectionSource)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestDevilsLairProjectionNativeAuthority(t *testing.T) {
	data, err := readDevilsLairProjection(bytes.NewReader(strikeProjectionFixture(t)))
	if err != nil {
		t.Fatal(err)
	}
	if len(data.rows) != 42 || len(devilsLairProjectionRows) != 19 {
		t.Fatalf("rows=%d commands=%d", len(data.rows), len(devilsLairProjectionRows))
	}
	records, ownedPlayers := 0, 0
	for row, response := range data.rows {
		parsed, err := parseSensorInitializationRecords(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		for i, record := range parsed.Records {
			records++
			audit := data.audit[row].Records[i]
			if got := fmt.Sprintf("%x", sha256.Sum256(record.Data)); got != audit.SourceSHA256 {
				t.Fatalf("native payload changed at frame%d %+v", row.frame, record.Key)
			}
			if record.Key.Variant == 15 || record.Key.Variant == 17 || record.Key.Variant == 34 {
				t.Fatalf("unowned stats/cleanup retained: %+v", record.Key)
			}
			if record.Key.Variant == 12 {
				ownedPlayers++
				if record.Key.Key != 0x4786c0e0 || record.Key.Index != 5 || strings.HasPrefix(data.audit[row].Command, "encounter.") {
					t.Fatalf("foreign/combat player replay: %+v", record.Key)
				}
			}
			if audit.SourceSense || audit.SenseSchema != nil && (record.Bits != audit.AuthorityEnd+1 || bitAt(record.Data, record.Bits-1) != 0) {
				t.Fatal("captured sensed state retained")
			}
		}
	}
	if records != 138 || ownedPlayers == 0 {
		t.Fatalf("records=%d players=%d", records, ownedPlayers)
	}
	// Fixed Shank actors use generation 1 for 1c and generation 2 for 3c.
	for _, stage := range []struct {
		name       string
		generation uint64
	}{{"1c", 1}, {"3c", 2}} {
		actors := map[int]bool{}
		for _, row := range devilsLairProjectionRows["encounter.activate/devils_lair_refinery_"+stage.name] {
			parsed, _ := parseSensorInitializationRecords(data.rows[row].Body)
			for _, record := range parsed.Records {
				if record.Key.Variant != 2 {
					continue
				}
				if record.Key.Key != 0x4c63792c || bitAt(record.Data, 1) == 0 || bitAt(record.Data, 2) == 0 || readMSBUintBits(record.Data, 3, 31) != stage.generation {
					t.Fatalf("wrong Shank authority in %s: %+v", stage.name, record.Key)
				}
				actors[record.Key.Index] = true
			}
		}
		for _, index := range []int{28, 29, 30, 31, 33, 34, 35, 36} {
			if !actors[index] {
				t.Fatalf("%s missing actor%d", stage.name, index)
			}
		}
		if len(actors) != 8 {
			t.Fatalf("%s actor count %d", stage.name, len(actors))
		}
	}
}

func TestDevilsLairProjectionLateSequenceClocks(t *testing.T) {
	data, err := readDevilsLairProjection(bytes.NewReader(strikeProjectionFixture(t)))
	if err != nil {
		t.Fatal(err)
	}
	changed := 0
	for row, response := range data.rows {
		body := append([]byte(nil), response.Body...)
		captured := uint32(readMSBUintBits(body, 9, 32))
		outgoing := captured + 50000
		writeMSBUintBits(body, 9, 32, uint64(outgoing))
		projected, err := rebaseMissionSequenceEffects("devils-lair", body, captured)
		if err != nil {
			t.Fatalf("frame%d: %v", row.frame, err)
		}
		before, _ := readInitialSensorRecords(body)
		after, err := readInitialSensorRecords(projected)
		if err != nil {
			t.Fatal(err)
		}
		if len(before) != len(after) {
			t.Fatal("record count changed")
		}
		for key, record := range before {
			result := after[key]
			if record.Bits == result.Bits && bytes.Equal(record.Data, result.Data) {
				continue
			}
			changed++
			if key.Variant != 5 || record.Bits != result.Bits || readMSBUintBits(record.Data, 2, 32)^0x80000000 != uint64(captured-1) || readMSBUintBits(result.Data, 2, 32)^0x80000000 != uint64(outgoing-1) {
				t.Fatalf("unexpected clock rewrite frame%d %+v", row.frame, key)
			}
			for bit := range record.Bits {
				if bit < 2 || bit >= 34 {
					if bitAt(record.Data, bit) != bitAt(result.Data, bit) {
						t.Fatal("unrelated sequence state changed")
					}
				}
			}
		}
	}
	if changed < 3 {
		t.Fatalf("only %d fresh sequence starts exercised", changed)
	}
}

func TestDevilsLairProjectionRejectsDamagedFixture(t *testing.T) {
	original := strikeProjectionFixture(t)
	lines := bytes.Split(bytes.TrimSpace(original), []byte("\n"))
	for _, kind := range []string{"missing", "duplicate", "foreign-name", "sensed", "payload", "direction"} {
		t.Run(kind, func(t *testing.T) {
			copyLines := append([][]byte(nil), lines...)
			switch kind {
			case "missing":
				copyLines = copyLines[:len(copyLines)-1]
			case "duplicate":
				copyLines = append(copyLines, copyLines[1])
			default:
				var row map[string]any
				if err := json.Unmarshal(copyLines[1], &row); err != nil {
					t.Fatal(err)
				}
				switch kind {
				case "direction":
					row["direction"] = "client_to_server"
				case "foreign-name":
					row["records"].([]any)[0].(map[string]any)["name"] = "unrelated"
				case "sensed":
					row["records"].([]any)[0].(map[string]any)["source_sense_present"] = true
				case "payload":
					s := row["payload_hex"].(string)
					row["payload_hex"] = s[:len(s)-2]
				}
				copyLines[1], _ = json.Marshal(row)
			}
			if _, err := readDevilsLairProjection(bytes.NewReader(bytes.Join(copyLines, []byte("\n")))); err == nil {
				t.Fatal("damaged fixture accepted")
			}
		})
	}
}

func TestDevilsLairProjectionUnprovenCompletionFails(t *testing.T) {
	a := &activityInstance{kind: "devils-lair"}
	for _, name := range []string{"devils_lair_walker", "devils_lair_sepiks"} {
		if err := a.projectDevilsLair(context.Background(), game.Command{Type: "objective.complete", Objective: name}); err == nil {
			t.Fatalf("unproven %s completion accepted", name)
		}
	}
}
