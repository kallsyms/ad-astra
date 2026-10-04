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
	if !a.devilsCheckpointSolo(primary) {
		t.Fatal("unrelated solo search blocked checkpoint")
	}
	r.matchmaker.remove(peer)
	server.SharedTower = true
	if !a.devilsCheckpointSolo(primary) {
		t.Fatal("Tower matchmaking configuration disabled an admitted solo strike checkpoint")
	}
	// Guard the actual participant boundary independently of current solo-only
	// matchmaking policy, so future shared strike admission cannot enable it.
	r.matchmaker.mu.Lock()
	group, _ := r.matchmaker.findLocked(main)
	group.members = append(group.members, &strikeSearch{session: peer, account: "other"})
	r.matchmaker.mu.Unlock()
	if a.devilsCheckpointSolo(primary) {
		t.Fatal("multiple strike participants admitted to solo checkpoint reset")
	}
	r.matchmaker.remove(peer)
	primary.closed.Store(true)
	if a.devilsCheckpointSolo(primary) {
		t.Fatal("closed primary admitted")
	}
}
