package bap

import (
	"context"
	"errors"
	"io"
	"math"
	"reflect"
	"testing"
	"time"
)

// The full independent80800868 reader validates the record before this
// descriptor-derived prefix read: authority+2c/80800836+0 is31 bits.
func actorRouteMarkerFromRecord(t *testing.T, record initialSensorRecord) uint32 {
	t.Helper()
	if _, err := readDevilsLairActorAuthority(record); err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(record.Data)
	r.bit() // reset
	if !r.bit() {
		t.Fatal("missing actor authority")
	}
	if r.bit() {
		r.u(31)
	}
	r.u(6) // enum04, enum05, enabled
	if r.bit() || !r.bit() {
		t.Fatal("unexpected transform or omitted route")
	}
	marker := uint32(r.u(31))
	if r.err != nil {
		t.Fatal(r.err)
	}
	return marker
}

func TestActorRouteMarkerInitializationChangesAndIndependentInputs(t *testing.T) {
	t.Parallel()
	configured := func(marker uint32, value float32) *ActorRouteState {
		return &ActorRouteState{Unknown00: marker, Reference: nullSensorReference(), ParameterIndex: -1,
			Arguments: []ActorRouteArgument{{Name: 0xed8750e2, Values: [4]float32{value}}}}
	}
	for _, test := range []struct {
		name    string
		old     *ActorRouteState
		next    *ActorRouteState
		restart bool
		want    uint32
		omitted bool
	}{
		{"first configured allocation", nil, configured(0, 1), true, 1, false},
		{"explicit initial marker", nil, configured(7, 1), true, 7, false},
		{"empty default route", nil, &ActorRouteState{Reference: nullSensorReference(), ParameterIndex: -1}, true, 0, false},
		{"changed value", configured(7, 0), configured(0, 1), false, 8, false},
		{"duplicate value", configured(7, 1), configured(0, 1), false, 7, false},
		{"legacy zero marker restart", configured(0, 1), configured(0, 1), true, 1, false},
		{"legacy zero omitted route restart", configured(0, 1), nil, true, 1, false},
		{"clear configured inputs", configured(7, 1), &ActorRouteState{Reference: nullSensorReference(), ParameterIndex: -1}, false, 8, false},
		{"wrap with restart", configured(math.MaxInt32, 0), configured(0, 1), true, 1, false},
		{"maximum marker duplicate", configured(math.MaxInt32, 1), configured(0, 1), false, math.MaxInt32, false},
		{"omitted route", configured(7, 1), nil, false, 7, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			key := StorySensorKey{0xd420fc29, 2, 56}
			core := selectedAccountCore{}
			if test.old != nil {
				core.MissionAuthority = map[StorySensorKey]missionSensorState{key: ActorSensorState{
					Enabled: true, Generation: resourcePointer(uint32(7)), Route: test.old}}
			}
			_, application, err := core.applyMissionSensorCommand(key, ActorSensorState{Enabled: true, Route: test.next}, test.restart, 1)
			if err != nil {
				t.Fatal(err)
			}
			retained := application.Retained.(ActorSensorState)
			if retained.Route.Unknown00 != test.want {
				t.Fatal("native marker did not distinguish applied configuration", retained.Route.Unknown00, test.want)
			}
			publication := application.Publication.(ActorSensorState)
			if test.omitted {
				if publication.Route != nil {
					t.Fatal("omitted route was republished")
				}
				return
			}
			record, err := publication.record(false)
			if err != nil || actorRouteMarkerFromRecord(t, initialSensorRecord{Data: record.Data, Bits: record.Bits}) != test.want {
				t.Fatal("normalized marker did not reach native wire", err)
			}
			if test.old != nil && !test.restart && *retained.Generation != 7 {
				t.Fatal("route invalidation changed actor generation")
			}
		})
	}
	for _, field := range []string{"flags04", "flags05", "list", "reference", "parameter"} {
		t.Run(field, func(t *testing.T) {
			old, next := configured(7, 1), configured(0, 1)
			want := uint32(8)
			switch field {
			case "flags04":
				next.Unknown04 = 1
			case "flags05":
				next.Unknown05 = 1
			case "list":
				next.Unknown08 = []uint32{9}
			case "reference":
				next.Reference = SensorReference{0xd420fc29, 56, 5}
				want = 7
			case "parameter":
				next.ParameterIndex = 1
				want = 7
			}
			got, err := normalizeActorRoute(old, *next)
			if err != nil || got.Unknown00 != want || got.Reference != next.Reference || got.ParameterIndex != next.ParameterIndex {
				t.Fatal("configuration invalidation crossed independent route inputs", got, err)
			}
		})
	}
	for _, pair := range [][2]*ActorRouteState{{configured(math.MaxInt32+1, 0), configured(0, 1)}, {configured(1, 0), configured(math.MaxInt32+1, 1)}} {
		if _, err := normalizeActorRoute(pair[0], *pair[1]); err == nil {
			t.Fatal("invalid marker was hidden by normalization")
		}
	}
}

