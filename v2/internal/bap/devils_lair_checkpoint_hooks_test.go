package bap

import (
	"testing"
	"time"
)

func TestDevilsCheckpointRequiresKnownIsolatedSolo(t *testing.T) {
	r := NewRegistry()
	server := &Server{Registry: r, RequireAuthentication: true}
	main := &Session{id: "main", role: "main", server: server, authenticatedAccountID: "owned"}
	r.register(main)
	a := &activityInstance{kind: "devils-lair"}
	primary := &Session{id: "primary", role: "activity", server: server, authenticatedAccountID: "owned", activity: a, restorationSocket: 1}
	a.sockets[0] = primary
	if a.devilsCheckpointSolo(primary) {
		t.Fatal("unknown matchmaking treated as solo")
	}
	r.matchmaker.enter(main, devilsLairSelection, time.Now())
	if !a.devilsCheckpointSolo(primary) {
		t.Fatal("known solo rejected")
	}
	peer := &Session{id: "peer", role: "main", server: server, authenticatedAccountID: "other"}
	r.matchmaker.enter(peer, devilsLairSelection, time.Now())
	if a.devilsCheckpointSolo(primary) {
		t.Fatal("second participant ignored")
	}
	r.matchmaker.remove(peer)
	for _, flag := range []*bool{&server.ExperimentalStrikePeers, &server.SharedTower, &primary.strikeGuest} {
		*flag = true
		if a.devilsCheckpointSolo(primary) {
			t.Fatal("shared mode admitted solo wipe")
		}
		*flag = false
	}
	a.strikeAdmission[1].reserved[1] = []byte{1}
	if a.devilsCheckpointSolo(primary) {
		t.Fatal("pending reservation ignored")
	}
	a.strikeAdmission[1].reserved[1] = nil
	primary.closed.Store(true)
	if a.devilsCheckpointSolo(primary) {
		t.Fatal("closed primary admitted")
	}
}
