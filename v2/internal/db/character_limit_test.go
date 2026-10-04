package db

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
)

func TestCreationAndImportShareCharacterLimit(t *testing.T) {
	ctx := context.Background()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "limit.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	a, err := root.ResolveRPCNAccount(ctx, "issuer", "alice", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	s, _ := root.WithAccount(ctx, a.ID)
	for n := 0; n < MaxCharactersPerAccount-1; n++ {
		if _, err := s.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"}); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := func(id string) identity.Snapshot {
		return identity.Snapshot{MembershipType: 1, MembershipID: "source", Character: identity.Character{Base: identity.CharacterBase{MembershipID: "source", CharacterID: id, ClassType: 0}, Level: 1}, Progression: json.RawMessage(`{"levelProgression":{"progressionHash":1716568313,"currentProgress":0}}`)}
	}
	// Competing API imports and in-game creation must share the last available slot.
	const attempts = 8
	start := make(chan struct{})
	results := make(chan error, attempts)
	var wg sync.WaitGroup
	for n := 0; n < attempts; n++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			<-start
			var err error
			if n%2 == 0 {
				_, err = s.CreateCharacter(ctx, CreateCharacterInput{Class: "hunter"})
			} else {
				_, err = s.ImportBungieCharacter(ctx, snapshot(fmt.Sprint(n)))
			}
			results <- err
		}(n)
	}
	close(start)
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		} else if !errors.Is(err, ErrCharacterLimit) {
			t.Fatal(err)
		}
	}
	if successes != 1 {
		t.Fatalf("%d creations claimed the last slot", successes)
	}
	characters, _ := s.ListCharacters(ctx)
	if len(characters) != MaxCharactersPerAccount {
		t.Fatal("roster limit not enforced", len(characters))
	}
	if _, err = s.ImportBungieCharacter(ctx, snapshot("blocked")); !errors.Is(err, ErrCharacterLimit) {
		t.Fatal("full account accepted import", err)
	}
	// Simulate removal of an existing character; a new import can use the slot.
	if _, err = s.DB().ExecContext(ctx, `DELETE FROM characters WHERE id=?`, characters[0].ID); err != nil {
		t.Fatal(err)
	}
	imported, err := s.ImportBungieCharacter(ctx, snapshot("new-source"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.DB().ExecContext(ctx, `DELETE FROM characters WHERE id=?`, imported.CharacterID); err != nil {
		t.Fatal(err)
	}
	sources, err := s.BungieImportSources(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, source := range sources {
		found = found || source.CharacterID == "new-source"
	}
	if !found {
		t.Fatal("deletion lost import receipt")
	}
	again, err := s.ImportBungieCharacter(ctx, snapshot("new-source"))
	if err != nil || !again.AlreadyImported {
		t.Fatal("deleted source could be reimported", again, err)
	}
	characters, _ = s.ListCharacters(ctx)
	if len(characters) != MaxCharactersPerAccount-1 {
		t.Fatal("retry recreated deleted character")
	}
}
