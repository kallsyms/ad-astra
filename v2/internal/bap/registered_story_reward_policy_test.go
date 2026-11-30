package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestRegisteredStoryRewardPoliciesUseCanonicalMissionKinds(t *testing.T) {
	t.Parallel()
	checked, dormant := 0, 0
	for selection, definition := range activityDefinitions {
		if selection.ActivityType != directorActivityTypeStory {
			continue
		}
		policy, found := investment.MissionRewardByActivity(selection.ActivityHash)
		if !found {
			continue // History-only activities cannot inherit a different XP policy.
		}
		if !definition.Completes {
			dormant++
			t.Logf("story %08x has dormant reward kind %q under non-completing destination catalog %q", selection.ActivityHash, policy.Kind, definition.Kind)
			continue
		}
		checked++
		if policy.Kind != definition.Kind {
			t.Errorf("story %08x reward kind %q differs from registered kind %q", selection.ActivityHash, policy.Kind, definition.Kind)
		}
		if mission, found := definition.gameDefinition(); found && mission.Activity != policy.Kind {
			t.Errorf("story %08x reward kind %q differs from runtime kind %q", selection.ActivityHash, policy.Kind, mission.Activity)
		}
	}
	if checked == 0 {
		t.Fatal("no registered story reward policies were checked")
	}
	t.Logf("checked %d completing story reward policies and %d dormant destination policies", checked, dormant)
}
