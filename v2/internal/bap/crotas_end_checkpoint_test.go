package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func TestCrotasCheckpointUsesRaidRosterAndFreshAuthority(t *testing.T) {
	t.Parallel()
	definition, err := missionCheckpointDefinition("crotas-end", "abyss", "abyss")
	if err != nil {
		t.Fatal(err)
	}
	layout := definition.Admission
	if layout.Registry != 0x24c67333 || layout.FirstPlayer != 4 || layout.PlayerSlots != 16 {
		t.Fatalf("wrong authored raid admission: %+v", layout)
	}
	body, err := crotasEndCheckpointScene("abyss")
	if err != nil {
		t.Fatal(err)
	}
	body, err = definition.lifecycle(body, false)
	if err != nil {
		t.Fatal(err)
	}
	players, err := checkpointPlayerRecords(layout, 0x20000000abcdef01, missionStats{Kills: 17, Deaths: 2}, nil)
	if err != nil {
		t.Fatal(err)
	}
	body, err = checkpointAppendPlayers(layout, body, players)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	life, err := readActivityLifetimeRecord(records[StorySensorKey{0x24c67333, 16, 3}])
	if err != nil || life.PhaseIndex != 1 || life.MapBubble != 0 || life.Phase != ActivityLifetimeInitial {
		t.Fatalf("wrong reload destination: %+v %v", life, err)
	}
	for index := 4; index < 20; index++ {
		player, err := parsePlayerSensorRecord(records[StorySensorKey{0x24c67333, 12, index}])
		if err != nil || player.Authority == nil {
			t.Fatalf("missing player %d: %v", index, err)
		}
		want := uint64(0)
		if index == 4 {
			want = 0x20000000abcdef01
		}
		if player.Authority.CharacterKey != want {
			t.Fatalf("foreign character in slot %d", index)
		}
	}
	scene, err := destinationPackageScene("crotas-end", 0)
	if err != nil {
		t.Fatal(err)
	}
	if scene.Public == nil || *scene.Public {
		t.Fatal("checkpoint fixture is not a private scene")
	}
	// A raid primary hosts the private area's local residents as well as its
	// mission controllers. Missing even an inactive authored sensor leaves the
	// native manager's initialization barrier closed after scene rejoin.
	for _, def := range scene.Sensors {
		if !sensorResourceScopeAllows(def, SelectedAccountPrimaryStream) &&
			!sensorResourceScopeAllows(def, SelectedAccountCurrentWorldStream) {
			continue
		}
		key, err := def.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		if _, exists := records[key]; !exists {
			t.Errorf("missing authored private-area controller %s: %+v", def.Name, key)
		}
	}
	for key := range records {
		if key.Key == 0x4786c0e0 {
			t.Fatal("story common registry leaked into raid", key)
		}
	}
	// Activity globals remain registered across local scene changes. Reset must
	// include globals authored by the other raid slices, but not their locals.
	globals, err := loadStoryPrivateGlobals()
	if err != nil {
		t.Fatal(err)
	}
	for key := range globals["crotas-end"] {
		if _, exists := records[key]; !exists {
			t.Fatal("missing resident raid global", key)
		}
	}
}

func TestCrotasStatisticsStayInAdmittedWorld(t *testing.T) {
	t.Parallel()
	core := &selectedAccountCore{Catalog: "crotas-end", Role: SelectedAccountPrimaryStream,
		MissionAuthority: map[StorySensorKey]missionSensorState{}}
	definition, err := missionCheckpointDefinition("crotas-end", "abyss", "abyss")
	if err != nil {
		t.Fatal(err)
	}
	core.Admission = &definition.Admission
	core.Join.Identity.CharacterKey = 0x20000000abcdef01
	key := StorySensorKey{0x24c67333, 15, 0}
	world := uint64(73)
	core.MissionAuthority[key] = ActivityScoreboard{ClockReference: &ActivityClockReference{WorldID: &world, Ticks: 123}}
	s := &Session{selectedCore: core, outbound: make(chan outboundBatch, 1)}
	a := &activityInstance{kind: "crotas-end"}
	a.sockets[0] = s
	go func() {
		select {
		case batch := <-s.outbound:
			if batch.done != nil {
				batch.done <- nil
			}
		case <-t.Context().Done():
		}
	}()
	if err := a.projectMissionStatsState(t.Context(), missionStats{Kills: 9, Deaths: 1}); err != nil {
		t.Fatal(err)
	}
	board, ok := core.MissionAuthority[key].(ActivityScoreboard)
	if !ok || board.Players == nil || len(*board.Players) != 1 || (*board.Players)[0].CharacterKey == nil || *(*board.Players)[0].CharacterKey != core.Join.Identity.CharacterKey {
		t.Fatal("statistics lost the raid player binding")
	}
	if board.ClockReference == nil || board.ClockReference.Ticks != 123 || *board.ClockReference.WorldID != world {
		t.Fatal("statistics reset the retained world clock")
	}
	if _, exists := core.MissionAuthority[activityScoreboardKey]; exists {
		t.Fatal("statistics introduced a foreign story scoreboard")
	}
}

