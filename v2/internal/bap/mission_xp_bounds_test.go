package bap

import (
	"context"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Combat XP is bounded by each mission definition's declared capability.
func TestMissionXPAdapterRetainsActivityBounds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		activity string
		amount   int32
		admitted bool
	}{
		{"restoration", 250, true}, {"restoration", 251, false},
		{"warmind", 55, true}, {"warmind", 56, false},
		{"dark-within", 200, true}, {"dark-within", 250, false},
		{"guardian-intro", 200, true}, {"guardian-intro", 250, false},
		{"unknown", 1, false}, {"restoration", 0, false},
	} {
		a := &activityInstance{kind: tc.activity}
		if definition, known := game.BuiltinDefinition(tc.activity); known {
			runtime, err := game.OpenDefinition(context.Background(), tc.activity, "owner", definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			a.game = runtime
		}
		a.sockets[0] = &Session{}
		command := game.Command{Type: "activity.xp", Objective: "combat", Amount: tc.amount}
		err := a.awardMissionXP(context.Background(), command)
		want := "invalid mission XP command"
		if tc.admitted {
			// An admitted command reaches service validation. No DB or
			// transport can be touched by this deliberately empty session.
			want = "mission XP services unavailable"
		}
		if err == nil || err.Error() != want {
			t.Fatalf("%s amount%d: %v want %s", tc.activity, tc.amount, err, want)
		}
		command.Objective = "unknown"
		if err := a.awardMissionXP(context.Background(), command); err == nil || err.Error() != "invalid mission XP command" {
			t.Fatal("unknown XP source admitted", err)
		}
	}
}
