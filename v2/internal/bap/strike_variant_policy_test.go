package bap

import (
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/wire"
)

func TestStrikeVariantSearchDoesNotLeakIntoPrivateLaunch(t *testing.T) {
	// These identities come from the installed Activity-node table. The test
	// supplies launch definitions without claiming their encounter implementation.
	for _, node := range []int16{78, 308, 297} {
		installed := installedStrikeActivities[node]
		prior, existed := activityDefinitions[installed.Selection]
		t.Cleanup(func() {
			if existed {
				activityDefinitions[installed.Selection] = prior
			} else {
				delete(activityDefinitions, installed.Selection)
			}
		})
		definition := activityDefinitions[devilsLairActivity]
		definition.Global.ActivityIndex = node
		definition.EntryUnknown48 = installed.EntryCategory
		activityDefinitions[installed.Selection] = definition
	}

	registry := NewRegistry()
	session := &Session{role: "main", server: &Server{Registry: registry}, authenticatedAccountID: "variant-player"}
	for _, trial := range []struct {
		name       string
		node       int16
		wantSearch bool
	}{
		{"ordinary", 299, true},
		{"nightfall", 78, false},
		{"playlist", 308, true},
		{"hunger-pangs", 297, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			selection := installedStrikeActivities[trial.node].Selection
			session.matchmakingDirector(DirectorActivityRequest{
				Subtype: DirectorActivitySubtypeDirectorSelection, SelectionRaw: selection.Marshal(),
			})
			players, _ := registry.matchmaker.count(time.Now())
			if (players == 1) != trial.wantSearch {
				t.Fatalf("queued players = %d, want search = %v", players, trial.wantSearch)
			}
			policy := directorSelectionState(selection).Policy
			if (policy.SearchTimeoutSeconds == uint32(strikeMatchmakingWait.Seconds())) != trial.wantSearch {
				t.Fatal("advertised search policy differs from queue policy")
			}
			global, err := activityGlobalDefinition(selection)
			if err != nil || !global.GameplayClockInitiallyPaused || !global.HasGameplayStatistics {
				t.Fatal("strike variant omitted mission clock/statistics initialization", err)
			}
			core := selectedAccountCore{Selection: selection}
			if admitted, ok := core.admittedEntrySelection(); !ok || admitted != selection {
				t.Fatal("registered variant lost its player-entry identity")
			}
		})
	}
}

func TestDirectorRejectsUnsupportedStrikeCategoriesBeforeMutation(t *testing.T) {
	for _, category := range []uint32{directorActivityTypeStrike, directorActivityTypeNightfall, directorActivityTypeStrikePlaylist} {
		selection := DirectorSelection{ActivityHash: 1, ActivityType: category}
		if _, exists := activityDefinitions[selection]; exists {
			t.Fatal("test requires unsupported activity")
		}
		registry := NewRegistry()
		session := &Session{role: "main", server: &Server{Registry: registry}, sharedTowerSelected: true}
		request := wire.NewEncoder()
		request.Varint(1, 2)
		request.Varint(2, uint64(DirectorActivitySubtypeDirectorSelection))
		request.Bytes(11, selection.Marshal())
		if err := session.handleDirector(t.Context(), Plaintext{Payload: request.BytesValue()}); err == nil {
			t.Fatalf("unsupported category %08x reached activity admission", category)
		}
		if !session.sharedTowerSelected || session.missionInstance() != nil {
			t.Fatal("rejected launch changed the current activity")
		}
		if players, _ := registry.matchmaker.count(time.Now()); players != 0 {
			t.Fatal("unsupported launch started matchmaking")
		}
	}
}
