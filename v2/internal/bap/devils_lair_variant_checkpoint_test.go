package bap

import (
	"testing"
	"time"
)

func TestDevilsNightfallRecoveryRequiresAdmittedSoloMembership(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name   string
		change func(*selectedAccountCore, *Session)
		want   bool
	}{
		{"solo_without_search", func(*selectedAccountCore, *Session) {}, true},
		{"unknown_membership", func(core *selectedAccountCore, _ *Session) { core.Membership.Counters[0] = nil }, false},
		{"connected_peer", func(core *selectedAccountCore, _ *Session) { core.Membership.Counters[0] = resourcePointer(uint32(3)) }, false},
	} {
		t.Run(trial.name, func(t *testing.T) {
			selection := installedStrikeActivities[78].Selection
			definition := activityDefinitions[selection]
			registry := NewRegistry()
			server := &Server{Registry: registry, RequireAuthentication: true}
			activity := &activityInstance{kind: definition.Kind, selection: selection, policy: &definition}
			main := &Session{id: "main", role: "main", server: server, authenticatedAccountID: "owned", activity: activity}
			registry.register(main)
			join := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{AccountKey: 41, CharacterKey: 42, ConnectionIdentity: 43}}
			core := &selectedAccountCore{Catalog: definition.Catalog, Selection: selection, Role: SelectedAccountPrimaryStream, Join: join,
				Published: true, ClientSceneInitialized: true, Membership: initialSelectedAccountMembership(join)}
			primary := &Session{id: "primary", role: "activity", server: server, authenticatedAccountID: "owned", activity: activity,
				restorationSocket: 1, selectedCore: core}
			activity.sockets[0] = primary
			main.matchmakingDirector(DirectorActivityRequest{Subtype: DirectorActivitySubtypeDirectorSelection, SelectionRaw: selection.Marshal()})
			if participants := registry.matchmaker.participants(main); len(participants) != 0 {
				t.Fatal("private Nightfall launch started matchmaking")
			}
			trial.change(core, main)
			if got := activity.checkpointSolo(primary); got != trial.want {
				t.Fatalf("solo=%v, want %v", got, trial.want)
			}
		})
	}
}

func TestDevilsMatchmadeAliasesKeepSearchRosterRecovery(t *testing.T) {
	t.Parallel()
	for _, node := range []int16{299, 308} {
		selection := installedStrikeActivities[node].Selection
		definition := activityDefinitions[selection]
		registry := NewRegistry()
		server := &Server{Registry: registry, RequireAuthentication: true}
		activity := &activityInstance{kind: definition.Kind, selection: selection, policy: &definition}
		main := &Session{id: "main", role: "main", server: server, authenticatedAccountID: "owned", activity: activity}
		registry.register(main)
		primary := &Session{id: "primary", role: "activity", server: server, authenticatedAccountID: "owned", activity: activity, restorationSocket: 1}
		activity.sockets[0] = primary
		if activity.checkpointSolo(primary) {
			t.Fatalf("node %d admitted an unknown search roster", node)
		}
		registry.matchmaker.enter(main, selection.Marshal(), time.Now())
		if !activity.checkpointSolo(primary) {
			t.Fatalf("node %d rejected its isolated solo search", node)
		}
		registry.matchmaker.remove(main)
		if activity.checkpointSolo(primary) {
			t.Fatalf("node %d recovered after its search roster disappeared", node)
		}
	}
}
