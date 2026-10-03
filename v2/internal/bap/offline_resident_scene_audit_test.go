//go:build offlineaudit

package bap

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// This inventory observes registration and retained changes independently of
// the generated snapshot. It never uses target authority to initialize it.
func TestOfflineResidentSceneHistory(t *testing.T) {
	for _, run := range []string{"20260616-161919", "20260727-105633", "20260729-221514", "20260728-122404"} {
		source := filepath.Join("../../../captures/ps3/traffic", run, "decrypted/decrypted_bap.jsonl")
		if run == "20260727-105633" || run == "20260729-221514" {
			source = filepath.Join("../../../.d1/runlogs/strike-matchmaking-20260914", run, "decrypted_bap.jsonl")
		}
		file, err := os.Open(source)
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 65536), 16<<20)
		connection := -1
		type observation struct {
			frame, count int
			current      int32
			record       initialSensorRecord
		}
		prior := map[string]observation{}
		currents := map[int]int32{}
		for scanner.Scan() {
			var frame auditInputFrame
			if err := json.Unmarshal(scanner.Bytes(), &frame); err != nil {
				t.Fatal(err)
			}
			if frame.Kind == "bap_connection" {
				connection++
				currents[connection] = -1
			}
			if frame.Kind != "bap_frame" {
				continue
			}
			payload, err := hex.DecodeString(frame.PayloadHex)
			if err != nil {
				t.Fatal(err)
			}
			if frame.ID == MsgSelectedAccountReq {
				req, err := ParseSelectedAccountRequest(payload)
				if err != nil {
					t.Fatal(err)
				}
				if req.Kind == SAClientAuthoritativeDataUpdate {
					if d, ok := decodeWorldAuthority(req.Body); ok && d.Current != nil {
						currents[connection] = d.Current.Index
					}
				}
				continue
			}
			if frame.ID != MsgSelectedAccountResp {
				continue
			}
			row, err := ParseSelectedAccountResponse(payload)
			if err != nil {
				t.Fatal(err)
			}
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			stream, _, sequence, start := admissionStreamForTest(t, row.Body)
			if run == "20260727-105633" && frame.Order == 1051 || run == "20260729-221514" && frame.Order == 1757 {
				globals, err := devilsLairGlobalDefinitions()
				if err != nil {
					t.Fatal(err)
				}
				seen := make(map[StorySensorKey]bool)
				var extra []StorySensorKey
				for _, record := range stream.Records {
					if _, ok := globals[record.Key]; ok {
						seen[record.Key] = true
					} else {
						extra = append(extra, record.Key)
					}
				}
				if len(seen) != len(globals) {
					t.Fatalf("first Lair primary omitted authored global dependencies: %d/%d", len(seen), len(globals))
				}
				t.Logf("LAIR FIRST GLOBALS run%s frame%d matched%d extra%+v", run, frame.Order, len(seen), extra)
			}

			for _, r := range stream.Records {
				k := r.Key
				wanted := residentAuditKey(k)
				if !wanted {
					continue
				}
				name := fmt.Sprintf("%d/%08x:%d:%d", connection, k.Key, k.Variant, k.Index)
				old, seen := prior[name]
				changed := !seen || r.Bits != old.record.Bits || !bytes.Equal(r.Data, old.record.Data)
				if !seen || changed || old.current != currents[connection] {
					state := any(nil)
					if k.Variant == 5 {
						state = sequenceAuthorityForAudit(t, r.initialSensorRecord)
					}
					if k.Variant == 17 {
						state, err = readActivityTimerRecord(r.initialSensorRecord)
						if err != nil {
							t.Fatal(err)
						}
					}
					text, _ := json.Marshal(state)
					t.Logf("RESIDENT run%s stream%d frame%d current%d key%08x:%d:%d first%v changed%v prior%d count%d start%v records%d tick%d bits%d state%s", run, connection, frame.Order, currents[connection], k.Key, k.Variant, k.Index, !seen, changed, old.frame, old.count, start, len(stream.Records), sequence, r.Bits, text)
				}
				prior[name] = observation{frame.Order, old.count + 1, currents[connection], r.initialSensorRecord}
			}
		}
		if err := scanner.Err(); err != nil {
			t.Fatal(err)
		}
		file.Close()
	}
}

func residentAuditKey(key StorySensorKey) bool {
	switch key.Key {
	case 0x51f665ba:
		return key.Variant == 33 && key.Index == 30
	case 0x6071a5f0:
		return key.Variant == 17 && key.Index == 17
	case 0xbdf3e29c:
		return key.Variant == 17 && (key.Index == 26 || key.Index == 30)
	case 0xfe8501fa:
		return key.Variant == 5 || key.Variant == 33
	case 0x4c63792c:
		return key.Variant == 33 && key.Index == 67
	case 0x726e51de:
		return key.Variant == 5 && key.Index == 19
	default:
		return false
	}
}
