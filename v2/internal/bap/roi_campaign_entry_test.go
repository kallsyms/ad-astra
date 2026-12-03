package bap

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func TestROICampaignNativePlayerEntryPublisherUsesInstalledInputs(t *testing.T) {
	body, err := os.ReadFile("../../../progress_logs/ps4-port/roi-campaign-entry-inputs.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Rows []struct {
			Index          int16  `json:"index"`
			ActivityHash   uint32 `json:"activityHash"`
			EntryUnknown48 uint32 `json:"entryUnknown48"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(body, &source); err != nil {
		t.Fatal(err)
	}
	selections := []DirectorSelection{roiKingChapter().Selection, roiWallsChapter().Selection,
		roiPlaguelandsChapter().Selection, roiDownloadChapter().Selection, roiTombChapter().Selection,
		roiIronTempleSelection, roiFallSelection, roiPeaceSelection}
	for _, selection := range selections {
		definition, err := activityDefinitionForBuild(selection, bapwire.ClientBuildOrbis56578)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(definition.Kind, func(t *testing.T) {
			var native48 uint32
			for _, row := range source.Rows {
				if row.Index == definition.Global.ActivityIndex && row.ActivityHash == selection.ActivityHash {
					native48 = row.EntryUnknown48
				}
			}
			if native48 == 0 {
				t.Fatal("no independently extracted descriptor+a4 for selection")
			}
			main := newPeerPublicationSession(t, NewRegistry(), nil, "roi-native-entry")
			main.server.clientBuild = bapwire.ClientBuildOrbis56578
			if _, err := main.resourceActivity.selectActivity(selection); err != nil {
				t.Fatal(err)
			}
			session, join := admitGeneratedMissionForTest(t, main, "primary", selection)
			core := session.selectedCore
			membership := cloneMembershipDelta(core.Membership)
			group, ok := core.localMembershipGroup()
			if !ok {
				t.Fatal("native admission has no unique local member")
			}
			membership.Slots[group].Authority = &worldAuthority{Identity: map[int]uint64{0: 3, 3: core.Join.ServiceToken}}
			binding := &selectedAccountPreparedPublication{data: selectedAccountPublicationData{membership: &membership}}
			if err := core.prepareActivityPlayerEntry(binding); err != nil {
				t.Fatal("actual entry preparation", err)
			}
			if binding.playerEntry == nil {
				t.Fatal("source-qualified native admission omitted its entry occurrence")
			}
			if early, err := core.prepareActivityEntryEvent(join.ServiceToken); err != nil || early != nil {
				t.Fatal("unpublished membership released entry", err)
			}
			core.noteActivityEntryMembership(binding)
			publication, err := core.prepareActivityEntryEvent(join.ServiceToken)
			if err != nil || publication == nil || len(publication.rows) != 1 {
				t.Fatal("actual publisher did not release exactly one earned entry", err)
			}
			// The outer Orbis serializer translates this canonical incident. The
			// complete native framing must survive the inverse decoder unchanged.
			native, err := toOrbisIncident.translate(publication.rows[0].Body)
			if err != nil {
				t.Fatal(err)
			}
			canonical, err := fromOrbisIncident.translate(native)
			if err != nil {
				t.Fatal(err)
			}
			incident, err := DecodeStoryIncident(canonical)
			if err != nil {
				t.Fatal(err)
			}
			entry, err := DecodeActivityPlayerIncident(incident.Payload)
			if err != nil || entry.ActivityHash != selection.ActivityHash || entry.Unknown48 != native48 ||
				entry.Unknown44 != directorActivityTypeStory || entry.ScenarioHash != authoredNameHash(definition.Scenario) ||
				entry.Player.CharacterKey != core.Join.Identity.CharacterKey || entry.Player.Unknown10 != core.MissionSeed {
				t.Fatal("native entry changed its installed category/scenario or admitted owner", entry, err)
			}
			core.ActivityEvents.acknowledge(publication.events)
			core.acknowledgeActivityEntryEvents(publication.events)
			if again, err := core.prepareActivityEntryEvent(join.ServiceToken); err != nil || again != nil {
				t.Fatal("entry repeated after whole publication receipt", err)
			}
			prior := core.Globals.Descriptor.Build
			core.Globals.Descriptor.Build = bapwire.ClientBuildPS3
			if _, supported := core.admittedEntrySelection(); supported {
				t.Fatal("PS3 admission borrowed an Orbis-only entry")
			}
			core.Globals.Descriptor.Build = prior
			core.Selection.ActivityHash ^= 1
			if _, supported := core.admittedEntrySelection(); supported {
				t.Fatal("unknown activity borrowed a known type's entry")
			}
		})
	}
}

func TestROICampaignOuterNativeWriterPublishesOneOwnedEntry(t *testing.T) {
	for _, selection := range []DirectorSelection{roiKingChapter().Selection, roiWallsChapter().Selection,
		roiPlaguelandsChapter().Selection, roiDownloadChapter().Selection, roiTombChapter().Selection, roiIronTempleSelection} {
		definition, err := activityDefinitionForBuild(selection, bapwire.ClientBuildOrbis56578)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(definition.Kind, func(t *testing.T) {
			entries := make(chan ActivityPlayerIncident, 8)
			observe := roiFilmWrittenEntryObserver(t, entries)
			_, primary, join := roiFilmTrial(t, selection, observe)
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
			advance(movieCurrentRequest(join, definition.Global.InitialInsertion, definition.Global.InitialSpawnHash))
			advance(roiCampaignNativePlayerFeedback(t, primary, definition.Global.InitialInsertion>>3, 1, false))
			advance(roiCampaignNativePlayerFeedback(t, primary, definition.Global.InitialInsertion>>3, 2, true))
			if len(entries) != 1 || core.PlayerEntry == nil || !core.PlayerEntry.published {
				t.Fatal("outer native selected-account writer omitted or repeated chapter/social entry", len(entries))
			}
			entry := <-entries
			if entry.ActivityHash != selection.ActivityHash || entry.Unknown48 != selection.ActivityType ||
				entry.ScenarioHash != authoredNameHash(definition.Scenario) || entry.Player.CharacterKey != core.Join.Identity.CharacterKey {
				t.Fatal("written native entry changed installed identity/category", entry)
			}
			advance(NewSelectedAccountRequest(join.ServiceToken, SAActivityClientKeepaliveRequest, nil, 0))
			if len(entries) != 0 {
				t.Fatal("ordinary keepalive repeated written entry")
			}
		})
	}
}
