package bap

import (
	"bufio"
	"bytes"
	"os"
	"testing"
)

func nativeInitialFrameForReplacement(t *testing.T, frame, size int) []byte {
	t.Helper()
	path, err := resolveRepoRelativePath("captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scan := bufio.NewScanner(file)
	scan.Buffer(make([]byte, 65536), 8*1024*1024)
	for scan.Scan() {
		row, err := parseFixtureFrame(scan.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if row.FrameOrder != frame || row.ID != int(MsgSelectedAccountResp) {
			continue
		}
		response, err := ParseSelectedAccountResponse(row.Payload)
		if err != nil {
			t.Fatal(err)
		}
		if response.RowKind == SASensorAuthUpdate && (size == 0 || len(response.Body) == size) {
			return response.Body
		}
	}
	t.Fatal("native initial frame missing", frame, scan.Err())
	return nil
}

func TestLocalSceneReplacementPreservesNativeOwnershipAndRecordOrder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		mission, state       string
		frame, count, locals int
		inline               bool
	}{
		{"restoration", "d3ee6535", 3640, 100, 33, true},
		{"warmind", "bec55037", 58400, 124, 53, false},
	} {
		t.Run(tc.mission, func(t *testing.T) {
			source := nativeInitialFrameForReplacement(t, tc.frame, 0)
			before, err := parseSensorInitializationRecords(source)
			if err != nil {
				t.Fatal(err)
			}
			if len(before.Records) != tc.count || (before.HeaderBits > 42) != tc.inline {
				t.Fatal("unexpected native framing", before.HeaderBits, len(before.Records))
			}
			if tc.inline {
				if _, err := readInitialSensorRecords(source); err == nil {
					t.Fatal("legacy ownership-free reader changed contract")
				}
			}
			scene, err := packageScene(tc.mission, tc.state)
			if err != nil {
				t.Fatal(err)
			}
			locals := map[StorySensorKey]SensorInitialDefinition{}
			for _, def := range scene.Sensors {
				if !def.Global {
					key, _ := def.sensorKey()
					locals[key] = def
				}
			}
			got, n, err := generateLocalSceneInitial(scene, source, nil)
			if err != nil || n != tc.locals {
				t.Fatal("generation", n, err)
			}
			after, err := parseSensorInitializationRecords(got)
			if err != nil {
				t.Fatal(err)
			}
			if after.HeaderBits != before.HeaderBits || len(after.Records) != len(before.Records) {
				t.Fatal("changed header or roster extent")
			}
			for bit := 0; bit < before.HeaderBits; bit++ {
				if readMSBUintBits(source, bit, 1) != readMSBUintBits(got, bit, 1) {
					t.Fatalf("header bit%d changed", bit)
				}
			}
			for i, prior := range before.Records {
				current := after.Records[i]
				if prior.Key != current.Key {
					t.Fatal("record order changed")
				}
				if def, local := locals[prior.Key]; local {
					data, bits, err := encodeSensorInitial(def, SensorInitialState{})
					if err != nil {
						t.Fatal(err)
					}
					if current.Bits != bits || !bytes.Equal(current.Data, data) {
						t.Fatal("local record not replaced", prior.Key)
					}
				} else if prior.Bits != current.Bits || !bytes.Equal(prior.Data, current.Data) {
					t.Fatal("nonlocal payload changed", prior.Key)
				}
			}
			again, _, err := generateLocalSceneInitial(scene, got, nil)
			if err != nil || !bytes.Equal(got, again) {
				t.Fatal("replacement not idempotent", err)
			}
		})
	}
}

func TestLocalSceneReplacementRejectsPartialPublicOwnership(t *testing.T) {
	t.Parallel()
	source := nativeInitialFrameForReplacement(t, 56603, 5179)
	scene, err := packageScene("warmind", "cdc222ab")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := generateLocalSceneInitial(scene, source, nil); err == nil {
		t.Fatal("partial public snapshot accepted")
	}
}

func initialRecordsTestBody(inline bool, records int, extent uint64) []byte {
	var w SchemaBitWriter
	w.WriteUint(3, 8)
	w.WriteBit(inline)
	if inline {
		for i := range 65 {
			w.WriteBit(i == 64)
		}
		w.WriteBit(true)
		w.WriteBit(true)
		w.WriteUint(0x80000005, 32)
		for i := range 65 {
			w.WriteBit(i == 64)
			if i == 64 {
				w.WriteUint(123, 64)
			}
			w.WriteBit(i == 64)
			if i == 64 {
				w.WriteUint(9, 16)
			}
			w.WriteBit(i == 64)
		}
	}
	w.WriteUint(1234, 32)
	w.WriteBit(true)
	for range records {
		w.WriteBit(true)
		w.WriteUint(1, 32)
		w.WriteUint(2, 7)
		w.WriteUint(32768, 16)
		w.WriteUint(extent, 32)
		w.WriteBit(true)
	}
	w.WriteBit(false)
	return w.Bytes()
}

func TestInitialRecordParserRejectsMalformedFraming(t *testing.T) {
	t.Parallel()
	valid := initialRecordsTestBody(true, 1, 1)
	parsed, err := parseSensorInitializationRecords(valid)
	if err != nil || len(parsed.Records) != 1 {
		t.Fatal(err)
	}
	// The optional ownership count is preserved, not used as an array length.
	same, err := replaceInitialSensorRecords(valid, parsed, nil)
	if err != nil || !bytes.Equal(valid, same) {
		t.Fatal("inline count/slots changed", err)
	}
	badPadding := append([]byte(nil), valid...)
	badPadding[len(badPadding)-1] |= 1
	malformed := [][]byte{nil, {0}, valid[:len(valid)-1], initialRecordsTestBody(false, 2, 1), initialRecordsTestBody(false, 1, 0), initialRecordsTestBody(false, 1, 0xffffffff), append(append([]byte(nil), valid...), 0), badPadding}
	for i, body := range malformed {
		if _, err := parseSensorInitializationRecords(body); err == nil {
			t.Fatalf("malformed case%d accepted", i)
		}
	}
	// Every byte truncation of the variable-length ownership header must fail.
	for n := 0; n < (parsed.HeaderBits+7)/8; n++ {
		if _, err := parseSensorInitializationRecords(valid[:n]); err == nil {
			t.Fatalf("header truncation%d accepted", n)
		}
	}
	key := parsed.Records[0].Key
	for _, replacements := range []map[StorySensorKey]initialSensorRecord{
		{{2, 1, 0}: {Data: []byte{0x80}, Bits: 1}},
		{key: {Data: []byte{0x80}, Bits: 0}},
		{key: {Data: []byte{0x80}, Bits: 9}},
	} {
		if _, err := replaceInitialSensorRecords(valid, parsed, replacements); err == nil {
			t.Fatal("invalid replacement accepted")
		}
	}
}