func TestCrotasWipePublicationBindsReservedWorldClock(t *testing.T) {
	t.Parallel()
	definition, err := missionCheckpointDefinition("crotas-end", "abyss", "abyss")
	if err != nil {
		t.Fatal(err)
	}
	state, err := checkpointCountdownState(1, definition.Countdown)
	if err != nil {
		t.Fatal(err)
	}
	record, err := state.record(true)
	if err != nil {
		t.Fatal(err)
	}
	stage := missionPublicationStage{commands: 1, records: []orderedInitialSensorRecord{{Key: definition.Wipe, initialSensorRecord: record}}, wipeTimer: &state}
	wire := towerBubbleState{sensorSequence: 300}
	row, _, changed, err := stage.responseWithWorldState(&wire, [8]byte{}, gameplayClockState{}, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	published, ok := changed[StorySensorKey{0x24c67333, 34, 1}].(HardWipeState)
	if !ok || published.Timer.SampleTick != int32(wire.sensorSequence)-1 || published.Timer.RemainingTicks != 40 {
		t.Fatalf("raid countdown lost reserved clock or duration: %+v", changed)
	}
	parsed, err := parseSensorInitializationRecords(row.Body)
	if err != nil || len(parsed.Records) != 1 || parsed.Records[0].Key != definition.Wipe {
		t.Fatalf("countdown addressed wrong controller: %+v %v", parsed, err)
	}
}

func TestCrotasSoloRecoveryRequiresAdmittedMembership(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		change func(*selectedAccountCore, *Session)
		want   bool
	}{
		{"solo_without_strike_search", func(*selectedAccountCore, *Session) {}, true},
		{"unknown_membership", func(c *selectedAccountCore, _ *Session) { c.Membership.Counters[0] = nil }, false},
		{"connected_peer", func(c *selectedAccountCore, _ *Session) { c.Membership.Counters[0] = resourcePointer(uint32(3)) }, false},
		{"pending_reservation", func(c *selectedAccountCore, _ *Session) { c.Membership.Counters[1] = resourcePointer(uint32(3)) }, false},
		{"foreign_identity", func(c *selectedAccountCore, _ *Session) { c.Join.Identity.CharacterKey++ }, false},
		{"reported_peer", func(_ *selectedAccountCore, s *Session) {
			members := new([20]bapwire.ParticipationMember)
			members[0].AccountKey = resourcePointer(uint64(41))
			members[1].AccountKey = resourcePointer(uint64(99))
			s.participationRoster.Members = members
		}, false},
		{"old_launch", func(_ *selectedAccountCore, s *Session) { s.activity = nil }, false},
		{"not_admitted", func(c *selectedAccountCore, _ *Session) { c.Published = false }, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := NewRegistry()
			server := &Server{Registry: r, RequireAuthentication: true}
			a := &activityInstance{kind: "crotas-end"}
			main := &Session{id: "main", role: "main", server: server, authenticatedAccountID: "owned", activity: a}
			r.register(main)
			join := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{AccountKey: 41, CharacterKey: 42, ConnectionIdentity: 43}}
			core := &selectedAccountCore{Catalog: "crotas-end", Role: SelectedAccountPrimaryStream, Join: join,
				Published: true, ClientSceneInitialized: true, Membership: initialSelectedAccountMembership(join)}
			s := &Session{id: "primary", role: "activity", server: server, authenticatedAccountID: "owned", activity: a, restorationSocket: 1, selectedCore: core}
			a.sockets[0] = s
			test.change(core, main)
			if got := a.checkpointSolo(s); got != test.want {
				t.Fatalf("solo=%v want %v", got, test.want)
			}
		})
	}
}

