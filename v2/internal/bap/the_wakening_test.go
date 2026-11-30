package bap

import (
	"bytes"
	"context"

	"encoding/binary"
	"encoding/hex"

	"errors"
	"fmt"
	"io"

	"reflect"

	"testing"
	"time"
)

type wakeningSourceFixture struct {
	InitialSpawn struct {
		Current   int
		MapBubble int `json:"map_bubble"`
		Row       struct {
			NameHash string `json:"name_hash"`
		}
		RawSpawnRow struct{ Hex string } `json:"raw_spawn_row"`
	} `json:"initial_spawn"`
	Source []struct {
		Tag, SHA256 string
		Size        int
		RawHex      string `json:"raw_hex"`
	}
	RuntimeContent []struct{ Path, SHA256 string } `json:"runtime_content"`
	FixedActors    []struct {
		Config, Member string
		Index, Root    int
		ParentKey      string `json:"parent_key"`
		ParentIndex    int    `json:"parent_index"`
		IdentityWords  []struct {
			Tag, Expected string
			Offset        int
		} `json:"identity_words"`
	} `json:"fixed_actors"`
	Squads []struct {
		Name, Registry, Definition string
		Members                    []struct {
			Offset    int
			NameHash  string `json:"name_hash"`
			Templates [3][]struct {
				Offset int
				Tag    string
			} `json:"templates"`
		}
	}
	AIPolicies []struct {
		Tag      string
		Policies []struct{ Row, Offset, Selector int }
	} `json:"ai_policies"`
}

func (f wakeningSourceFixture) word(t *testing.T, tag string, offset int) uint32 {
	t.Helper()
	for _, source := range f.Source {
		if source.Tag != tag {
			continue
		}
		blob, err := hex.DecodeString(source.RawHex)
		if err != nil || len(blob) != source.Size || offset < 0 || offset+4 > len(blob) {
			t.Fatal("invalid retained source extent", tag, offset)
		}

		return binary.BigEndian.Uint32(blob[offset : offset+4])
	}
	t.Fatal("missing source", tag)
	return 0
}

func TestWakeningAllColdConstructorsAndPhaseScopedApproaches(t *testing.T) {
	t.Parallel()
	for _, mapBubble := range []int32{1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} {
		t.Run(fmt.Sprint(mapBubble*8), func(t *testing.T) {
			d := theWakeningDefinition()
			scene, err := destinationPackageScene(d.Catalog, mapBubble*8)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: d.Catalog, Selection: theWakeningSelection, Definition: d.Global, Role: SelectedAccountPrimaryStream}
			if err := d.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}
			before := make(map[StorySensorKey]missionSensorState)
			lifetimeFound := false
			for key, state := range core.MissionAuthority {
				before[key] = state
				if lifetime, ok := state.(ActivityLifetimeState); ok {
					lifetimeFound = true
					wire, err := lifetime.record(true)
					if err != nil {
						t.Fatal(err)
					}
					decoded, err := readActivityLifetimeRecord(wire)
					if err != nil || decoded.Phase != ActivityLifetimeInitial || decoded.MapBubble != mapBubble {
						t.Fatalf("cold lifetime must name its declared map %d: %+v, %v", mapBubble, decoded, err)
					}
				}
				if actor, ok := state.(ActorSensorState); ok && actor.Enabled {
					t.Fatal("cold actor", key)
				}
				if trigger, ok := state.(TriggerInitialState); ok && trigger.Enabled {
					t.Fatal("premature future approach", key)
				}
				if squad, ok := state.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
					for _, n := range *squad.DesiredMemberCounts {
						if n != 0 {
							t.Fatal("cold population", key)
						}
					}
				}
			}
			if !lifetimeFound {
				t.Fatal("cold constructor omitted the declared lifetime")
			}
			if err := d.Adapter.InitializeScene(core, scene); err != nil || !reflect.DeepEqual(before, core.MissionAuthority) {
				t.Fatal("cold constructor idempotence", err)
			}
			if mapBubble != 10 {
				return
			}
			for stage, active := range map[string]string{"twist": "cave_approach", "cave": "hall_approach", "hall": "deck_approach", "ogre": "", "wakers": "", "soul": "", "finished": ""} {
				commands, err := theWakeningPopulation(stage, nil)
				if err != nil {
					t.Fatal(err)
				}
				missionPolicyRecords(t, core, commands)
				for _, approach := range theWakeningApproaches {
					sensor, err := scene.sensorNamed(fmt.Sprintf("%08x", wakeningSelection), approach.Name, 29)
					if err != nil {
						t.Fatal(err)
					}
					if core.MissionAuthority[StorySensorKey{wakeningSelection, 29, sensor.Index}].(TriggerInitialState).Enabled != (approach.ID == active) {
						t.Fatal("wrong phase arm", stage, approach.ID)
					}
				}
				for _, command := range commands {
					if command.PlayerTokens != nil && len(*command.PlayerTokens) != 0 {
						t.Fatal("invented Square token")
					}
				}
			}
		})
	}
}

