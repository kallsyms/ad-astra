package db

import (
	"path/filepath"
	"testing"
)

func TestCreateCharacterPersistsSharedStarterCreationRoles(t *testing.T) {
	for _, class := range []string{"titan", "hunter", "warlock"} {
		t.Run(class, func(t *testing.T) {
			store, err := openBackendStore(t, t.Context(), filepath.Join(t.TempDir(), "starter.sqlite"), "account")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			created, err := store.CreateCharacter(t.Context(), CreateCharacterInput{Class: class, Race: "human", Gender: "masculine"})
			if err != nil {
				t.Fatal(err)
			}
			if len(created.Items) != 12 {
				t.Fatalf("created %d starter items, want12", len(created.Items))
			}
			armor, ghost := 0, 0
			for _, item := range created.Items {
				state, err := store.ItemTalents(t.Context(), item.RuntimeKeyHex)
				if err != nil {
					t.Fatal(err)
				}
				want := [3]int{}
				switch item.Bucket {
				case "helmet", "gauntlets", "chest", "legs", "class_item":
					want = [3]int{1, 1, 0}
					armor++
				case "ghost":
					want = [3]int{1, 0, 0}
					ghost++
				}
				if got := [3]int{state.ItemLevel, state.RequiredLevel, state.QualityLevel}; got != want {
					t.Fatalf("%s native creation=%v, want%v", item.Bucket, got, want)
				}
				if item.PowerLevel != 0 {
					t.Fatal("native recipe changed the independent stored API power", item.Bucket, item.PowerLevel)
				}
			}
			if armor != 5 || ghost != 1 {
				t.Fatalf("starter roles: armor%d, Ghost%d", armor, ghost)
			}
		})
	}
}
