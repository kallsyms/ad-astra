package bap

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func TestROIKingLandingSpawnMatchesIndependentPlacedOpening(t *testing.T) {
	data, err := os.ReadFile("../../../progress_logs/ps4-port/roi-king-spawn-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Selected string `json:"selected_group"`
		Groups   []struct {
			Group    string  `json:"group"`
			Count    int     `json:"count"`
			Distance float64 `json:"nearest_landing_distance"`
		} `json:"groups_by_landing_distance"`
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	if len(source.Groups) != 7 || source.Groups[0].Group != source.Selected || source.Groups[0].Count != 3 || source.Groups[0].Distance >= 3 || source.Groups[1].Distance <= 100 {
		t.Fatal("landing group lost its unique placed-opening association", source)
	}
	spawn, err := strconv.ParseUint(source.Selected, 16, 32)
	if err != nil {
		t.Fatal(err)
	}
	definition := roiKingChapter().definition()
	if definition.Global.InitialInsertion != 9 || definition.Adapter.Startup.Playable.Index != 8 ||
		definition.Global.InitialSpawnHash != uint32(spawn) || definition.Adapter.Startup.Playable.Hash != uint32(spawn) {
		t.Fatal("King startup lost the authored landing group or existing scene handshake")
	}
	for _, chapter := range []roiCampaignChapter{roiPlaguelandsChapter(), roiTombChapter()} {
		if chapter.definition().Global.InitialSpawnHash != EmptyDefinitionHash {
			t.Fatal("King's source spawn leaked to another chapter", chapter.Kind)
		}
	}
}

func TestROIKingNativeOpeningRetirementPublishesLandingGroup(t *testing.T) {
	writtenGlobals := make(chan GlobalActivityState, 64)
	observe := func(batch outboundBatch) {
		for _, message := range batch.messages {
			if message.msgID != MsgSelectedAccountResp {
				continue
			}
			row, err := ParseSelectedAccountResponse(message.payload)
			if err != nil || row.RowKind != SAGlobalActivityState {
				continue
			}
			globals, err := parseGlobalActivityForBuild(row.Body, bapwire.ClientBuildOrbis56578)
			if err != nil {
				t.Error("native global publication", err)
				continue
			}
			writtenGlobals <- globals
		}
	}
	_, primary, join := roiFilmTrial(t, roiKingChapter().Selection, observe)
	core := primary.selectedCore
	advance := func(request SelectedAccountRequest) {
		t.Helper()
		written, err := runCinematicStoryRequest(t, primary, request, false)
		if err != nil {
			t.Fatal(err)
		}
		flushed, err := runCinematicStoryOperation(t, primary, func(ctx context.Context) error {
			return primary.flushSelectedAccountPublication(ctx, core)
		}, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, batch := range append(written, flushed...) {
			observe(batch)
		}
	}
	advance(NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	var binding SchemaBitWriter
	binding.WriteBit(true)
	writeWorldDelta(&binding, worldAuthority{Identity: map[int]uint64{0: 3, 3: core.Join.ServiceToken}})
	advance(NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, binding.Bytes(), 0))
	advance(movieCurrentRequest(join, 9, roiKingLandingSpawn))
	advance(roiCampaignNativePlayerFeedback(t, primary, 1, 1, false))
	initial := WorldLoadReference{Unknown00: 1, Index: 9, Hash: roiKingLandingSpawn}
	advance(startupLoadRequest(join, 3, initial))
	advance(startupLoadRequest(join, 0, initial))
	advance(roiCampaignNativePlayerFeedback(t, primary, 1, 2, true))
	if core.Startup == nil || core.Startup.Lifetime.Phase != ActivityLifetimeCinematic || core.Startup.PlayableRequested {
		t.Fatal("native initial load did not retain the opening cinematic")
	}
	advance(roiFilmIncidentRequest(t, join, IncidentCinematicRetired, 1, core.Join.Identity.CharacterKey, *core.Startup.CinematicKey))
	if !core.Startup.PlayableRequested || core.Load.Goal.Index != 8 || core.Load.Goal.Hash != roiKingLandingSpawn || core.Globals.ReferenceHash != roiKingLandingSpawn {
		t.Fatal("earned movie retirement lost the playable landing group", core.Load.Goal)
	}
	var published bool
	for len(writtenGlobals) != 0 {
		globals := <-writtenGlobals
		published = published || globals.ReferenceIndex == 8 && globals.ReferenceHash == roiKingLandingSpawn
	}
	if !published {
		t.Fatal("actual native writer omitted the playable spawn reference")
	}
}
