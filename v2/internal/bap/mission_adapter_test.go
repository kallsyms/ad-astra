package bap

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Older behavior fixtures choose one unique mission kind. Production receives
// the actual DirectorSelection and never reconstructs an alias from its kind.
func (s *Session) selectStoryInstance(ctx context.Context, selected bool, launchContext uint32, kinds ...string) error {
	kind := "restoration"
	if len(kinds) != 0 && kinds[0] != "" {
		kind = kinds[0]
	}
	for selection, definition := range activityDefinitions {
		if definition.Kind == kind {
			return s.selectMissionInstance(ctx, selected, launchContext, selection)
		}
	}
	if !selected {
		return s.selectMissionInstance(ctx, false, launchContext, DirectorSelection{})
	}
	return fmt.Errorf("unknown activity kind %q", kind)
}

func TestLaunchRetainsExactAliasPolicy(t *testing.T) {
	const kind = "alias-policy-test"
	selections := []DirectorSelection{devilsLairActivity, crotasEndHardActivity}
	prior := []activityDefinition{activityDefinitions[selections[0]], activityDefinitions[selections[1]]}
	t.Cleanup(func() {
		for i, selection := range selections {
			activityDefinitions[selection] = prior[i]
		}
	})
	for i, selection := range selections {
		definition := prior[0]
		definition.Kind = kind
		definition.Adapter = &activityAdapter{Definition: func() game.Definition {
			return game.Definition{Activity: kind, Source: `(function(ctx) {})`}
		}}
		definition.MissionLevel = uint8(8 + i*32)
		definition.Global.ActivityIndex = int16(299 + i)
		definition.RewardItems = []uint16{uint16(0x8000 + i)}
		checkpoint := *definition.Checkpoints
		checkpoint.Countdown = time.Duration(4+i) * time.Second
		definition.Checkpoints = &checkpoint
		activityDefinitions[selection] = definition
	}
	s := &Session{id: "alias-owner"}
	if err := s.selectMissionInstance(t.Context(), true, 8, selections[0]); err != nil {
		t.Fatal(err)
	}
	first := s.missionInstance()
	if err := s.selectMissionInstance(t.Context(), true, 8, selections[1]); err != nil {
		t.Fatal(err)
	}
	second := s.missionInstance()
	if first == second || !first.retired {
		t.Fatal("different alias reused the old launch despite a different selection")
	}
	// Later catalog changes cannot reinterpret a running launch or its rewards.
	activityDefinitions[selections[1]] = activityDefinitions[selections[0]]
	for i, instance := range []*activityInstance{first, second} {
		if instance.game.Snapshot().ActivityHash != selections[i].ActivityHash {
			t.Fatal("durable runtime lost the admitted Director variant", i)
		}
		policy, ok := instance.completionPolicy()
		if !ok || policy.activity != uint16(299+i) || policy.statusValue != uint32(8+i*32) || len(policy.items) != 1 || policy.items[0] != uint16(0x8000+i) {
			t.Fatal("launch borrowed another alias's completion policy", i, policy)
		}
		checkpoint, err := instance.checkpointDefinition("refinery", "barrier")
		if err != nil || checkpoint.Countdown != time.Duration(4+i)*time.Second {
			t.Fatal("launch borrowed another alias's checkpoint policy", i, checkpoint.Countdown, err)
		}
	}
}

// A newly registered mission must use the same durable outbox as established
// missions. Failed delivery cannot consume its command or repeat game input.
func TestRegisteredMissionRetriesProjectionWithoutRepeatingProgress(t *testing.T) {
	const kind = "adapter-behavior-test"
	selection := DirectorSelection{ActivityHash: 1, ActivityType: directorActivityTypeStrike}
	if _, exists := activityDefinitions[selection]; exists {
		t.Fatal("test selection already registered")
	}
	defer delete(activityDefinitions, selection)
	failure := errors.New("publication unavailable")
	var delivered []game.Command
	var scheduled int
	adapter := &activityAdapter{
		Definition: func() game.Definition {
			return game.Definition{Activity: kind, Source: `(function(ctx) {
				ctx.on("activity.created", function() { ctx.state.phase = "loading"; ctx.state.progress = 0; });
				ctx.on("activity.ready", function() {
					ctx.state.phase = "defense";
					ctx.state.progress++;
					ctx.emit("encounter.activate", { id: "defense" });
				});
			})`, Commands: []game.CommandCapability{{Type: "encounter.activate", Names: []string{"defense"}}}}
		},
		Project: func(_ context.Context, _ *activityInstance, command game.Command, state map[string]any) error {
			if state["phase"] != "defense" || state["progress"] != float64(1) {
				t.Fatal("projection lost the committed transition", state)
			}
			delivered = append(delivered, command)
			return failure
		},
		Schedule: func(context.Context, *activityInstance) { scheduled++ },
	}
	activityDefinitions[selection] = activityDefinition{Kind: kind, Adapter: adapter}
	s := &Session{id: "adapter-owner"}
	if err := s.selectStoryInstance(t.Context(), true, 1, kind); err != nil {
		t.Fatal(err)
	}
	a := s.missionInstance()
	if err := a.ready(t.Context()); !errors.Is(err, failure) {
		t.Fatal("failed publication was not retained", err)
	}
	if len(a.game.Snapshot().Pending) != 1 || scheduled != 0 {
		t.Fatal("failed delivery consumed its outbox or advanced deadlines")
	}
	failure = nil
	if err := a.ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(delivered) != 2 || delivered[0] != delivered[1] || len(a.game.Snapshot().Pending) != 0 || scheduled != 1 {
		t.Fatal("retry changed command identity or did not finish", delivered, scheduled)
	}
	if a.game.Snapshot().State["progress"] != float64(1) {
		t.Fatal("readiness retry repeated progression")
	}
}

