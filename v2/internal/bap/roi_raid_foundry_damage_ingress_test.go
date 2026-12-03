package bap

import (
	"encoding/hex"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidFoundryNativeDamageSurvivesPlayerCoalescing(t *testing.T) {
	activity, session := roiRaidInputFixture(t, "foundry")
	roiRaidAdmitPlayerFixture(activity, session)
	core := session.selectedCore
	core.Load.Epoch, session.towerBubble.sensorEpoch = 0, 0
	playerKey := core.primaryPlayerSensorKey()
	player := core.Senses[playerKey]
	player.LoadEpoch = 0
	core.Senses[playerKey] = player
	boss := StorySensorKey{roiRaidFoundryRegistry, 2, 50}
	core.MissionAuthority[boss] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}

	observer, err := game.OpenDefinition(t.Context(), t.Name(), activity.owner, game.Definition{
		Activity: "native-foundry-damage-observer", Source: `(function(ctx) {
			ctx.on("fixture", function() {
				ctx.state.phase = "foundry";
				ctx.state.sceneEpoch = 1;
			});
			ctx.on("roi.boss.damage", function(event) {
				var changes = ctx.state.changes || (ctx.state.changes = []);
				changes.push(event);
			});
		})`,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := observer.Dispatch(t.Context(), game.Event{ID: "fixture", Type: "fixture"}); err != nil {
		t.Fatal(err)
	}
	activity.game = observer
	// A disabled cold generation is also acknowledged in the native run. Use
	// the received generation and the original later body batches independently.
	seed := aKellRisingNativeActorBatch(t, StorySenseRecord{
		Sensor: boss, Sequence: 2, NativeFields: map[int]uint64{0: 1, 1: 158, 6: 1, 10: 0, 11: 1},
	})
	writeMSBUintBits(seed, 0, 10, 0)
	if _, err := session.destinationCoreSensorFeedback(NewSelectedAccountRequest(session.serviceToken, SAKind06, seed, 0)); err != nil {
		t.Fatal(err)
	}

	// Original native PS4 build 56578 C06 bodies only, stripped at outer byte 21.
	// Frame 4303 has two actor records. Frames 6181 and 6669 interleave the
	// original sparse boss getter with a F12 that carries Orbis assignment -1.
	for i, sample := range []struct {
		frame     int
		raw       string
		bossIndex int
		bossSeq   uint32
		bodyCode  uint64
		playerSeq uint32
	}{
		{4303, "0032490863a0a00c60330000000972490863a0e00ca02f1000000980", 1, 152, 14, 0},
		{6181, "0032490863a0e00ca02e900000099c924218e838038bff8000017708400000c62498ce6663600130000002b02393b8b92d6607c46526b895005972c78800000001283a206526b8950109c00001fffffffc000000000000000000060000080000000000000770", 0, 153, 13, 119},
		{6669, "0032490863a0e00ca02e10000009f926339998d8004c000000ac08e4ee2e4b5981f11949c97758165cb1e2000000004a0e881949c97758427000007fffffff0000000000000000000180000200000000000002a8", 0, 159, 12, 170},
	} {
		body, err := hex.DecodeString(sample.raw)
		if err != nil {
			t.Fatal(err)
		}
		request, err := normalizeOrbisSenseRequest(NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0))
		if err != nil {
			t.Fatal(sample.frame, err)
		}
		update, err := decodeSelectedSense(request)
		if err != nil {
			t.Fatal(sample.frame, err)
		}
		original := update.Records[sample.bossIndex]
		if original.Sensor != boss || original.Sequence != sample.bossSeq || original.NativeFields[8] != sample.bodyCode || len(original.NativeFields) != 4 {
			t.Fatal(sample.frame, "native sparse boss data changed", original)
		}
		if _, err := session.destinationCoreSensorFeedback(request); err != nil {
			t.Fatal(sample.frame, err)
		}
		if sample.playerSeq != 0 {
			if _, err := decodeStorySenseForBuild(request.Body, bapwire.ClientBuildOrbis56578); err == nil {
				t.Fatal(sample.frame, "fixture no longer distinguishes raw and normalized wire")
			}
			current := core.Senses[playerKey]
			if current.Sequence != sample.playerSeq || current.PlayerState.OrbisUnknown28 != -1 {
				t.Fatal(sample.frame, "original native player metadata was not retained", current)
			}
		}
		if err := activity.roiRaidInput(t.Context(), session, request); err != nil {
			t.Fatal(sample.frame, err)
		}
		changes, _ := observer.Snapshot().State["changes"].([]any)
		if len(changes) != i+1 {
			t.Fatalf("frame %d: %d damage events after %d received decrements", sample.frame, len(changes), i+1)
		}
		event := changes[i].(map[string]any)
		health, _ := roiRaidVitalityFraction(sample.bodyCode)
		if event["sequence"] != float64(sample.bossSeq) || event["health"] != health || event["source"] != "9248431d:2:50" {
			t.Fatal(sample.frame, "wrong original actor damage receipt", event)
		}
	}
}
