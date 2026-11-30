package bap

import "testing"

func TestPublicMonitorObservationSurvivesReplacement(t *testing.T) {
	t.Parallel()
	for _, observeBeforeCreation := range []bool{false, true} {
		t.Run(map[bool]string{false: "after-initialization", true: "before-initialization"}[observeBeforeCreation], func(t *testing.T) {
			main, session := admittedPublicWorldForTest(t, venusIshtarActivity)
			core := session.selectedCore
			const index = int32(224)
			key := StorySensorKey{0x726e51de, 28, 53}
			// A current, independently owned command must survive both fresh
			// sensed initialization and replacement manager construction.
			active := PlayerMonitorState{Filter: SensorReference{0x726e51de, 33, 7}, Unknown08: 1}
			core.MissionAuthority = map[StorySensorKey]missionSensorState{key: active}
			bind := func(s *Session) {
				s.selectedCore.Published = true
				s.selectedCore.Membership.Slots[0].Authority.Current = &worldReference{bubbleReference: bubbleReference{Index: index}}
				if err := s.claimPublicScene(s.selectedCore, index); err != nil {
					t.Fatal(err)
				}
			}
			bind(session)
			snapshotHasSense := func(c *selectedAccountCore) bool {
				body, err := c.buildDestinationSensorSnapshot(index, true, true)
				if err != nil {
					t.Fatal(err)
				}
				records, err := readInitialSensorRecords(body)
				if err != nil {
					t.Fatal(err)
				}
				if c.MissionAuthority[key] != active {
					t.Fatal("fresh monitor policy replaced active authority")
				}
				r := newBubbleReader(records[key].Data)
				reset, present := r.bit(), r.bit()
				if !reset || !present {
					t.Fatal("manager initialization omitted authority reset/state")
				}
				ref, value := readSensorReference(r), int32(uint32(r.u(32))^0x80000000)
				if r.err != nil || ref != active.Filter || value != active.Unknown08 {
					t.Fatal("published monitor lost active authority")
				}
				return r.bit()
			}
			if !observeBeforeCreation && !snapshotHasSense(core) {
				t.Fatal("fresh world omitted initial sensed buffer")
			}
			var w SchemaBitWriter
			w.WriteUint(0, 10)
			w.WriteBit(true)
			w.WriteUint(uint64(key.Key), 32)
			w.WriteUint(29, 7)
			w.WriteUint(uint64(key.Index+32768), 16)
			w.WriteBit(true)
			w.WriteBit(true)
			w.WriteBit(true)
			w.WriteUint(0x80000001, 32)
			w.WriteUint(0x80000000, 32)
			w.WriteUint(6, 32)
			w.WriteBit(false)
			request := NewSelectedAccountRequest(session.currentServiceToken(), SAKind06, w.Bytes(), 0)
			if _, err := session.destinationCoreSensorFeedback(request); err != nil {
				t.Fatal(err)
			}
			if core.Senses[key].Sequence != 6 || snapshotHasSense(core) {
				t.Fatal("new manager reset a live sensed buffer")
			}
			session.closed.Store(true)
			replacement, _ := admitGeneratedMissionForTest(t, main, "monitor-replacement", venusIshtarActivity)
			bind(replacement)
			if len(replacement.selectedCore.Senses) != 0 || replacement.selectedCore.PublicWorld != core.PublicWorld {
				t.Fatal("replacement did not exercise a fresh core in the retained world")
			}
			if snapshotHasSense(replacement.selectedCore) {
				t.Fatal("replacement recreated a fresh sensed buffer in the live world")
			}
		})
	}
}

// Freshness is scene-owned only because the two current ambient catalogs
// declare each monitor in exactly one local slice. A shared/global monitor
// requires a different lifetime binding, not another freshly zeroed buffer.
func TestPublicMonitorSceneLifetimeScope(t *testing.T) {
	t.Parallel()
	catalogs, err := loadPackageScenes()
	if err != nil {
		t.Fatal(err)
	}
	for _, catalog := range []string{"patrol_world", "venus_world"} {
		seen := map[StorySensorKey]bool{}
		for _, scene := range catalogs[catalog] {
			for _, definition := range scene.Sensors {
				if definition.Variant != 28 || !sensorResourceScopeAllows(definition, SelectedAccountCurrentWorldStream) {
					continue
				}
				key, err := definition.sensorKey()
				if err != nil || definition.Global || seen[key] {
					t.Fatalf("%s monitor requires shared lifetime: %v %v", catalog, key, err)
				}
				seen[key] = true
			}
		}
		if len(seen) == 0 {
			t.Fatalf("missing %s monitor catalog", catalog)
		}
	}
}