func TestActorNamedArgumentsQueuedMarkerRetryAndDuplicate(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{0xd420fc29, 2, 56}
	command := storySensorCommand{Role: 1, Registry: key.Key, Family: key.Variant, Name: "test_squad_anchor__ultra",
		ActorArguments: []ActorRouteArgument{{Name: 0xed8750e2, Values: [4]float32{1}}}}
	// Qualify/load the installed catalog before the transport fixture's10s
	// writer deadline. Race-instrumented cold catalog loading can exceed it.
	if actual, err := command.sensorKey("fallen-saber"); err != nil || actual != key {
		t.Fatal("authored scalar controller differs", actual, err)
	}
	activity, session, connection, written := resumeAllocationFixture(t)
	activity.kind, session.selectedCore.Catalog = "fallen-saber", "fallen-saber"
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	initial := ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(7)),
		Route: &ActorRouteState{Reference: nullSensorReference(), ParameterIndex: -1,
			Arguments: []ActorRouteArgument{{Name: 0xed8750e2}}}}
	session.selectedCore.MissionAuthority = map[StorySensorKey]missionSensorState{key: initial}
	connection.fail = true
	if err := activity.projectStoryCommands(ctx, "argument-one", []storySensorCommand{command}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	failed := <-written
	if got := actorRouteMarkerFromRecord(t, resumeAllocationRecord(t, failed, key)); got != 1 {
		t.Fatal("changed named argument did not invalidate native cache0", got)
	}
	connection.fail = false
	if err := activity.projectStoryCommands(ctx, "argument-one", []storySensorCommand{command}); err != nil {
		t.Fatal(err)
	}
	if retry := <-written; !reflect.DeepEqual(failed, retry) {
		t.Fatal("frozen retry rebuilt route marker or wire bytes")
	}
	if err := activity.projectStoryCommands(ctx, "duplicate-one", []storySensorCommand{command}); err != nil {
		t.Fatal(err)
	}
	if got := actorRouteMarkerFromRecord(t, resumeAllocationRecord(t, <-written, key)); got != 1 {
		t.Fatal("duplicate named input rearmed its native setter", got)
	}
	command.ActorArguments[0].Values[0] = 0
	if err := activity.projectStoryCommands(ctx, "argument-zero", []storySensorCommand{command}); err != nil {
		t.Fatal(err)
	}
	if got := actorRouteMarkerFromRecord(t, resumeAllocationRecord(t, <-written, key)); got != 2 {
		t.Fatal("restored named input retained the previous native marker", got)
	}
	final := session.selectedCore.MissionAuthority[key].(ActorSensorState)
	if *final.Generation != 7 || final.Commands != nil || final.Passengers != nil || initial.Route.Unknown00 != 0 || initial.Route.Arguments[0].Values[0] != 0 {
		t.Fatal("argument update changed allocation or mutated the original authority", final)
	}
}
