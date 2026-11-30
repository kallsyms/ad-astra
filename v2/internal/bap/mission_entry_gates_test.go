package bap

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

// C15 must publish the local scenario placements which produce actual route
// incidents. A registry shared with global objectives does not make them global.
func TestMissionEntryPublishesAndRetainsTriggerGates(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, kind string
		selection  DirectorSelection
		index      int32
		keys       []StorySensorKey
	}{
		{"refinery", "devils-lair", devilsLairActivity, 152, []StorySensorKey{{0x3c3ec728, 29, 42}, {0x3c3ec728, 29, 43}, {0x3c3ec728, 29, 44}, {0x3c3ec728, 29, 45}, {0x3c3ec728, 29, 46}, {0x3c3ec728, 29, 47}}},
		{"rocketyard", "devils-lair", devilsLairActivity, 160, []StorySensorKey{{0x3c3ec728, 29, 40}, {0x3c3ec728, 29, 41}}},
		{"blast", "devils-lair", devilsLairActivity, 16, []StorySensorKey{{0x3c3ec728, 29, 48}}},
		{"shore", "warmind", warmindActivity, 88, []StorySensorKey{{0x79d97fdd, 29, 20}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				main := newPeerPublicationSession(t, NewRegistry(), nil, test.name)
				_, _ = main.resourceActivity.selectActivity(test.selection)
				a := &activityInstance{kind: test.kind, id: test.name}
				main.activity = a
				s, join := admitGeneratedMissionForTest(t, main, "primary", test.selection)
				if err := s.attachGeneratedMission(a.kind); err != nil {
					t.Fatal(err)
				}
				s.conn = &storyPartialWriteConn{}
				s.cryptoReady, s.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
				initial, err := s.publishSelectedAccountCore(join)
				if err != nil {
					t.Fatal(err)
				}
				if err := s.writeMessages(selectedAccountResponseBatch(initial)); err != nil {
					t.Fatal(err)
				}
				s.outbound = make(chan outboundBatch, 8)
				core := s.selectedCore
				defer func() { s.mu.Lock(); core.Publication.stopScheduling(); s.mu.Unlock() }()
				current := func(ref bubbleReference) SelectedAccountRequest {
					var body SchemaBitWriter
					body.WriteBit(true)
					writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: ref}})
					return NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
				}
				entry := current(phaseSceneReferenceForTest(t, core.Catalog, test.index))
				wanted := make(map[StorySensorKey]TriggerInitialState)
				for _, key := range test.keys {
					wanted[key] = TriggerInitialState{Enabled: true}
				}
				assertMissionTriggerGates(t, drivePhaseSceneInput(t, ctx, s, entry), wanted)
				// Ordinary owned command state supersedes the first-entry policy.
				for key := range wanted {
					if _, _, err := core.applyMissionSensorCommand(key, TriggerInitialState{Enabled: false, ActivationTick: 901}, false, core.MissionClock); err != nil {
						t.Fatal(err)
					}
					wanted[key] = TriggerInitialState{Enabled: false, ActivationTick: 901}
				}
				refresh, err := s.destinationCoreSensorSnapshot(join)
				if err != nil {
					t.Fatal(err)
				}
				assertMissionTriggerGates(t, refresh, wanted)
				drivePhaseSceneInput(t, ctx, s, current(bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}))
				assertMissionTriggerGates(t, drivePhaseSceneInput(t, ctx, s, entry), wanted)
			})
		})
	}
}

func assertMissionTriggerGates(t *testing.T, rows []SelectedAccountResponse, wanted map[StorySensorKey]TriggerInitialState) {
	t.Helper()
	found := make(map[StorySensorKey]bool)
	for _, row := range rows {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		stream, _, _, _ := admissionStreamForTest(t, row.Body)
		for _, record := range stream.Records {
			expected, required := wanted[record.Key]
			if !required {
				continue
			}
			r := newBubbleReader(record.Data)
			r.bit()
			if !r.bit() {
				t.Fatal("required trigger has no enabled authority", record.Key)
			}
			actual := r.bit()
			tick := int32(uint32(r.u(32)) ^ 0x80000000)
			if r.err != nil || r.Position != record.Bits || actual != expected.Enabled || (!expected.Enabled && tick != expected.ActivationTick) {
				t.Fatal("incorrect trigger authority", record.Key, actual, tick, expected, r.err)
			}
			found[record.Key] = true
		}
	}
	if len(found) != len(wanted) {
		t.Fatal("scene omitted required trigger gates", found, wanted)
	}
}
