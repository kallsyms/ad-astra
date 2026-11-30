package bap

import (
	"context"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// K solo admission, final ready and committed membership rows. No sensed data.
//
//go:embed testdata/devils_lair_k_membership.json
var devilsKMembership []byte

func checkpointKRows(t *testing.T) []SelectedAccountResponse {
	t.Helper()
	var fixture []struct {
		Frame   int
		BodyHex string `json:"body_hex"`
	}
	if err := json.Unmarshal(devilsKMembership, &fixture); err != nil {
		t.Fatal(err)
	}
	var rows []SelectedAccountResponse
	for _, f := range fixture {
		b, err := hex.DecodeString(f.BodyHex)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := decodeTowerMembership(b); !ok {
			t.Fatalf("invalid K frame%d", f.Frame)
		}
		rows = append(rows, SelectedAccountResponse{RowKind: SAReplicateMembership, Body: b})
	}
	return rows
}

func TestDevilsCheckpointKObservedAdmissionArms(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	g, err := game.OpenDefinition(ctx, "checkpoint-k", "owner", game.Definition{Activity: "devils-lair", Source: `(function(ctx){ctx.on("seed",function(){ctx.state.scene="refinery";ctx.state.sceneEpoch=1;ctx.state.phase="refinery_wave_1";ctx.state.interrupted=true;});})`}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = g.Dispatch(ctx, game.Event{ID: "seed", Type: "seed"}); err != nil {
		t.Fatal(err)
	}
	store, account, character := checkpointPlayerTestStore(t, ctx)
	a := &activityInstance{kind: "devils-lair", game: g, owner: account.ID + "/" + character.ID}
	s := &Session{server: &Server{Store: store}, activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 4)}
	a.sockets[0] = s
	characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
	s.selectedCoreOwned = true
	s.selectedCore = &selectedAccountCore{Catalog: "devils-lair", Role: SelectedAccountPrimaryStream, PlayerCharacterKey: characterKey, Published: true, Story: &storyMissionState{Kind: "devils-lair"}, MissionAuthority: map[StorySensorKey]missionSensorState{}, VisitedSensors: map[StorySensorKey]bool{}, VisitedScenes: map[int32]bool{}}
	b := s.restorationWire()
	for _, row := range checkpointKRows(t) {
		b.observe(row)
	}
	want := bubbleReference{Ordinal: 152, Index: 152, Hash: 0x3b7ef6f6, Kind: 0, Mode: 0}
	if b.current == nil || *b.current != want {
		t.Fatalf("K current=%+v want=%+v", b.current, want)
	}
	if len(b.members) != 40 {
		t.Fatalf("K member cache len=%d", len(b.members))
	}
	// Actual enabled K scene slot19; the fixture omits its unrelated scene payload.
	b.sensorOwners[19] = bubbleSensorOwner{enabled: true, owner: 1929507272563556352, generation: 1}
	b.sensorOwner = b.sensorOwners[19].owner // The isolated K replay omits C03.
	b.sensorSequence = 100
	go func() {
		for {
			select {
			case batch := <-s.outbound:
				if batch.done != nil {
					batch.done <- nil
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	var c checkpointSession
	a.mu.Lock()
	defer a.mu.Unlock()
	defer c.cancel()
	generate := func(string, byte) ([]byte, error) { return devilsRefineryCheckpointScene() }
	if err = c.arm(ctx, a, s, "combat/k/death/1", func() bool { return true }, generate); err != nil {
		t.Fatal(err)
	}
	if c.state.current.bubbleReference != want {
		t.Fatalf("adapter lost reference: %+v", c.state.current)
	}
	c.timer.Stop()
	c.timer = nil
	if err = c.beginNow(ctx, a, s); err != nil {
		t.Fatal(err)
	}
	if c.state.step != 1 {
		t.Fatalf("checkpoint step=%d", c.state.step)
	}

	c.cancel()
	b.current = nil
	b.sensorOwners[0] = b.sensorOwners[19]
	err = c.arm(ctx, a, s, "combat/k/death/2", func() bool { return true }, generate)
	if err == nil || !strings.Contains(err.Error(), "current world reference unavailable") {
		t.Fatalf("missing reference fell through enabled global slot0: %v", err)
	}
}

func TestDevilsCheckpointMembershipObservationStrictAndSparse(t *testing.T) {
	t.Parallel()
	rows := checkpointKRows(t)
	var b towerBubbleState
	for _, r := range rows {
		b.observe(r)
	}
	before := b
	// A later state-only response must retain the committed reference and members.
	state := int8(0)
	sparse := towerMembership{Revision: b.revision + 1, Groups: 1}
	sparse.Slots[0].Authority = &worldAuthority{WorldPresent: true, State: &state}
	b.observe(SelectedAccountResponse{RowKind: SAReplicateMembership, Body: sparse.marshal()})
	if !reflect.DeepEqual(b.current, before.current) || !reflect.DeepEqual(b.members, before.members) {
		t.Fatal("sparse authority discarded current/member cache")
	}
	for _, which := range []string{"truncated", "foreign-group", "multiple-groups"} {
		t.Run(which, func(t *testing.T) {
			m, _ := decodeTowerMembership(rows[1].Body)
			switch which {
			case "foreign-group":
				m.Slots[1] = m.Slots[0]
			case "multiple-groups":
				m.Groups = 2
			}
			body := m.marshal()
			if which == "truncated" {
				body = body[:len(body)-1]
			}
			prior := b
			b.observe(SelectedAccountResponse{RowKind: SAReplicateMembership, Body: body})
			if !reflect.DeepEqual(b, prior) {
				t.Fatal("unsupported membership changed solo cache")
			}
		})
	}
	// Other valid group contexts still advance the observed wire revision.
	m, _ := decodeTowerMembership(rows[1].Body)
	m.Groups = 2
	m.Revision = b.revision + 7
	before = b
	b.observe(SelectedAccountResponse{RowKind: SAReplicateMembership, Body: m.marshal()})
	if b.revision != m.Revision {
		t.Fatal("non-solo revision was not observed")
	}
	before.revision = m.Revision
	if !reflect.DeepEqual(b, before) {
		t.Fatal("non-solo row changed reference/member cache")
	}

}

func TestDevilsCheckpointContextDiagnostics(t *testing.T) {
	t.Parallel()
	_, err := armDevilsLairCheckpoint("refinery", 1, 0, worldReference{}, "owned-death")
	if err == nil {
		t.Fatal("zero reference admitted")
	}
	for _, s := range []string{`scene="refinery"`, "sceneEpoch=1", "sensorEpoch=0", "ordinal:0", "index:0", "hash:00000000"} {
		if !strings.Contains(err.Error(), s) {
			t.Fatalf("diagnostic missing %s: %v", s, err)
		}
	}
	if strings.Contains(err.Error(), "owned-death") {
		t.Fatal("diagnostic leaks event identity")
	}
}
