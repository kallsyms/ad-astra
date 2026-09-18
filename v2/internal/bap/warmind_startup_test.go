package bap

import (
	"encoding/binary"
	"testing"
)

func warmindStartupTestRequest(t *testing.T, base SelectedAccountRequest, d worldAuthority) SelectedAccountRequest {
	t.Helper()
	var w SchemaBitWriter
	w.WriteBit(true)
	writeWorldDelta(&w, d)
	payload := append(append([]byte(nil), base.Marshal()[:21]...), w.Bytes()...)
	binary.BigEndian.PutUint32(payload[13:17], uint32(len(w.Bytes())))
	req, err := ParseSelectedAccountRequest(payload)
	if err != nil {
		t.Fatal(err)
	}
	return req
}
func TestWarmindStartupHandoffPacketization(t *testing.T) {
	f := loadSelectedAccountBurstFixtureForTest(t, "warmind-handoff")
	req, err := ParseSelectedAccountRequest(f.CapturedRequestPayload)
	if err != nil {
		t.Fatal(err)
	}
	d, ok := decodeWorldAuthority(req.Marshal()[21:])
	if !ok {
		t.Fatal("native decode")
	}
	identity := worldAuthority{Identity: map[int]uint64{4: d.Identity[4]}}
	world := d
	world.Identity = nil
	splitWorld := warmindStartupTestRequest(t, req, world)
	splitIdentity := warmindStartupTestRequest(t, req, identity)
	if len(splitWorld.Body) != 121 || len(splitIdentity.Body) != 10 {
		t.Fatal("live packet shapes differ")
	}
	for _, order := range [][]SelectedAccountRequest{{req}, {splitWorld, splitIdentity}, {splitIdentity, splitWorld}} {
		s := &Session{restorationSocket: 1, restorationSent: map[string]bool{"restoration-authority-5": true}}
		for i, r := range order {
			if got := s.warmindStartupHandoffRequest(r); got != (i == len(order)-1) {
				t.Fatalf("packet%d/%d ready%v", i, len(order), got)
			}
		}
		s.restorationSent["restoration-handoff"] = true
		if s.warmindStartupHandoffRequest(req) {
			t.Fatal("repeated committed handoff")
		}
	}
	for _, bad := range []string{"wrong-world", "wrong-owner", "not-admitted", "secondary", "truncated"} {
		t.Run(bad, func(t *testing.T) {
			s := &Session{restorationSocket: 1, restorationSent: map[string]bool{"restoration-authority-5": true}}
			changed := d
			current := *d.Current
			changed.Current = &current
			changed.Identity = map[int]uint64{4: d.Identity[4]}
			switch bad {
			case "wrong-world":
				current.Hash++
			case "wrong-owner":
				changed.Identity[4]++
			case "not-admitted":
				s.restorationSent = nil
			case "secondary":
				s.restorationSocket = 2
			}
			r := warmindStartupTestRequest(t, req, changed)
			if bad == "truncated" {
				r.Body = r.Body[:len(r.Body)-1]
			}
			if s.warmindStartupHandoffRequest(r) {
				t.Fatal("invalid commit accepted")
			}
		})
	}
}
func TestWarmindAdmissionPeerWithCoalescedIdentity(t *testing.T) {
	f := loadSelectedAccountBurstFixtureForTest(t, "warmind-secondary-admission-peer")
	req, _ := ParseSelectedAccountRequest(f.CapturedRequestPayload)
	d, ok := decodeWorldAuthority(req.Marshal()[21:])
	if !ok {
		t.Fatal("native decode")
	}
	d.Identity = map[int]uint64{0: 3, 2: 100, 3: 200, 5: 0, 6: 0x80000001, 7: 0x80000001}
	d.IdentityArrays = map[int][]byte{1: make([]byte, 128), 8: make([]byte, 8)}
	flags := byte(4)
	state := int8(1)
	d.Flags = &flags
	d.State = &state
	expanded := warmindStartupTestRequest(t, req, d)
	if len(expanded.Body) <= len(req.Body) {
		t.Fatal("identity did not expand request")
	}
	if !storyAdmissionPeerRequest("warmind-secondary-admission-peer", expanded) {
		t.Fatal("coalesced identity rejected")
	}
	d.Requested.Hash++
	if storyAdmissionPeerRequest("warmind-secondary-admission-peer", warmindStartupTestRequest(t, req, d)) {
		t.Fatal("unrelated world accepted")
	}
	if storyAdmissionPeerRequest("restoration-handoff", expanded) {
		t.Fatal("unrelated phase accepted")
	}
}
