package bap

import (
	"encoding/binary"
	"testing"
)

func TestMothyardsHostFixtures(t *testing.T) {
	for name, count := range map[string]int{
		"mothyards-primary-peer": 3, "mothyards-primary-ready": 4, "mothyards-primary-member": 2,
		"mothyards-secondary-peer": 3, "mothyards-secondary-ready": 3, "mothyards-secondary-member": 3,
		"mothyards-host-setup": 4, "mothyards-host-state": 4, "mothyards-host-authorize": 3,
		"mothyards-host-member-3": 3, "mothyards-host-member-4": 1,
	} {
		f := loadSelectedAccountBurstFixtureForTest(t, name)
		if len(f.Responses) != count {
			t.Fatalf("%s responses = %d, want %d", name, len(f.Responses), count)
		}
	}
}

func TestMothyardsSecondaryWaitsForPeerAndLiveAcknowledgement(t *testing.T) {
	p := loadSelectedAccountBurstFixtureForTest(t, "mothyards-primary-peer")
	peer, _ := ParseSelectedAccountRequest(p.CapturedRequestPayload)
	a := loadSelectedAccountBurstFixtureForTest(t, "mothyards-secondary-peer")
	payload := append([]byte(nil), a.CapturedRequestPayload...)
	binary.BigEndian.PutUint32(payload[21:], 99)
	ack, _ := ParseSelectedAccountRequest(payload)
	for _, order := range [][2]SelectedAccountRequest{{peer, ack}, {ack, peer}} {
		s := &Session{restorationSocket: 2, restorationSent: map[string]bool{"mothyards-secondary-prepare": true}, mothyardsRevisions: map[uint32]uint32{9: 99}}
		if name := s.mothyardsContinuation(order[0], 1); name != "" {
			t.Fatalf("sent peer state before both reports: %s", name)
		}
		if name := s.mothyardsContinuation(order[1], 1); name != "mothyards-secondary-peer" {
			t.Fatalf("missing peer state: %s", name)
		}
		s.restorationSent["mothyards-secondary-peer"] = true
		if name := s.mothyardsContinuation(ack, 2); name != "" {
			t.Fatalf("duplicate acknowledgement repeated peer state: %s", name)
		}
	}
}

func TestMothyardsHostAdmissionIsScopedToPreparedLaunch(t *testing.T) {
	r := NewRegistry()
	server := &Server{Registry: r}
	a := &activityInstance{}
	main := &Session{id: "main", role: "main", activity: a, server: server}
	r.register(main)
	primary := &Session{restorationSent: make(map[string]bool)}
	a.sockets[0], a.sockets[1] = primary, &Session{}
	host := &Session{role: "activity", server: server}
	if _, _, err := host.attachStoryInstance(); err == nil {
		t.Fatal("unprepared third socket admitted")
	}
	primary.restorationSent["mothyards-primary-prepare"] = true
	primary.mothyardsRequested = true
	if err := host.bindRestorationProfile(); err != nil {
		t.Fatal(err)
	}
	if host.restorationSocket != 3 || host.serviceSelectLocator() != "ad-astra@"+host.id+"@tiger.service" || host.missionInstance() != a {
		t.Fatal("host was not attached to the prepared launch")
	}
	extra := &Session{role: "activity", server: server}
	if _, _, err := extra.attachStoryInstance(); err == nil {
		t.Fatal("unscoped fourth socket admitted")
	}
}
