package bap

import (
	"testing"
	"testing/synctest"
)

// Undying's seamless lower-to-upper crossing loads global respawn timers only
// in the destination. Earlier publication is not proof that they existed.
func TestSeamlessCurrentInitializesLateLoadedGlobals(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var emitted []SelectedAccountResponse
		token := [8]byte{7: 9}
		join := SelectedAccountJoin{ServiceToken: 9, Identity: SelectedAccountJoinIdentity{AccountKey: 11, CharacterKey: 42, ConnectionIdentity: 33}}
		selection := installedStrikeActivities[303].Selection
		s, req, ctx := startupSessionWithJoin(t, selection, token, join, func(batch outboundBatch) { emitted = append(emitted, feedbackBatchRows(t, batch)...) })
		defer s.retireSelectedAccountCore()
		core := s.selectedCore
		current := phaseSceneReferenceForTest(t, core.Catalog, 104)
		s.towerBubble.current = &current
		core.ClientSceneInitialized = true
		core.VisitedScenes[104] = true
		core.PhaseScenes.observeCurrent(current)
		core.PhaseScenes.published = core.PhaseScenes.occurrence
		if _, err := core.buildDestinationSensorSnapshot(104, true, true); err != nil {
			t.Fatal(err)
		}
		timer := StorySensorKey{0x66dc83e1, 17, 106}
		if !core.VisitedSensors[timer] {
			t.Fatal("fixture did not preload the later global timer")
		}
		var body SchemaBitWriter
		body.WriteBit(true)
		writeWorldDelta(&body, worldAuthority{Current: &worldReference{bubbleReference: phaseSceneReferenceForTest(t, core.Catalog, 200)}})
		request := NewSelectedAccountRequest(req.ServiceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
		if _, err := s.handleSelectedAccountCore(ctx, request); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		found := false
		for _, row := range emitted {
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			records, err := parseSensorInitializationRecords(row.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range records.Records {
				if record.Key == timer {
					found = true
					if !newBubbleReader(record.Data).bit() {
						t.Fatal("new Current left a late-loaded global timer uninitialized")
					}
				}
			}
		}
		if !found {
			t.Fatal("destination snapshot omitted its global timer")
		}
		emitted = nil
		if _, err := s.handleSelectedAccountCore(ctx, request); err != nil {
			t.Fatal(err)
		}
		if err := s.flushSelectedAccountPublication(ctx, core); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		for _, row := range emitted {
			if row.RowKind != SASensorAuthUpdate {
				continue
			}
			records, err := parseSensorInitializationRecords(row.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, record := range records.Records {
				if record.Key == timer && newBubbleReader(record.Data).bit() {
					t.Fatal("duplicate Current restarted the initialized timer")
				}
			}
		}
	})
}
