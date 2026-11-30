package bap

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestCrotaEncounterAwardSurvivesPublicationFailure(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "raid-reward")
	account, character, err := main.server.Store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	a := &activityInstance{id: "raid-reward", kind: "crotas-end", owner: account.ID + "/" + character.ID}
	if err = game.CreateUnscriptedActivity(ctx, a.id, a.owner, a.kind, main.server.Store); err != nil {
		t.Fatal(err)
	}
	main.activity = a
	a.sockets[0] = main
	main.outbound = make(chan outboundBatch, 4)
	failure := errors.New("transport failed after committed award")
	writes := make(chan error, 4)
	writes <- failure
	writes <- nil
	go func() {
		for {
			select {
			case batch := <-main.outbound:
				if batch.done != nil {
					batch.done <- <-writes
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	command := game.Command{ID: "earned/0", Type: "objective.complete", Objective: "abyss", IssuedAtUnixMilli: time.Now().UnixMilli()}
	if err = a.awardCrotaEncounter(ctx, command); !errors.Is(err, failure) {
		t.Fatalf("expected publication failure: %v", err)
	}
	first, found, err := main.server.Store.ActivityAwardReceipt(ctx, a.id, "encounter-reward/abyss", character.ID)
	if err != nil || !found || len(first.Stacks) != 2 || !first.Weekly[0].Claimed {
		t.Fatal("earned decision absent", err)
	}
	before, err := main.server.Store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	states, err := loadRuntimeItemStates(ctx, main.server.Store, character.ID, before)
	if err != nil {
		t.Fatal(err)
	}
	for _, grant := range first.Stacks {
		definition, _ := investment.APIItemByHash(grant.ItemHash)
		wantPower := 0
		if definition.Equippable {
			wantPower = character.Level
		}
		if grant.PowerLevel != wantPower {
			t.Fatalf("%s receipt power=%d want %d", definition.Name, grant.PowerLevel, wantPower)
		}
		found := false
		for _, item := range before {
			if item.PublicHash != int64(grant.ItemHash) {
				continue
			}
			key, err := parseHexUint64(item.RuntimeKeyHex)
			if err != nil {
				t.Fatal(err)
			}
			if item.PowerLevel != wantPower || states[key].Talents.ItemLevel != wantPower {
				t.Fatalf("%s stored/projected power=%d/%d want %d", definition.Name, item.PowerLevel, states[key].Talents.ItemLevel, wantPower)
			}
			found = true
		}
		if !found {
			t.Fatalf("awarded %s missing from inventory", definition.Name)
		}
	}
	command.IssuedAtUnixMilli += int64(8 * 24 * time.Hour / time.Millisecond)
	if err = a.awardCrotaEncounter(ctx, command); err != nil {
		t.Fatal(err)
	}
	after, err := main.server.Store.ItemsForCharacter(ctx, character.ID)
	if err != nil || len(after) != len(before) {
		t.Fatal("transport retry duplicated items", err)
	}
	receipt, _, _ := main.server.Store.ActivityAwardReceipt(ctx, a.id, "encounter-reward/abyss", character.ID)
	if receipt.CompletedAtUnixMilli != first.CompletedAtUnixMilli {
		t.Fatal("retry moved earned week")
	}
	// Merely opening the optional Hall chest door does not award its contents.
	if err = a.awardCrotaEncounter(ctx, game.Command{Type: "encounter.activate", Objective: "hall-chest-open"}); err != nil {
		t.Fatal(err)
	}
	if _, found, err = main.server.Store.ActivityAwardReceipt(ctx, a.id, "encounter-reward/hall-chest", character.ID); err != nil || found {
		t.Fatal("door state granted chest", err)
	}
}
