package game_test

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestMissionSeedSurvivesReopenAndCannotBeOverwritten(t *testing.T) {
	store, err := dbfixture.Open(t.Context(), filepath.Join(t.TempDir(), "seed.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	definition := game.Definition{Activity: "seed-test", Source: `(function(ctx) {
        ctx.on("inspect", function() {
            ctx.state.seed = ctx.seed;
            ctx.seed = 0;
            ctx.state.afterWrite = ctx.seed;
        });
    })`}
	for index, id := range []string{"first-owned-instance", "second-owned-instance", "first-owned-instance"} {
		runtime, err := game.OpenDefinition(t.Context(), id, "owner", definition, store)
		if err != nil {
			t.Fatal(err)
		}
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprintf("inspect/%d", index), Type: "inspect"}); err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256([]byte(id))
		want := float64(binary.BigEndian.Uint32(digest[:4]))
		state := runtime.Snapshot().State
		if state["seed"] != want || state["afterWrite"] != want {
			t.Fatal("instance seed changed on overwrite or reopen", id, state)
		}
	}
}
