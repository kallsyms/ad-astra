package bap

import (
	"bytes"
	"context"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func profileRequest(key uint64) []byte {
	return (ResourceSubscriptionRequest{ParentKind: 1, ParentKey: key}).Marshal()
}

func startProfileSubscription(trial peerDetailsTrial) <-chan error {
	done := make(chan error, 1)
	go func() {
		done <- trial.requester.handleBootstrapResourceGate(trial.ctx, Plaintext{Context: 62, Payload: profileRequest(trial.account)})
	}()
	return done
}

func finishProfileBatch(t *testing.T, trial peerDetailsTrial, batch outboundBatch) ResourceParent {
	t.Helper()
	list, err := ParseResourceListPayload(batch.messages[0].payload)
	if err != nil || len(list.Parents) != 1 || list.Parents[0].Type != 1 || list.Parents[0].Key != trial.account || list.Parents[0].Flags != 1 {
		t.Fatal("profile envelope", list, err)
	}
	if err := finishStoryBatch(trial.requester, batch); err != nil {
		t.Fatal(err)
	}
	return list.Parents[0]
}

func TestPeerProfileHandlerPublishesOnlyPublicEquippedData(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	_, character, err := trial.subject.accountProjectionState(trial.ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Same-kind backpack and equipped items have distinct keys. Only the actual
	// equipped key may be exported; the backpack instance is private.
	for _, container := range []string{"inventory", "equipped"} {
		if _, err := trial.subject.server.Store.GrantItem(trial.ctx, db.GrantItemInput{
			CharacterID: character.ID, RawBAPKind: 0x8e0e, PublicHash: 0x1cba8a98,
			Bucket: "primary", Container: container, PowerLevel: 1, StackCount: 1,
		}); err != nil {
			t.Fatal(err)
		}
	}
	done := startProfileSubscription(trial)
	batch := nextDetailsBatch(t, trial)
	parent := finishProfileBatch(t, trial, batch)
	if err := <-done; err != nil || !batch.messages[0].peerDetailsPublication.written.Load() {
		t.Fatal("normal C0c1 did not commit the public profile", err)
	}
	if len(parent.Children) < 3 || parent.Children[0].Token != 0x536956f0 || parent.Children[0].Key != trial.account {
		t.Fatal("missing keyed public profile link", parent.Children)
	}
	profile := parent.Children[1]
	if profile.Token != 0x91b5e5a9 || profile.Key == trial.account {
		t.Fatal("missing distinct selected-character profile", parent.Children)
	}
	fields, err := schemaFieldSpansForBuild(profile.Body, 0x808017a5, bapwire.ClientBuildOrbis56578)
	if err != nil || len(fields) != 9 {
		t.Fatal("native profile nine-field schema", fields, err)
	}
	for _, index := range []int{0, 1, 4, 5, 7, 8} {
		if !fields[index].Present {
			t.Fatalf("missing public profile field%d", index)
		}
	}
	if fields[2].Present {
		t.Fatal("fixture has no stored appearance; an appearance was invented")
	}
	for _, index := range []int{3, 6} {
		if fields[index].Present {
			t.Fatalf("unqualified collection%d was exported", index)
		}
	}
	items, err := trial.subject.server.Store.ItemsForCharacter(trial.ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := map[uint64]bool{}
	for _, item := range items {
		_, known := rosterEquipmentSlots[item.Bucket]
		if item.Container == "equipped" && known {
			key, _ := parseHexUint64(item.RuntimeKeyHex)
			want[key] = true
		}
	}
	if len(parent.Children) != len(want)+2 {
		t.Fatal("profile included non-equipped rows", len(parent.Children), len(want))
	}
	for _, child := range parent.Children[2:] {
		if child.Token != 0xef38431d || !want[child.Key] {
			t.Fatal("non-public item token/key", child)
		}
		fields := orbisInvestmentSpans(t, child.Body, 0x80801732)
		if !fields[0].Present || fields[0].Value != child.Key || !fields[3].Present {
			t.Fatal("equipped item is not a complete native runtime row", child.Key)
		}
	}
	r := newBubbleReader(profile.Body)
	r.Position = fields[5].Start + 1
	seen := map[uint64]bool{}
	for range 20 {
		key := r.u(64)
		if key != 0 {
			if !want[key] || seen[key] {
				t.Fatal("equipped table references a private/duplicate item", key)
			}
			seen[key] = true
		}
	}
	if r.err != nil || r.Position != fields[5].End || len(seen) != len(want) {
		t.Fatal("native twenty-key equipment table extent/membership", r.err)
	}
	references := newBubbleReader(profile.Body)
	references.Position = fields[4].Start + 1
	if references.bit() || !references.bit() {
		t.Fatal("opaque reference header was invented or fixed reference array is absent")
	}
	r.Position = fields[5].Start + 1
	for slot := range 20 {
		if !references.bit() {
			t.Fatalf("reference%d kind is absent", slot)
		}
		kind := references.u(16)
		if !references.bit() {
			t.Fatalf("reference%d key is absent", slot)
		}
		key := references.u(64)
		if key != r.u(64) || (key != 0 && !want[key]) || (key == 0) != (kind == 0x7fff) {
			t.Fatalf("reference%d leaks private membership or disagrees with its equipment slot", slot)
		}
		for range 3 {
			if references.bit() {
				t.Fatalf("reference%d exposes private/opaque metadata", slot)
			}
		}
	}
	if references.err != nil || references.Position != fields[4].End || r.err != nil {
		t.Fatal("public reference array extent", references.err, r.err)
	}
	if len(trial.requester.publicResources) != 0 {
		t.Fatal("peer profile contaminated the caller's owned resource cache")
	}
}

// This follows 00820e0c..00820ef8: class1(selected key), then the indexed
// 32-byte reference at +830, then that reference's +8 key in class3.
// The separate twenty-u64 array at +ab0 cannot satisfy this lookup.
func profileItemAtIndex(parent ResourceParent, account uint64, index int) (RuntimeItemState, bool) {
	profile, ok := previewProfileFromParent(parent, account)
	if !ok || index < 0 || index >= 20 {
		return RuntimeItemState{}, false
	}
	fields, err := schemaFieldSpansForBuild(profile.Body, 0x808017a5, bapwire.ClientBuildOrbis56578)
	if err != nil || !fields[4].Present {
		return RuntimeItemState{}, false
	}
	r := newBubbleReader(profile.Body)
	r.Position = fields[4].Start + 1
	if r.bit() || !r.bit() { // unknown header absent; reference array present
		return RuntimeItemState{}, false
	}
	var kind uint16
	var key uint64
	for slot := range 20 {
		if !r.bit() {
			return RuntimeItemState{}, false
		}
		currentKind := uint16(r.u(16))
		if !r.bit() {
			return RuntimeItemState{}, false
		}
		currentKey := r.u(64)
		for range 3 {
			if r.bit() { // private reference metadata must not be exported
				return RuntimeItemState{}, false
			}
		}
		if slot == index {
			kind, key = currentKind, currentKey
		}
	}
	if r.err != nil || r.Position != fields[4].End || kind == 0x7fff || key == 0 {
		return RuntimeItemState{}, false
	}
	for _, child := range parent.Children {
		if child.Token != 0xef38431d || child.Key != key {
			continue
		}
		r := newBubbleReader(child.Body)
		r.build = bapwire.ClientBuildOrbis56578
		fields, err := scanSelectedSchemaState(r, 0x80801732, -1, 0, true)
		if err != nil || storyPadding(r, len(child.Body)) != nil || !fields[0].Present || fields[0].Value != key || !fields[3].Present || fields[3].Value != uint64(kind) {
			return RuntimeItemState{}, false
		}
		return RuntimeItemState{Key: key, RawKind: kind}, true
	}
	return RuntimeItemState{}, false
}

func TestPeerProfileSupportsIndexedEquipmentLookup(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	_, character, err := trial.subject.accountProjectionState(trial.ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, container := range []string{"inventory", "equipped"} {
		if _, err := trial.subject.server.Store.GrantItem(trial.ctx, db.GrantItemInput{
			CharacterID: character.ID, RawBAPKind: 0x9421, PublicHash: 4100639365, Bucket: "heavy", Container: container, PowerLevel: 1, StackCount: 1,
		}); err != nil {
			t.Fatal(err)
		}
	}
	done := startProfileSubscription(trial)
	parent := finishProfileBatch(t, trial, nextDetailsBatch(t, trial))
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	item, ok := profileItemAtIndex(parent, trial.account, 8) // installed heavy slot
	if !ok || item.RawKind != 0x9418 {
		t.Fatal("public profile cannot resolve its Raze-Lighter reference to a complete runtime item")
	}
	profile, _ := previewProfileFromParent(parent, trial.account)
	fields, err := schemaFieldSpansForBuild(profile.Body, 0x808017a5, bapwire.ClientBuildOrbis56578)
	if err != nil {
		t.Fatal(err)
	}
	r := newBubbleReader(profile.Body)
	r.Position = fields[5].Start + 1 + 8*64
	if r.u(64) != item.Key || r.err != nil {
		t.Fatal("indexed reference and authoritative equipment key disagree")
	}
	for _, index := range []int{-1, 19, 20} {
		if _, ok := profileItemAtIndex(parent, trial.account, index); ok {
			t.Fatalf("empty or out-of-range reference%d resolved", index)
		}
	}
	for _, mode := range []string{"missing-references", "missing-item", "foreign-item-key", "foreign-item-token", "different-item-kind"} {
		t.Run(mode, func(t *testing.T) {
			changed := parent
			changed.Children = append([]ResourceChild(nil), parent.Children...)
			if mode == "missing-references" {
				var w SchemaBitWriter
				for i, field := range fields {
					if i == 4 {
						w.WriteBit(false)
					} else {
						copySchemaBits(&w, profile.Body, field.Start, field.End)
					}
				}
				changed.Children[1].Body = w.Bytes()
			} else {
				for i := range changed.Children {
					child := &changed.Children[i]
					if child.Token != 0xef38431d || child.Key != item.Key {
						continue
					}
					switch mode {
					case "missing-item":
						child.Body = nil
					case "foreign-item-key":
						child.Key++
					case "foreign-item-token":
						child.Token = 0x91b5e5a9
					case "different-item-kind":
						child.Body = append([]byte(nil), child.Body...)
						field := orbisInvestmentSpans(t, child.Body, 0x80801732)[3]
						writeMSBUintBits(child.Body, field.Start+1, 16, uint64(item.RawKind+1))
					}
				}
			}
			if _, ok := profileItemAtIndex(changed, trial.account, 8); ok {
				t.Fatal("incomplete or foreign public item satisfied the indexed lookup")
			}
		})
	}
}

// Follow the native 0046f7d0 path, which differs from the direct numeric-text
// lookup: class0(first key) -> nonzero +8 -> class1(selected key). A registered
// table or a directly readable class1 row alone cannot satisfy this path.
func previewProfileFromParent(parent ResourceParent, key uint64) (ResourceChild, bool) {
	if parent.Type != ResourceParentProfile {
		return ResourceChild{}, false
	}
	var target uint64
	for _, child := range parent.Children {
		if child.Token != 0x536956f0 || child.Key != key || len(child.Body) == 0 {
			continue
		}
		fields, err := schemaFieldSpans(child.Body, 0x8080191c)
		if err != nil || len(fields) != 3 || !fields[0].Present || !fields[1].Present || fields[2].Present {
			return ResourceChild{}, false
		}
		r := newBubbleReader(child.Body)
		r.Position = fields[0].Start + 1
		if r.u(64) != key {
			return ResourceChild{}, false
		}
		r.Position = fields[1].Start + 1
		target = r.u(64)
		if r.err != nil || target == 0 {
			return ResourceChild{}, false
		}
	}
	for _, child := range parent.Children {
		if target != 0 && child.Token == 0x91b5e5a9 && child.Key == target && len(child.Body) != 0 {
			fields, err := schemaFieldSpansForBuild(child.Body, 0x808017a5, bapwire.ClientBuildOrbis56578)
			if err != nil || len(fields) != 9 || !fields[0].Present {
				return ResourceChild{}, false
			}
			r := newBubbleReader(child.Body)
			r.Position = fields[0].Start + 1
			if r.u(64) != target || r.err != nil {
				return ResourceChild{}, false
			}
			return child, true
		}
	}
	return ResourceChild{}, false
}

func TestPeerProfileSupportsLinkDrivenPreviewLookup(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	done := startProfileSubscription(trial)
	parent := finishProfileBatch(t, trial, nextDetailsBatch(t, trial))
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	profile, ok := previewProfileFromParent(parent, trial.account)
	if !ok || profile.Key == trial.account {
		t.Fatal("normal public page does not satisfy native link-driven lookup")
	}
	for _, mode := range []string{"no-link", "empty-link", "foreign-link", "foreign-link-body-key", "null-target", "foreign-target", "no-profile"} {
		t.Run(mode, func(t *testing.T) {
			changed := parent
			changed.Children = append([]ResourceChild(nil), parent.Children...)
			switch mode {
			case "no-link":
				changed.Children = changed.Children[1:]
			case "empty-link":
				changed.Children[0].Body = nil
			case "foreign-link":
				changed.Children[0].Key++
			case "foreign-link-body-key":
				foreign := trial.account + 1
				changed.Children[0].Body = (bapwire.ResourceProfileLink{Key: &foreign, TargetKey: &profile.Key}).Marshal()
			case "null-target", "foreign-target":
				target := uint64(0)
				if mode == "foreign-target" {
					target = profile.Key + 1
				}
				changed.Children[0].Body = (bapwire.ResourceProfileLink{Key: &trial.account, TargetKey: &target}).Marshal()
			case "no-profile":
				changed.Children[1].Body = nil
			}
			if _, ok := previewProfileFromParent(changed, trial.account); ok {
				t.Fatal("incomplete or foreign page satisfied preview lookup")
			}
		})
	}
}

func TestPeerProfileQueuedOwnerAndSourceChangesRefuseBeforeEncryption(t *testing.T) {
	for _, change := range []string{"current", "generation", "membership", "closed", "selected-character", "equipped-item"} {
		t.Run(change, func(t *testing.T) {
			trial := newPeerDetailsTrial(t)
			done := startProfileSubscription(trial)
			batch := nextDetailsBatch(t, trial)
			switch change {
			case "current":
				trial.room.state.Slots[0].Authority.Current.Index = 16
			case "generation":
				trial.subjectActivity.resourceJoinGeneration++
			case "membership":
				delete(trial.room.members, trial.subject)
			case "closed":
				trial.subject.closed.Store(true)
			case "selected-character":
				if _, err := trial.subject.server.Store.CreateCharacter(trial.ctx, db.CreateCharacterInput{Class: "hunter"}); err != nil {
					t.Fatal(err)
				}
				trial.subject.invalidateCachedCharacter()
			case "equipped-item":
				_, character, err := trial.subject.accountProjectionState(trial.ctx)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := trial.subject.server.Store.GrantItem(trial.ctx, db.GrantItemInput{
					CharacterID: character.ID, RawBAPKind: 0x8e0e, PublicHash: 0x1cba8a98, Bucket: "primary", Container: "equipped", PowerLevel: 1, StackCount: 1,
				}); err != nil {
					t.Fatal(err)
				}
				trial.subject.notePeerDetailsChanged()
			}
			nonce := append([]byte(nil), trial.requester.crypto.txNonce...)
			finishProfileBatch(t, trial, batch)
			if err := <-done; err != nil || batch.messages[0].peerDetailsPublication.written.Load() || !bytes.Equal(nonce, trial.requester.crypto.txNonce) {
				t.Fatal("obsolete public profile encrypted or committed", err)
			}
		})
	}
}

func TestPeerProfileUnavailableTargetAndSharedLifecycleWithdrawal(t *testing.T) {
	for _, unavailable := range []bool{false, true} {
		t.Run(map[bool]string{false: "admitted-then-leave", true: "unreserved"}[unavailable], func(t *testing.T) {
			trial := newPeerDetailsTrial(t)
			if unavailable {
				delete(trial.room.members, trial.subject)
			}
			done := startProfileSubscription(trial)
			parent := finishProfileBatch(t, trial, nextDetailsBatch(t, trial))
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if unavailable {
				if len(parent.Children) != 0 {
					t.Fatal("unadmitted target disclosed a profile")
				}
				return
			}
			retired := make(chan error, 1)
			go func() { retired <- trial.requester.revokePeerDetails(trial.ctx, trial.subject) }()
			withdrawal := finishProfileBatch(t, trial, nextDetailsBatch(t, trial))
			if err := <-retired; err != nil || len(withdrawal.Children) != 0 || withdrawal.Sequence <= parent.Sequence {
				t.Fatal("shared lifetime retirement did not clear the whole profile page", err)
			}
		})
	}
}

func TestPeerProfileNamespaceAndSequenceIndependentFromDetails(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	for _, subscribe := range []func(peerDetailsTrial) <-chan error{startDetailsSubscription, startProfileSubscription} {
		done := subscribe(trial)
		batch := nextDetailsBatch(t, trial)
		if err := finishStoryBatch(trial.requester, batch); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if trial.requester.peerDetails[trial.account] == trial.requester.peerProfiles[trial.account] {
		t.Fatal("profile and details subscription owners were conflated")
	}
	withdrawn := make(chan error, 1)
	go func() {
		withdrawn <- trial.requester.unsubscribePeerDetails(context.Background(), profileRequest(trial.account))
	}()
	finishProfileBatch(t, trial, nextDetailsBatch(t, trial))
	if err := <-withdrawn; err != nil || !trial.requester.peerDetails[trial.account].active.Load() || trial.requester.peerProfiles[trial.account].active.Load() {
		t.Fatal("profile unsubscribe revoked a different namespace", err)
	}
}

func TestPeerProfileQueuedUnsubscribeDuringDatabaseRead(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	done := startProfileSubscription(trial)
	batch := nextDetailsBatch(t, trial)
	sub := batch.messages[0].peerDetailsPublication.subscription
	entered, release := make(chan struct{}), make(chan struct{})
	trial.requester.mu.Lock()
	trial.requester.peerDetailsGuardHook = func() {
		close(entered)
		<-release
	}
	trial.requester.mu.Unlock()
	t.Cleanup(func() {
		trial.requester.mu.Lock()
		trial.requester.peerDetailsGuardHook = nil
		trial.requester.mu.Unlock()
	})
	nonce := append([]byte(nil), trial.requester.crypto.txNonce...)
	written := make(chan error, 1)
	go func() { written <- trial.requester.writeMessages(batch.messages) }()
	select {
	case <-entered:
	case <-trial.ctx.Done():
		t.Fatal("writer did not enter peer profile guard")
	}
	unsubscribed := make(chan error, 1)
	go func() {
		unsubscribed <- trial.requester.unsubscribePeerDetails(trial.ctx, profileRequest(trial.account))
	}()
	waitDetailsCondition(t, trial.ctx, func() bool { return !sub.active.Load() })
	close(release)
	if err := <-written; err != nil || batch.messages[0].peerDetailsPublication.written.Load() || !bytes.Equal(nonce, trial.requester.crypto.txNonce) {
		t.Fatal("unsubscribe during guard committed obsolete profile", err)
	}
	batch.done <- nil
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	trial.requester.mu.Lock()
	trial.requester.peerDetailsGuardHook = nil
	trial.requester.mu.Unlock()
	withdrawal := finishProfileBatch(t, trial, nextDetailsBatch(t, trial))
	if err := <-unsubscribed; err != nil || len(withdrawal.Children) != 0 {
		t.Fatal("profile unsubscribe did not withdraw the page", err)
	}
}

func TestPeerProfileRefreshReplacesEquippedRowsAndDeduplicates(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	done := startProfileSubscription(trial)
	first := finishProfileBatch(t, trial, nextDetailsBatch(t, trial))
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	_, character, err := trial.subject.accountProjectionState(trial.ctx)
	if err != nil {
		t.Fatal(err)
	}
	item, err := trial.subject.server.Store.GrantItem(trial.ctx, db.GrantItemInput{
		CharacterID: character.ID, RawBAPKind: 0x8e0e, PublicHash: 0x1cba8a98, Bucket: "primary", Container: "equipped", PowerLevel: 1, StackCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	updated := make(chan error, 1)
	go func() { updated <- trial.subject.refreshPeerProfiles(trial.ctx) }()
	second := finishProfileBatch(t, trial, nextDetailsBatch(t, trial))
	if err := <-updated; err != nil || second.Sequence <= first.Sequence {
		t.Fatal("profile equipment refresh", err)
	}
	key, _ := parseHexUint64(item.RuntimeKeyHex)
	found := false
	for _, child := range second.Children[1:] {
		found = found || child.Key == key
	}
	if !found {
		t.Fatal("new equipped row missing from refreshed page")
	}
	if err := trial.subject.refreshPeerProfiles(trial.ctx); err != nil || len(trial.requester.outbound) != 0 {
		t.Fatal("unchanged public source was republished", err)
	}
}
