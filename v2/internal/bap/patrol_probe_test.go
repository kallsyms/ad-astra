package bap

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPatrolBootstrapChoiceChangesOnlyCapturedField(t *testing.T) {
	// September 11 Patrol, connection 2/frame 4685, common 16/index 3.
	body, _ := hex.DecodeString("000000000068f0d81c046000c00000557117fffffff811c9dc57fffffff020002155000811c9dc5000000003fffffffc08e4ee2807fff811c9dc50")
	fields, err := patrolChoiceProbeFields(body)
	field := fields[[2]uint64{0x4786c0e0, 32771}]
	start, value := field.start, field.value
	if err != nil || value != 0x80008554 {
		t.Fatalf("capture field: %x %v", value, err)
	}
	p := patrolSensorProbe{ID: "choice", Role: 1, Bubble: 48, Phase: "bootstrap-choice", BodyHex: hex.EncodeToString(body)}
	data, _ := json.Marshal(p)
	path := filepath.Join(t.TempDir(), "probe.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	s := &Session{server: &Server{PatrolSensorProbeFile: path}, restorationSocket: 1}
	base := append([]byte(nil), body...)
	writeMSBUintBits(base, start+112, 32, 0x8000d54a)
	before := append([]byte(nil), base...)
	got, err := s.patrolBootstrapChoiceProbe(base)
	if err != nil || !bytes.Equal(got, body) || !bytes.Equal(base, before) {
		t.Fatalf("changed other fields/source: %v", err)
	}
	s.restorationSocket = 3
	got, err = s.patrolBootstrapChoiceProbe(base)
	if err != nil || !bytes.Equal(got, base) {
		t.Fatal("changed another role")
	}
	for _, invalid := range [][]byte{body[:len(body)-1], {0}} {
		if _, err := patrolChoiceProbeFields(invalid); err == nil {
			t.Fatal("accepted truncated choice")
		}
	}
}

func TestPatrolSceneProbeMergePreservesRecords(t *testing.T) {
	var primary []byte
	var err error
	pf := loadSelectedAccountBurstFixtureForTest(t, "mothyards-primary-scene")
	for _, r := range pf.Responses {
		if r.RowKind == SASensorAuthUpdate && len(r.Body) > 1000 {
			primary, _, err = filterSensorRecordKeys(r.Body, map[uint32]bool{0x4786c0e0: true})
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	f := loadSelectedAccountBurstFixtureForTest(t, "mothyards-host-scene")
	var extra []byte
	for _, r := range f.Responses {
		if r.RowKind == SASensorAuthUpdate && len(r.Body) > 1000 {
			extra = r.Body
		}
	}
	merged, err := appendPatrolProbeRecords(primary, extra)
	if err != nil {
		t.Fatal(err)
	}
	got, count, err := filterSensorRecordKeys(merged, map[uint32]bool{0x4786c0e0: true})
	if err != nil || count != 21 || !bytes.Equal(got, primary) {
		t.Fatalf("common records changed: count=%d err=%v", count, err)
	}
	if _, err := appendPatrolProbeRecords(primary, primary); err == nil {
		t.Fatal("accepted overlapping player records")
	}
}

func TestPatrolSensorProbeValidation(t *testing.T) {
	f := loadSelectedAccountBurstFixtureForTest(t, "mothyards-host-scene")
	var body []byte
	for _, r := range f.Responses {
		if r.RowKind == SASensorAuthUpdate && len(r.Body) > 1000 {
			body = r.Body
			break
		}
	}
	p := patrolSensorProbe{ID: "test", Role: 3, Bubble: 48, BodyHex: hex.EncodeToString(body)}
	b, _ := json.Marshal(p)
	if _, _, err := decodePatrolSensorProbe(b); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*patrolSensorProbe){func(p *patrolSensorProbe) { p.Role = 4 }, func(p *patrolSensorProbe) { p.Bubble = 56 }, func(p *patrolSensorProbe) { p.ID = "" }, func(p *patrolSensorProbe) { p.BodyHex = "00" }, func(p *patrolSensorProbe) { p.BodyHex = p.BodyHex[:len(p.BodyHex)-2] }} {
		q := p
		mutate(&q)
		b, _ := json.Marshal(q)
		if _, _, err := decodePatrolSensorProbe(b); err == nil {
			t.Fatal("accepted invalid probe")
		}
	}
}

func TestPatrolBootstrapThreeCapturedChoices(t *testing.T) {
	data, err := os.ReadFile("../../../captures/ps3/analysis/20260911-spinmetal/bootstrap-choice-records.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		BodyHex string `json:"body_hex"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	body, err := hex.DecodeString(fixture.BodyHex)
	if err != nil {
		t.Fatal(err)
	}
	fields, err := patrolChoiceProbeFields(body)
	if err != nil || len(fields) != 3 {
		t.Fatalf("three captured fields: %v %v", fields, err)
	}
	want := map[[2]uint64]uint64{{0x0ec11855, 32948}: 14236, {0x0ec11855, 32950}: 3089, {0x4786c0e0, 32771}: 34132}
	base := append([]byte(nil), body...)
	for id, value := range want {
		field := fields[id]
		if field.value != value+0x80000000 {
			t.Fatalf("wrong field %x: %x", id, field.value)
		}
		writeMSBUintBits(base, field.start+112, 32, 0x80001234)
	}
	path := filepath.Join(t.TempDir(), "probe.json")
	request, _ := json.Marshal(patrolSensorProbe{ID: "three", Role: 1, Bubble: 48, Phase: "bootstrap-choice", BodyHex: fixture.BodyHex})
	if err := os.WriteFile(path, request, 0600); err != nil {
		t.Fatal(err)
	}
	s := &Session{server: &Server{PatrolSensorProbeFile: path}, restorationSocket: 1}
	got, err := s.patrolBootstrapChoiceProbe(base)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("three-field projection: %v", err)
	}
	// A structurally valid record from a different resource is out of scope.
	bad := append([]byte(nil), body...)
	writeMSBUintBits(bad, 43, 32, 0x12345678)
	if _, err := patrolChoiceProbeFields(bad); err == nil {
		t.Fatal("accepted unknown choice resource")
	}
}