func TestWakeningGateServingWholeWriteRetryAndChannelMerge(t *testing.T) {
	t.Parallel()
	for _, mapBubble := range []int32{3, 11} {
		t.Run(fmt.Sprint(mapBubble), func(t *testing.T) {
			definition := theWakeningDefinition()
			scene, err := destinationPackageScene(definition.Catalog, mapBubble*8)
			if err != nil {
				t.Fatal(err)
			}
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: theWakeningSelection, Definition: definition.Global, Role: SelectedAccountPrimaryStream}
			if err := definition.Adapter.InitializeScene(core, scene); err != nil {
				t.Fatal(err)
			}

			activity := &activityInstance{kind: definition.Kind}
			connection := &storyPartialWriteConn{}
			session := &Session{selectedCore: core, selectedCoreOwned: true, activity: activity,
				restorationSocket: 1, outbound: make(chan outboundBatch, 1), conn: connection,
				cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
			activity.sockets[0] = session
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			project := func(key StorySensorKey, command storySensorCommand, step int) {
				t.Helper()
				before := core.MissionAuthority[key]
				id := fmt.Sprintf("gate-%s-%d", command.Name, step)
				done := make(chan error, 1)
				connection.fail = true
				go func() {
					done <- activity.projectStoryCommands(ctx, id, []storySensorCommand{command})
				}()
				failed := nextStoryBatch(t, ctx, session)
				plan := activity.storyPending[id]
				receipt := failed.messages[0].missionPublication
				if plan == nil || receipt == nil || receipt.written.Load() || activity.storyApplied[id] ||
					!reflect.DeepEqual(before, plan.owners[1].baseline[key]) {
					t.Fatal("staged motion lost its prior published baseline", command.Name)
				}
				if err := finishStoryBatch(session, failed); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatal("failed whole-write control did not refuse delivery", err)
				}
				if err := <-done; !errors.Is(err, io.ErrClosedPipe) || receipt.written.Load() || activity.storyApplied[id] ||
					!reflect.DeepEqual(before, plan.owners[1].baseline[key]) {
					t.Fatal("failed delivery acknowledged the gate", command.Name, err)
				}
				retained := core.MissionAuthority[key]
				connection.fail = false
				go func() { done <- activity.projectStoryCommands(ctx, id, []storySensorCommand{command}) }()
				retry := nextStoryBatch(t, ctx, session)
				if len(failed.messages) != len(retry.messages) {
					t.Fatal("gate retry changed the frozen message count")
				}
				for index, message := range failed.messages {
					if !bytes.Equal(message.payload, retry.messages[index].payload) || message.context != retry.messages[index].context {
						t.Fatal("gate retry changed the frozen authority bytes", index)
					}
				}
				if err := finishStoryBatch(session, retry); err != nil {
					t.Fatal(err)
				}
				if err := <-done; err != nil || !receipt.written.Load() || !activity.storyApplied[id] ||
					activity.storyPending[id] != nil || !reflect.DeepEqual(retained, core.MissionAuthority[key]) {
					t.Fatal("successful retry reapplied gate intent or lost its receipt", err)
				}
				if err := activity.projectStoryCommands(ctx, id, []storySensorCommand{command}); err != nil || len(session.outbound) != 0 {
					t.Fatal("acknowledged gate command resent authority", err)
				}
				if core.MissionAuthority[key].(ObjectInitialState).Generation != before.(ObjectInitialState).Generation {
					t.Fatal("gate delivery replaced its initialized generation")
				}
			}
			checked := 0
			for _, gate := range []struct {
				Registry uint32
				Name     string
				Index    int
			}{
				{wakeningTemple, "o_gate_intro", 0}, {wakeningTemple, "o_gate_blocker", 1}, {wakeningTemple, "o_gate_exit", 2},
				{wakeningGrave, "o_gate_intro", 0}, {wakeningGrave, "o_gate_selection", 1}, {wakeningGrave, "o_gate_selection_b", 2}, {wakeningGrave, "o_gate_rush", 3},
			} {
				key := StorySensorKey{gate.Registry, 4, gate.Index}
				state, ok := core.MissionAuthority[key].(ObjectInitialState)
				if !ok {
					continue
				}
				checked++

				fields := state.Arguments[0].Fields
				if !state.Enabled || fields.Channel2Target != 0 || fields.Channel0Target != 1 {
					t.Fatal("gate was not constructed enabled and closed", gate.Name, fields)
				}
				command := objectDeviceMotion(key.Key, gate.Name, true)
				project(key, command, 1)
				opened := core.MissionAuthority[key].(ObjectInitialState).Arguments[0].Fields
				if opened.Channel2Target != 1 || opened.Channel2Revision <= fields.Channel2Revision ||
					opened.Channel0Revision != fields.Channel0Revision || opened.Channel0Target != fields.Channel0Target ||
					opened.Channel1Revision != fields.Channel1Revision || opened.Channel1Target != fields.Channel1Target {
					t.Fatal("Family4 motion merge changed unrelated channels", gate.Name, opened)
				}
				project(key, command, 2)
				if !reflect.DeepEqual(opened, core.MissionAuthority[key].(ObjectInitialState).Arguments[0].Fields) {
					t.Fatal("duplicate opening advanced device revision", gate.Name)
				}
			}
			if checked == 0 {
				t.Fatal("scene constructed none of its gates")
			}
		})
	}
}