// Candidate T entered the Abyss through connection c22b3fee while the authored
// scene state is 53ff6ee4. A reset retains the admitted connection; the scene
// policy cannot substitute its state hash or require one particular entrance.
func TestCrotasCheckpointRetainsOwnedConnection(t *testing.T) {
	t.Parallel()
	definition, err := missionCheckpointDefinition("crotas-end", "abyss", "abyss")
	if err != nil {
		t.Fatal(err)
	}
	for _, hash := range []uint32{0xc22b3fee, 0x10203040} {
		ref := worldReference{bubbleReference: bubbleReference{Ordinal: 0, Index: 0, Hash: hash}}
		checkpoint, err := armSceneCheckpoint(definition.Scene, definition.RetryType, "abyss", 2, 0, ref, "owned-death")
		if err != nil {
			t.Fatal(err)
		}
		_, live := checkpointTestContext(t)
		live.SceneEpoch = 2
		live.Membership.Members[2].Index = 0
		plan, err := checkpoint.begin(live, func(string, byte) ([]byte, error) {
			body, err := crotasEndCheckpointScene("abyss")
			if err != nil {
				return nil, err
			}
			return definition.lifecycle(body, false)
		})
		if err != nil {
			t.Fatal(err)
		}
		if plan.Next.current != ref {
			t.Fatal("reset changed the admitted connection")
		}
		applyCheckpointPlan(&live, plan)
		changed := ref
		changed.Hash++
		next, err := plan.Next.advance(live, checkpointReport{Authority: &worldAuthority{Current: &changed}}, checkpointTestScene)
		if err == nil || len(next.Actions) != 0 {
			t.Fatal("reset accepted a changed connection")
		}
	}
	for _, ref := range []worldReference{
		{bubbleReference: bubbleReference{Ordinal: 16, Index: 16, Hash: 0xc22b3fee}},
		{bubbleReference: bubbleReference{Ordinal: 1, Index: 0, Hash: 0xc22b3fee}},
	} {
		if _, err := armSceneCheckpoint(definition.Scene, definition.RetryType, "abyss", 2, 0, ref, "owned-death"); err == nil {
			t.Fatal("raid checkpoint accepted a foreign scene", ref)
		}
	}
}

func TestCrotasBridgeCheckpointRestoresAuthoredScene(t *testing.T) {
	t.Parallel()
	definition, err := missionCheckpointDefinition("crotas-end", "bridge", "bridge")
	if err != nil {
		t.Fatal(err)
	}
	if definition.Scene.Index != 32 || definition.Scene.Registry != 0x94b164df {
		t.Fatalf("bridge retry selected a different native scene: %+v", definition.Scene)
	}
	body, err := crotasEndCheckpointScene("bridge")
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	life, err := readActivityLifetimeRecord(records[StorySensorKey{0x24c67333, 16, 3}])
	if err != nil || life.PhaseIndex != 2 || life.MapBubble != 4 || life.Phase != ActivityLifetimeInitial {
		t.Fatalf("bridge retry lost its phase or map: %+v %v", life, err)
	}
	scene, err := destinationPackageScene("crotas-end", 32)
	if err != nil {
		t.Fatal(err)
	}
	for _, sensor := range scene.Sensors {
		if !sensorResourceScopeAllows(sensor, SelectedAccountPrimaryStream) {
			continue
		}
		key, err := sensor.sensorKey()
		if err != nil {
			t.Fatal(err)
		}
		if checkpointReservedSensor(key, 0x24c67333) {
			continue
		}
		if _, present := records[key]; !present {
			t.Fatalf("bridge reload would wait forever on uninitialized sensor %v", key)
		}
	}
	if _, err := missionCheckpointDefinition("crotas-end", "bridge", "abyss"); err == nil {
		t.Fatal("mismatched phase admitted a bridge reset")
	}
}