func TestStrikeEntryUsesRegisteredDescriptorCategory(t *testing.T) {
	main := newPeerPublicationSession(t, NewRegistry(), nil, "strike-descriptor")
	_, _ = main.resourceActivity.selectActivity(devilsLairActivity)
	s, _ := admitGeneratedMissionForTest(t, main, "entry", devilsLairActivity)
	selection := DirectorSelection{ActivityHash: 1, ActivityType: directorActivityTypeStrike}
	if _, exists := activityDefinitions[selection]; exists {
		t.Fatal("test selection already registered")
	}
	defer delete(activityDefinitions, selection)
	definition := activityDefinitions[devilsLairActivity]
	activityDefinitions[selection] = definition
	event, err := s.selectedCore.activityPlayerEvent(selection)
	if err != nil {
		t.Fatal(err)
	}
	if event.ActivityHash != selection.ActivityHash || event.Unknown44 != directorActivityTypeStrike || event.Unknown48 != 0xb9d966e7 {
		t.Fatal("entry did not retain selected identity and authored categories", event)
	}
	definition.EntryUnknown48 = 0
	activityDefinitions[selection] = definition
	if _, err := s.selectedCore.activityPlayerEvent(selection); err == nil {
		t.Fatal("entry invented an absent category binding")
	}
	delete(activityDefinitions, selection)
	if _, err := s.selectedCore.activityPlayerEvent(selection); err == nil {
		t.Fatal("entry admitted an unregistered strike")
	}
}

func TestActivityAdapterSocialDestinationsAndLegacyHooks(t *testing.T) {
	tower := activityDefinitions[towerActivity]
	if !tower.isSocialDestination() || !tower.isSharedSocialDestination() || !tower.usesSelectedAccountCore() {
		t.Fatalf("tower social adapter capabilities = %+v", tower.Adapter)
	}
	if _, hasScript := tower.gameDefinition(); hasScript {
		t.Fatal("tower social destination unexpectedly exposed a gameplay script")
	}
	reef := activityDefinitions[reefActivity]
	if !reef.isSocialDestination() || reef.isSharedSocialDestination() || !reef.usesSelectedAccountCore() {
		t.Fatalf("reef social adapter capabilities = %+v", reef.Adapter)
	}
	if _, hasScript := reef.gameDefinition(); hasScript {
		t.Fatal("reef social destination unexpectedly exposed a gameplay script")
	}
	// An empty core without a selection must not fall back to Tower's empty catalog.
	if got := (&selectedAccountCore{}).activityAdapter(); got != nil {
		t.Fatalf("zero core matched adapter %+v", got)
	}
	if got := (&selectedAccountCore{Selection: towerActivity}).activityAdapter(); got == nil || got.Social == nil {
		t.Fatalf("tower core failed to resolve social adapter: %+v", got)
	}

	if adapter := activityDefinitions[restorationActivity].Adapter; adapter == nil || adapter.Schedule == nil || adapter.Input == nil {
		t.Fatalf("restoration adapter missing Schedule/Input hooks: %+v", adapter)
	}
	if adapter := activityDefinitions[warmindActivity].Adapter; adapter == nil || adapter.Schedule == nil || adapter.Input == nil || adapter.Project == nil || !adapter.CombatInput {
		t.Fatalf("warmind adapter missing Schedule/Input/Project/CombatInput hooks: %+v", adapter)
	}
	if adapter := activityDefinitions[darkWithinActivity].Adapter; adapter == nil || adapter.Input == nil || !adapter.CombatInput {
		t.Fatalf("dark-within adapter missing Input/CombatInput hooks: %+v", adapter)
	}
	if adapter := activityDefinitions[guardianActivity].Adapter; adapter == nil || adapter.Project == nil || adapter.PostDelivery == nil {
		t.Fatalf("guardian adapter missing Project/PostDelivery hooks: %+v", adapter)
	}
}
