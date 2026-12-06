package db

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
)

func TestConcurrentCreationHonorsCharacterLimit(t *testing.T) {
	ctx := context.Background()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "limit.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	a, err := root.ResolveShadNetAccount(ctx, "issuer", "alice", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	s, _ := root.WithAccount(ctx, a.ID)
	for n := 0; n < MaxCharactersPerAccount-1; n++ {
		if _, err := s.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"}); err != nil {
			t.Fatal(err)
		}
	}
	const attempts = 8
	start := make(chan struct{})
	results := make(chan error, attempts)
	var wg sync.WaitGroup
	for range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := s.CreateCharacter(ctx, CreateCharacterInput{Class: "hunter"})
			results <- err
		}()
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
}
