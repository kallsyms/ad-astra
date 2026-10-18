package bap

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestGuardianWeaponGrantKeepsIdentityAndRetriesPublication(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "weapon-delivery")
	_, _ = main.resourceActivity.selectActivity(guardianActivity)
	a := &activityInstance{kind: "guardian-intro", id: "weapon-delivery"}
	main.activity = a
	s, req := admitGeneratedMissionForTest(t, main, "weapon-activity", guardianActivity)
	if err := s.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	if _, err := s.publishSelectedAccountCore(req); err != nil {
		t.Fatal(err)
	}
	account, character, err := s.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	const showcaseKey = "60000019d4579372"
	_, err = main.server.Store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: showcaseKey, PublicHash: 0xe7fb8eef, RawBAPKind: 0x88ad, Name: "Fatebringer", Bucket: "primary", Container: "backpack", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	s.restorationSent = map[string]bool{"guardian-gameplay-current": true, "guardian-effect/weapon-available": true, "guardian-effect/pickup-armed": true}
	s.selectedCore.Guardian.weaponDeliveryPending = true
	main.outbound = make(chan outboundBatch, 4)
	s.outbound = make(chan outboundBatch, 4)
	s.conn = &storyPartialWriteConn{}
	s.cryptoReady = true
	s.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	var fail atomic.Bool
	fail.Store(true)
	go func() {
		for {
			select {
			case batch := <-main.outbound:
				var err error
				if fail.Load() {
					err = fmt.Errorf("injected investment write failure")
				}
				if batch.done != nil {
					batch.done <- err
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	if err := s.retryGuardianWeapon(ctx, req); err != nil {
		t.Fatal(err)
	}
	if !s.selectedCore.Guardian.weaponDeliveryPending || s.restorationSent["guardian-weapon-granted"] || len(s.outbound) != 0 {
		t.Fatal("failed investment publication consumed pickup or sent acquired effect")
	}
	before, err := main.server.Store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	var weaponKey string
	for _, item := range before {
		if item.RawBAPKind == 0x8e0e && item.PublicHash == 0x1cba8a98 {
			weaponKey = item.RuntimeKeyHex
		}
	}
	if weaponKey == "" || weaponKey == showcaseKey {
		t.Fatal("grant reused showcase identity", weaponKey)
	}
	fail.Store(false)
	done := make(chan error, 1)
	go func() { done <- s.retryGuardianWeapon(ctx, req) }()
	batch := nextStoryBatch(t, ctx, s)
	earthMoonAssertGuardianRetailPair(t, batch)
	if err := finishStoryBatch(s, batch); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if s.selectedCore.Guardian.weaponDeliveryPending || !s.restorationSent["guardian-weapon-granted"] {
		t.Fatal("successful retry did not acknowledge pickup")
	}
	if err := s.retryGuardianWeapon(ctx, req); err != nil {
		t.Fatal(err)
	}
	after, err := main.server.Store.ItemsForCharacter(ctx, character.ID)
	if err != nil || len(after) != len(before) {
		t.Fatal("retry duplicated durable grant", err)
	}
	showcase, err := main.server.Store.ItemByRuntimeKey(ctx, showcaseKey)
	if err != nil || showcase.RawBAPKind != 0x88ad || showcase.PublicHash != 0xe7fb8eef {
		t.Fatal("grant changed unrelated showcase item", err)
	}
}
