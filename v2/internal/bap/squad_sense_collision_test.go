package bap

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

type collidingSquadSense struct {
	generation *uint32
	consumed   int32
}

// Construct adversarial ordering from the canonical native schema. The native
// 142-report fixture remains unchanged; these rows intentionally share a key
// and sequence across rejected/accepted generations in one packet.
func collidingSquadSenseBody(t *testing.T, rows []collidingSquadSense) []byte {
	t.Helper()
	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatal(err)
	}
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	for _, row := range rows {
		writer.WriteBit(true)
		writer.WriteUint(uint64(nexusServitorSenseKey.Key), 32)
		writer.WriteUint(2, 7)
		writer.WriteUint(uint64(nexusServitorSenseKey.Index+32768), 16)
		writer.WriteBit(true)
		fields := bapwire.SchemaFields{
			3: {Scalar: 1}, 6: {}, 7: {}, 8: {}, 9: {},
			10: {Fields: bapwire.SchemaFields{
				0: {Scalar: 1},
				1: {Array: &bapwire.SchemaArray{Count: 1, Entries: map[int]bapwire.SchemaFields{
					0: {0: {Scalar: uint64(uint32(row.consumed) ^ 0x80000000)}},
				}}},
			}},
		}
		if row.generation != nil {
			fields[0] = bapwire.SchemaValue{Scalar: uint64(*row.generation)}
		}
		if err := (bapwire.SchemaRecord{Schema: bapwire.SchemaID(schemas[1]), Fields: fields}).WriteTo(&writer); err != nil {
			t.Fatal(err)
		}
		writer.WriteUint(1, 32)
	}
	writer.WriteBit(false)
	return writer.Bytes()
}

func TestSquadSenseCohortIdenticalKeySequenceConsumesOnlyAdmittedPosition(t *testing.T) {
	t.Parallel()
	old := collidingSquadSense{generation: resourcePointer(uint32(1)), consumed: 1}
	live := collidingSquadSense{generation: resourcePointer(uint32(2)), consumed: 0}
	sparseOld := collidingSquadSense{consumed: 1}
	for _, test := range []struct {
		name     string
		rows     []collidingSquadSense
		accepted int
	}{
		{"old generation then new", []collidingSquadSense{old, live}, 1},
		{"new generation then old", []collidingSquadSense{live, old}, 0},
		{"preseed old quota then new seed", []collidingSquadSense{sparseOld, live}, 1},
		{"new seed then duplicate sparse quota", []collidingSquadSense{live, sparseOld}, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			session, activity := newNexusCohortSession(t)
			core := session.selectedCore
			retainNexusCohortDemand(core, 2)
			body := collidingSquadSenseBody(t, test.rows)
			update := admitNexusCohortBody(t, session, body)
			if len(update.Records) != 2 {
				t.Fatal("collision test lost same-packet records")
			}
			copy := *core
			copy.freshSquadSenseGenerations = maps.Clone(core.freshSquadSenseGenerations)
			projected := copy.committedStrikeSquadSenses(update, copy.MissionAuthority)
			key := committedSquadSenseKey{nexusServitorSenseKey, 1, test.accepted}
			if len(projected) != 1 || !reflect.DeepEqual(projected[key], update.Records[test.accepted]) {
				t.Fatal("rejected row consumed accepted position's native identity/quota", projected)
			}
			// Exercise the production consumer too: rekeying only the cache
			// cannot leave authoredStrikeInput's lookup on the coarse key.
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.NexusDefinition(), nil)
			if err != nil {
				t.Fatal(err)
			}
			for index, event := range []game.Event{
				{Type: "activity.created"}, {Type: "activity.ready"},
				{Type: "strike.scene.ready", Data: map[string]any{"id": "engineering"}},
			} {
				event.ID = fmt.Sprint("setup/", index)
				if err := runtime.Dispatch(t.Context(), event); err != nil {
					t.Fatal(err)
				}
			}
			if err := runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
				t.Fatal(err)
			}
			activity.game = runtime
			scenes, err := nexusSpec().resolve()
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() {
				done <- activity.authoredStrikeInput(ctx, session, SelectedAccountRequest{
					Kind: SAKind06, ServiceToken: session.serviceToken, Body: body}, scenes)
			}()
			for {
				select {
				case batch := <-session.outbound:
					if err := finishStoryBatch(session, batch); err != nil {
						t.Fatal(err)
					}
				case err := <-done:
					if err != nil {
						t.Fatal(err)
					}
					state := runtime.Snapshot().State
					if state["servitorStage"] != float64(1) || state["engineeringComplete"] == true {
						t.Fatal("rejected old quota cleared the current native cohort", state)
					}
					squad, present := state["squads"].(map[string]any)["servitor_1"].(map[string]any)
					if !present || squad["generation"] != float64(2) || squad["cleared"] == true {
						t.Fatal("actual admitted live seed was dropped or replaced", squad)
					}
					return
				case <-ctx.Done():
					t.Fatal("collision input publication did not finish", ctx.Err())
				}
			}
		})
	}
}
