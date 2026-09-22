package bap

import (
	"context"
	"encoding/hex"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/wire"
)

func reversedDirectorSelection(activity DirectorSelection) []byte {
	w := wire.NewEncoder()
	w.Varint(2, uint64(activity.ActivityType))
	w.Varint(1, uint64(activity.ActivityHash))
	return w.BytesValue()
}

func TestDirectorSelectionDecodesIndependentWireOrder(t *testing.T) {
	// Original retail Lair selector, independent of the new serializer.
	raw, _ := hex.DecodeString("08d0e0f7df0f1087ba8ba80f")
	got, err := ParseDirectorSelection(raw)
	if err != nil || got != devilsLairActivity {
		t.Fatalf("selection=%+v err=%v", got, err)
	}
	for _, selection := range []DirectorSelection{devilsLairActivity, towerActivity, guardianActivity, warmindActivity, restorationActivity} {
		if !directorSelectionMatches(reversedDirectorSelection(selection), selection) {
			t.Fatalf("reordered activity %d rejected", selection.ActivityHash)
		}
	}
}

func TestDirectorSelectionRejectsAmbiguousOrIncompleteIdentity(t *testing.T) {
	valid := devilsLairActivity.Marshal()
	for _, raw := range [][]byte{
		nil, {8, 1}, {8, 1, 16, 0}, {8, 0x80},
		append(append([]byte{}, valid...), 8, 1),
		append(append([]byte{}, valid...), 24, 1),
		{10, 1, 1, 16, 2},
		{8, 0xff, 0xff, 0xff, 0xff, 0x1f, 16, 1},
	} {
		if _, err := ParseDirectorSelection(raw); err == nil {
			t.Fatalf("accepted %x", raw)
		}
	}
}

func TestDirectorStructuralSelectionRoutesAndMatches(t *testing.T) {
	registry := NewRegistry()
	session := &Session{role: "main", server: &Server{SharedTower: true, Registry: registry}}
	session.towerDirector(DirectorActivityRequest{Subtype: DirectorActivitySubtypeDirectorSelection, SelectionRaw: reversedDirectorSelection(towerActivity)})
	if !session.sharedTowerSelected {
		t.Fatal("reordered Tower selection missed routing")
	}
	now := time.Now()
	host := &Session{authenticatedAccountID: "host"}
	guest := &Session{authenticatedAccountID: "guest"}
	registry.matchmaker.enter(host, devilsLairActivity.Marshal(), now)
	registry.matchmaker.publish(host, make([]byte, 60), "host")
	registry.matchmaker.enter(guest, reversedDirectorSelection(devilsLairActivity), now)
	registry.matchmaker.publish(guest, make([]byte, 60), "guest")
	if _, name := registry.matchmaker.candidate(guest, now, true); name != "host" {
		t.Fatalf("reordered selection formed separate queue: %s", name)
	}
}

func TestDirectorRejectsMalformedSelectionBeforeChangingSession(t *testing.T) {
	registry := NewRegistry()
	session := &Session{role: "main", server: &Server{SharedTower: true, Registry: registry}, sharedTowerSelected: true}
	// Director field11 carries the selection; field2 is subtype4.
	w := wire.NewEncoder()
	w.Varint(1, 2)
	w.Varint(2, 4)
	w.Bytes(11, []byte{8, 1})
	err := session.handleDirector(context.Background(), Plaintext{Payload: w.BytesValue()})
	if err == nil {
		t.Fatal("malformed selection accepted")
	}
	if !session.sharedTowerSelected {
		t.Fatal("malformed selection changed session")
	}
}
