package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

type peerDetailsTrial struct {
	ctx                context.Context
	requester, subject *Session
	room               *towerInstance
	requesterActivity  *Session
	subjectActivity    *Session
	account            uint64
}

func newPeerDetailsTrial(t *testing.T) peerDetailsTrial {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	t.Cleanup(cancel)
	r := NewRegistry()
	requester := newPeerPublicationSession(t, r, nil, "details-requester")
	subject := newPeerPublicationSession(t, r, nil, "details-subject")
	for _, main := range []*Session{requester, subject} {
		main.server.SharedTower = true
		main.localOnlineName = main.id
		main.outbound = make(chan outboundBatch, 32)
		main.conn = &storyPartialWriteConn{}
		main.connIndex = -1
		main.cryptoReady = true
		main.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	}
	a := &towerInstance{host: subject, members: map[*Session]bool{requester: true, subject: true}, streams: map[*Session]int{}}
	r.towers = []*towerInstance{a}
	activities := make([]*Session, 2)
	for slot, main := range []*Session{subject, requester} {
		activity := &Session{id: main.id + "-activity", role: "activity", server: main.server,
			sharedTower: a, sharedTowerMain: main, resourceJoinGeneration: uint64(slot + 11)}
		activities[slot] = activity
		main.sharedTower, main.sharedTowerMain = a, main
		a.streams[activity] = slot
		a.state.Slots[slot].Identity = bytes.Repeat([]byte{byte(slot + 1)}, 40)
		a.state.Slots[slot].Authority = &worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: 24}}}
		r.register(activity)
	}
	a.world = activities[0]
	_, _, key, _, ok := subject.detailsAccount(ctx)
	if !ok {
		t.Fatal("fixture subject identity unavailable")
	}
	return peerDetailsTrial{ctx: ctx, requester: requester, subject: subject, room: a,
		requesterActivity: activities[1], subjectActivity: activities[0], account: key}
}

func detailsRequest(key uint64) []byte {
	return (ResourceSubscriptionRequest{ParentKind: byte(ResourceParentDetails), ParentKey: key}).Marshal()
}

func startDetailsSubscription(trial peerDetailsTrial) <-chan error {
	done := make(chan error, 1)
	go func() {
		done <- trial.requester.handleBootstrapResourceGate(trial.ctx, Plaintext{Context: 61, Payload: detailsRequest(trial.account)})
	}()
	return done
}

func nextDetailsBatch(t *testing.T, trial peerDetailsTrial) outboundBatch {
	t.Helper()
	for {
		batch := nextStoryBatch(t, trial.ctx, trial.requester)
		if len(batch.messages) == 1 && batch.messages[0].peerDetailsPublication != nil {
			return batch
		}
		err := trial.requester.writeMessages(batch.messages)
		if batch.done != nil {
			batch.done <- err
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

func finishDetailsBatch(t *testing.T, trial peerDetailsTrial, batch outboundBatch) ResourceParent {
	t.Helper()
	list, err := ParseResourceListPayload(batch.messages[0].payload)
	if err != nil || len(list.Parents) != 1 || list.Parents[0].Type != ResourceParentDetails {
		t.Fatal("details envelope", list, err)
	}
	if err := finishStoryBatch(trial.requester, batch); err != nil {
		t.Fatal(err)
	}
	return list.Parents[0]
}

func detailsName(t *testing.T, parent ResourceParent) string {
	t.Helper()
	if len(parent.Children) < 2 || len(parent.Children) > 3 || parent.Children[0].Token != BAP7BTokenDetailsLink || parent.Children[len(parent.Children)-1].Token != BAP7BTokenPlayerDetails {
		t.Fatal("unexpected details children", parent.Children)
	}
	link, err := schemaFieldSpans(parent.Children[0].Body, 0x808018dc)
	if err != nil || len(link) != 2 {
		t.Fatal("link schema", link, err)
	}
	if link[1].Value == 0 {
		if len(parent.Children[len(parent.Children)-1].Body) != 0 {
			t.Fatal("withdrawal carried a roster")
		}
		return ""
	}
	details := parent.Children[len(parent.Children)-1]
	if link[1].Value != details.Key || details.Key == parent.Key {
		t.Fatal("details target must match the distinct compact character row")
	}
	body := details.Body
	fields, err := schemaFieldSpans(body, 0x8080188a)
	if err != nil || len(fields) != 2 || !fields[1].Present {
		t.Fatal("details schema", fields, err)
	}
	if !fields[0].Present || fields[0].Value != details.Key {
		t.Fatal("details leading key does not match its character row")
	}
	r := newBubbleReader(body)
	r.Position = fields[1].Start + 1
	if !r.bit() {
		t.Fatal("missing member array")
	}
	if !r.bit() {
		t.Fatal("missing authoritative member key")
	}
	if r.u(64) != parent.Key || !r.bit() {
		t.Fatal("missing authoritative self row")
	}
	r.u(16) // current emblem; independently biased by the existing member codec
	if !r.bit() {
		t.Fatal("missing member name")
	}
	var units []uint16
	for range 17 {
		units = append(units, uint16(r.u(16))^0x8000)
	}
	if r.bit() {
		t.Fatal("private member flags were forwarded")
	}
	for range 19 {
		for range 4 {
			if r.bit() {
				t.Fatal("unowned member was forwarded")
			}
		}
	}
	for range 5 {
		if r.bit() {
			t.Fatal("unrelated private roster scalar was forwarded")
		}
	}
	if r.bit() {
		r.u(8) // aggregate player count
	}
	if r.err != nil || r.Position != fields[1].End {
		t.Fatal("roster schema extent", r.Position, fields[1].End, r.err)
	}
	for i, unit := range units {
		if unit == 0 {
			units = units[:i]
			break
		}
	}
	return string(utf16.Decode(units))
}

func waitDetailsCondition(t *testing.T, ctx context.Context, condition func() bool) {
	t.Helper()
	for !condition() {
		select {
		case <-ctx.Done():
			t.Fatal("details condition timed out")
		case <-time.After(time.Millisecond):
		}
	}
}

func TestPeerDetailsAuthorizedHandlerAndMinimizedProjection(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	secret := uint64(0xdeadbeef)
	flags := uint8(15)
	trial.subject.participationRoster = bapwire.ParticipationRoster{Unknown3C0: &secret, Members: new([20]bapwire.ParticipationMember)}
	trial.subject.participationRoster.Members[0] = bapwire.ParticipationMember{AccountKey: &trial.account, Unknown2C: &flags}
	foreignKey := trial.account + 99
	foreignName := participationDisplayName("untrusted-member")
	trial.subject.participationRoster.Members[7] = bapwire.ParticipationMember{AccountKey: &foreignKey, DisplayName: &foreignName, Unknown2C: &flags}
	done := startDetailsSubscription(trial)
	parent := finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))
	if err := <-done; err != nil || detailsName(t, parent) != "details-subject" {
		t.Fatal("normal C0c6 did not publish the owned name", err)
	}
	if len(trial.requester.publicResources) != 0 {
		t.Fatal("remote details contaminated own public resource cache")
	}
}

func TestPeerDetailsTargetMatchesCompactCharacterLookup(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	done := startDetailsSubscription(trial)
	parent := finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))
	if err := <-done; err != nil || detailsName(t, parent) != "details-subject" {
		t.Fatal("details publication", err)
	}
	_, character, err := trial.subject.accountProjectionState(trial.ctx)
	if err != nil {
		t.Fatal(err)
	}
	resources, err := BuildCharacterSessionResources(trial.ctx, trial.subject.server.Store, character.ID, CharacterSessionState{ActivityIndex: 1})
	if err != nil {
		t.Fatal(err)
	}
	link, err := schemaFieldSpans(parent.Children[0].Body, 0x808018dc)
	if err != nil {
		t.Fatal(err)
	}
	var compact *ResourceChild
	for _, candidate := range resources.Parents {
		if candidate.Type != ResourceParentCompactActivity || candidate.Key != parent.Key {
			continue
		}
		for _, child := range candidate.Children {
			if child.Token == BAP7BTokenCompactActivity {
				copy := child
				compact = &copy
			}
		}
	}
	if compact == nil || compact.Key == parent.Key || link[1].Value != compact.Key || parent.Children[1].Key != compact.Key {
		t.Fatal("resource6 target does not resolve the ordinary resource2 compact character row")
	}
	fields, err := schemaFieldSpans(compact.Body, 0x80801810)
	if err != nil || !fields[0].Present || fields[0].Value != compact.Key || !fields[1].Present || fields[1].Value != 0x8001 {
		t.Fatal("independent compact key/activity fields", fields, err)
	}
}

func TestPeerDetailsUnavailableAndForeignTargets(t *testing.T) {
	for _, kind := range []string{"unavailable", "not-admitted", "retired-room", "unbound"} {
		t.Run(kind, func(t *testing.T) {
			trial := newPeerDetailsTrial(t)
			switch kind {
			case "unavailable":
				trial.account++
			case "not-admitted":
				delete(trial.room.members, trial.subject)
			case "retired-room":
				trial.room.retired = true
			case "unbound":
				trial.subject.authenticatedAccountID = ""
			}
			done := startDetailsSubscription(trial)
			parent := finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))
			if err := <-done; err != nil || detailsName(t, parent) != "" {
				t.Fatal("unauthorized query exposed details", err)
			}
		})
	}
}

func TestPeerDetailsQueuedUnsubscribeDuringGuardRead(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	done := startDetailsSubscription(trial)
	queued := nextDetailsBatch(t, trial)
	sub := queued.messages[0].peerDetailsPublication.subscription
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
	before := append([]byte(nil), trial.requester.crypto.txNonce...)
	written := make(chan error, 1)
	go func() { written <- trial.requester.writeMessages(queued.messages) }()
	select {
	case <-entered:
	case <-trial.ctx.Done():
		t.Fatal("writer did not enter peer details guard")
	}
	unsubscribed := make(chan error, 1)
	go func() {
		unsubscribed <- trial.requester.unsubscribePeerDetails(trial.ctx, detailsRequest(trial.account))
	}()
	waitDetailsCondition(t, trial.ctx, func() bool { return !sub.active.Load() })
	close(release)
	if err := <-written; err != nil {
		t.Fatal("ordinary stale observation became a transport failure", err)
	}
	if queued.messages[0].peerDetailsPublication.written.Load() || !bytes.Equal(before, trial.requester.crypto.txNonce) {
		t.Fatal("revoked queued observation encrypted or committed")
	}
	queued.done <- nil
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	trial.requester.mu.Lock()
	trial.requester.peerDetailsGuardHook = nil
	trial.requester.mu.Unlock()
	withdrawal := nextDetailsBatch(t, trial)
	if detailsName(t, finishDetailsBatch(t, trial, withdrawal)) != "" {
		t.Fatal("unsubscribe did not withdraw")
	}
	if err := <-unsubscribed; err != nil {
		t.Fatal(err)
	}
}

func TestPeerDetailsSourceUpdateAfterInitialSnapshot(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	done := startDetailsSubscription(trial)
	queued := nextDetailsBatch(t, trial)
	trial.subject.mu.Lock()
	trial.subject.localOnlineName = "updated-name"
	trial.subject.mu.Unlock()
	updated := make(chan error, 1)
	go func() { updated <- trial.subject.observeFireteamTarget(trial.ctx, []byte{0}) }()
	finishDetailsBatch(t, trial, queued)
	if queued.messages[0].peerDetailsPublication.written.Load() {
		t.Fatal("stale initial source snapshot committed")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	parent := finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))
	if detailsName(t, parent) != "updated-name" {
		t.Fatal("source update was lost behind initial subscription")
	}
	if err := <-updated; err != nil {
		t.Fatal(err)
	}
}

func TestPeerDetailsQueuedC01f8SelectionAndWithdrawal(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	_, before, err := trial.subject.accountProjectionState(trial.ctx)
	if err != nil {
		t.Fatal(err)
	}
	character, err := trial.subject.server.Store.CreateCharacter(trial.ctx, db.CreateCharacterInput{Class: "hunter"})
	if err != nil {
		t.Fatal(err)
	}
	// CreateCharacter selects its new character. Restore only this offline
	// fixture's original selection before exercising the real C01f8 handler.
	if err := trial.subject.server.Store.SelectCharacter(trial.ctx, before.ID); err != nil || before.ID == character.Character.ID {
		t.Fatal("fixture must start on a distinct selected character", err)
	}
	done := startDetailsSubscription(trial)
	queued := nextDetailsBatch(t, trial)
	key, err := parseHexUint64(character.Character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	payload := binary.BigEndian.AppendUint16(nil, GeneratedTokenSelectCharacter)
	payload = binary.BigEndian.AppendUint64(payload, key)
	payload = append(payload, 0)
	selected := make(chan error, 1)
	go func() { selected <- trial.subject.handleGenerated(trial.ctx, Plaintext{Context: 71, Payload: payload}) }()
	waitDetailsCondition(t, trial.ctx, func() bool {
		_, current, err := trial.subject.accountProjectionState(trial.ctx)
		return err == nil && current.ID == character.Character.ID
	})
	finishDetailsBatch(t, trial, queued)
	if queued.messages[0].peerDetailsPublication.written.Load() {
		t.Fatal("old character details survived direct C01f8 without a generation increment")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	withdrawal := finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))
	oldKey, err := parseHexUint64(before.RuntimeKeyHex)
	if err != nil || withdrawal.Children[1].Key != oldKey || detailsName(t, withdrawal) != "" {
		t.Fatal("selection did not withdraw old details")
	}
	// Remaining ordinary inventory/status output belongs to the subject's queue.
	if err := <-selected; err != nil {
		t.Fatal(err)
	}
	replaced := startDetailsSubscription(trial)
	replacement := finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))
	if err := <-replaced; err != nil {
		t.Fatal(err)
	}
	if len(replacement.Children) != 3 || replacement.Children[1].Key != oldKey || len(replacement.Children[1].Body) != 0 || replacement.Children[2].Key != key {
		t.Fatal("new character details did not retire the old child key")
	}
	if detailsName(t, replacement) == "" {
		t.Fatal("new character details unavailable")
	}
}

func TestPeerDetailsOrdinaryLeaveAndSourceClosure(t *testing.T) {
	for _, event := range []string{"leave", "cleared-current-leave", "closed-activity-leave", "close"} {
		t.Run(event, func(t *testing.T) {
			trial := newPeerDetailsTrial(t)
			done := startDetailsSubscription(trial)
			first := finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			retired := make(chan struct{})
			go func() {
				if event != "close" {
					if event == "cleared-current-leave" {
						trial.room.mu.Lock()
						trial.room.state.Slots[1].Authority.Current.Index = -1
						trial.room.mu.Unlock()
					}
					if event == "closed-activity-leave" {
						trial.requesterActivity.closed.Store(true)
					}
					trial.requesterActivity.leaveSharedTower()
				} else {
					trial.subject.closed.Store(true)
					trial.subject.revokeOwnedPeerDetails(trial.ctx)
				}
				close(retired)
			}()
			last := finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))
			if detailsName(t, last) != "" || last.Sequence <= first.Sequence {
				t.Fatal("retirement did not monotonically withdraw the page")
			}
			<-retired
			if err := trial.requester.refreshPeerDetails(trial.ctx, trial.subject); err != nil {
				t.Fatal(err)
			}
			if len(trial.requester.outbound) != 0 {
				t.Fatal("retired subscription resurrected")
			}
		})
	}
}

func TestPeerDetailsQueuedRoomRetirement(t *testing.T) {
	for _, event := range []string{"ordinary-leave", "new-admission-generation"} {
		t.Run(event, func(t *testing.T) {
			trial := newPeerDetailsTrial(t)
			done := startDetailsSubscription(trial)
			queued := nextDetailsBatch(t, trial)
			sub := queued.messages[0].peerDetailsPublication.subscription
			retired := make(chan error, 1)
			if event == "ordinary-leave" {
				go func() { trial.requesterActivity.leaveSharedTower(); retired <- nil }()
				waitDetailsCondition(t, trial.ctx, func() bool { return !sub.active.Load() })
			} else {
				trial.subjectActivity.mu.Lock()
				trial.subjectActivity.resourceJoinGeneration++
				trial.subjectActivity.mu.Unlock()
				go func() { retired <- trial.requester.refreshPeerDetails(trial.ctx, trial.subject) }()
			}
			before := append([]byte(nil), trial.requester.crypto.txNonce...)
			finishDetailsBatch(t, trial, queued)
			if queued.messages[0].peerDetailsPublication.written.Load() || !bytes.Equal(before, trial.requester.crypto.txNonce) {
				t.Fatal("queued old room/admission observation encrypted")
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if detailsName(t, finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))) != "" {
				t.Fatal("room retirement did not withdraw")
			}
			if err := <-retired; err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPeerDetailsC16NonceRotationThenOrdinaryLeave(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	done := startDetailsSubscription(trial)
	first := nextDetailsBatch(t, trial)
	finishDetailsBatch(t, trial, first)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	identity, err := ParseSelectedAccountJoinIdentity(trial.room.state.Slots[1].Identity)
	if err != nil {
		t.Fatal(err)
	}
	trial.requesterActivity.resourceJoin = &SelectedAccountJoin{Identity: identity}
	for _, activity := range []*Session{trial.requesterActivity, trial.subjectActivity} {
		activity.outbound = make(chan outboundBatch, 32)
		activity.conn = &storyPartialWriteConn{}
		activity.connIndex = -1
		activity.cryptoReady = true
		activity.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	}
	identity.ConnectionIdentity++
	updated := make(chan error, 1)
	go func() {
		request := NewSelectedAccountRequest(trial.requesterActivity.serviceToken, SAClientIdentityUpdate, identity.Marshal(), 0)
		handled, err := trial.requesterActivity.handleSharedTower(trial.ctx, request, 0, 91)
		if !handled && err == nil {
			err = errors.New("normal C16 was not handled")
		}
		updated <- err
	}()
	updating := true
	for updating {
		select {
		case batch := <-trial.requesterActivity.outbound:
			if err := finishStoryBatch(trial.requesterActivity, batch); err != nil {
				t.Fatal(err)
			}
		case batch := <-trial.subjectActivity.outbound:
			if err := finishStoryBatch(trial.subjectActivity, batch); err != nil {
				t.Fatal(err)
			}
		case err := <-updated:
			if err != nil {
				t.Fatal(err)
			}
			updating = false
		case <-trial.ctx.Done():
			t.Fatal("normal C16 did not complete")
		}
	}
	if !bytes.Equal(trial.room.state.Slots[1].Identity, identity.Marshal()) {
		t.Fatal("C16 did not publish the new connection nonce")
	}
	if err := trial.requester.refreshPeerDetails(trial.ctx, trial.subject); err != nil {
		t.Fatal(err)
	}
	if !first.messages[0].peerDetailsPublication.subscription.active.Load() || len(trial.requester.outbound) != 0 {
		t.Fatal("legitimate nonce rotation expired the admitted details subscription")
	}
	left := make(chan struct{})
	go func() { trial.requesterActivity.leaveSharedTower(); close(left) }()
	if detailsName(t, finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))) != "" {
		t.Fatal("leave after C16 failed to withdraw details")
	}
	<-left
}

func TestPeerDetailsDelayedDeparturePreservesFreshAdmission(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	done := startDetailsSubscription(trial)
	finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	r := trial.requester.server.Registry
	r.towerMu.Lock()
	trial.room.mu.Lock()
	oldMember, ok := detailsRoomMember(trial.room, trial.requester)
	trial.room.mu.Unlock()
	oldMember.activity.mu.Lock()
	oldMember.generation = oldMember.activity.resourceJoinGeneration
	oldMember.activity.mu.Unlock()
	r.towerMu.Unlock()
	if !ok {
		t.Fatal("old admitted binding missing")
	}
	left := make(chan struct{})
	go func() { trial.requesterActivity.leaveSharedTower(); close(left) }()
	if detailsName(t, finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))) != "" {
		t.Fatal("ordinary departure did not withdraw the old binding")
	}
	<-left
	// Reenter through the ordinary Director admission path, then provide the
	// fixture's loaded Current24 for a distinct activity stream in that room.
	trial.subject.sharedTowerPeer = make([]byte, 60)
	trial.subject.sharedTowerName = "details-host"
	// The fixture already supplies loaded Current24; public discovery also
	// requires the host's completed initial global/world publication.
	trial.room.bootstrapReady = true
	trial.room.scoreboard = &ActivityScoreboard{}
	trial.requester.sharedTowerSelected = true
	trial.requester.towerDirector(DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerReservation})
	next := &Session{id: "details-fresh-activity", role: "activity", server: trial.requester.server,
		remote: trial.requester.remote, authenticatedAccountID: trial.requester.authenticatedAccountID, resourceJoinGeneration: 27}
	r.register(next)
	next.bindTowerStream()
	r.towerMu.Lock()
	trial.room.mu.Lock()
	trial.room.streams[next] = oldMember.slot
	trial.room.state.Slots[oldMember.slot].Identity = bytes.Repeat([]byte{3}, 40)
	trial.room.state.Slots[oldMember.slot].Authority = &worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: 24}}}
	admitted := trial.room.members[trial.requester] && next.sharedTower == trial.room
	trial.room.mu.Unlock()
	r.towerMu.Unlock()
	if !admitted {
		t.Fatal("ordinary fresh admission failed")
	}
	done = startDetailsSubscription(trial)
	fresh := nextDetailsBatch(t, trial)
	finishDetailsBatch(t, trial, fresh)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	// Replay the old callback after installing the fresh loaded-admission fixture.
	// Its captured room member must not match the successor's activity binding.
	retired := make(chan struct{})
	go func() {
		trial.requester.revokeTowerPeerDetails(trial.ctx, trial.room, []peerDetailsMember{oldMember})
		close(retired)
	}()
	select {
	case <-retired:
	case batch := <-trial.requester.outbound:
		finishDetailsBatch(t, trial, batch)
		<-retired
		t.Fatal("delayed departure withdrew the fresh admission")
	case <-trial.ctx.Done():
		t.Fatal("delayed departure did not finish")
	}
	if !fresh.messages[0].peerDetailsPublication.subscription.active.Load() || len(trial.requester.outbound) != 0 {
		t.Fatal("fresh admission was revoked")
	}
}

func TestPeerDetailsDelayedSelectionPreservesNewCharacter(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	old := trial.subject.detailsCharacterLifetime(trial.ctx)
	character, err := trial.subject.server.Store.CreateCharacter(trial.ctx, db.CreateCharacterInput{Class: "hunter"})
	if err != nil {
		t.Fatal(err)
	}
	if err := trial.subject.server.Store.SelectCharacter(trial.ctx, old.character); err != nil {
		t.Fatal(err)
	}
	key, err := parseHexUint64(character.Character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	payload := binary.BigEndian.AppendUint16(nil, GeneratedTokenSelectCharacter)
	payload = binary.BigEndian.AppendUint64(payload, key)
	payload = append(payload, 0)
	if err := trial.subject.handleGenerated(trial.ctx, Plaintext{Context: 71, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	done := startDetailsSubscription(trial)
	fresh := nextDetailsBatch(t, trial)
	finishDetailsBatch(t, trial, fresh)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	retired := make(chan struct{})
	go func() { trial.subject.revokeCharacterPeerDetails(trial.ctx, old); close(retired) }()
	select {
	case <-retired:
	case batch := <-trial.requester.outbound:
		finishDetailsBatch(t, trial, batch)
		<-retired
		t.Fatal("delayed selection withdrew the new character")
	case <-trial.ctx.Done():
		t.Fatal("delayed selection did not finish")
	}
	// A repeated C01f8 for the unchanged character/generation also preserves it.
	if err := trial.subject.handleGenerated(trial.ctx, Plaintext{Context: 72, Payload: payload}); err != nil {
		t.Fatal(err)
	}
	if !fresh.messages[0].peerDetailsPublication.subscription.active.Load() || len(trial.requester.outbound) != 0 {
		t.Fatal("unchanged selection revoked current details")
	}
}

func TestPeerDetailsBoundIncludesUnavailableQueriesAndChurn(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	for i := range maxPeerDetailsIdentities + 12 {
		key := uint64(0xf000000000000000) + uint64(i)
		done := make(chan error, 1)
		go func() { _, err := trial.requester.subscribePeerDetails(trial.ctx, detailsRequest(key)); done <- err }()
		if i < maxPeerDetailsIdentities {
			if detailsName(t, finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))) != "" {
				t.Fatal("unavailable query exposed a row")
			}
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if len(trial.requester.peerDetails) != maxPeerDetailsIdentities || len(trial.requester.resourceSequences) != maxPeerDetailsIdentities {
		t.Fatal("retained resource6 identity/sequence state exceeded cap")
	}
}

func TestPeerDetailsObsoleteWithdrawalCannotClearReplacement(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	done := startDetailsSubscription(trial)
	firstBatch := nextDetailsBatch(t, trial)
	old := firstBatch.messages[0].peerDetailsPublication.subscription
	first := finishDetailsBatch(t, trial, firstBatch)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	done = startDetailsSubscription(trial)
	replacementBatch := nextDetailsBatch(t, trial)
	replacement := finishDetailsBatch(t, trial, replacementBatch)
	if err := <-done; err != nil || replacement.Sequence <= first.Sequence {
		t.Fatal("replacement lost sequence history", err)
	}
	before := append([]byte(nil), trial.requester.crypto.txNonce...)
	cleared := make(chan error, 1)
	go func() {
		trial.requester.peerSendMu.Lock()
		defer trial.requester.peerSendMu.Unlock()
		_, err := trial.requester.sendPeerDetails(trial.ctx, old, nil)
		cleared <- err
	}()
	obsolete := nextDetailsBatch(t, trial)
	finishDetailsBatch(t, trial, obsolete)
	if err := <-cleared; err != nil {
		t.Fatal(err)
	}
	if obsolete.messages[0].peerDetailsPublication.written.Load() || !bytes.Equal(before, trial.requester.crypto.txNonce) {
		t.Fatal("old withdrawal encrypted or cleared a replacement")
	}
	if !replacementBatch.messages[0].peerDetailsPublication.subscription.active.Load() {
		t.Fatal("old withdrawal revoked the new owner")
	}
}

func TestPeerDetailsRecipientFailureDoesNotFailSource(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	done := startDetailsSubscription(trial)
	finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	trial.requester.conn.(*storyPartialWriteConn).fail = true
	trial.subject.mu.Lock()
	trial.subject.localOnlineName = "new-source-name"
	trial.subject.mu.Unlock()
	updated := make(chan error, 1)
	go func() { updated <- trial.subject.observeFireteamTarget(trial.ctx, []byte{0}) }()
	failed := nextDetailsBatch(t, trial)
	err := trial.requester.writeMessages(failed.messages)
	failed.done <- err
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("fixture did not fail actual recipient transport", err)
	}
	if err := <-updated; err != nil || trial.subject.closed.Load() || failed.messages[0].peerDetailsPublication.written.Load() {
		t.Fatal("recipient failure affected source or committed its receipt", err)
	}
}

func TestPeerDetailsRejectsUnboundRequester(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	trial.requester.authenticatedAccountID = ""
	if handled, err := trial.requester.subscribePeerDetails(trial.ctx, detailsRequest(trial.account)); !handled || err != nil {
		t.Fatal(handled, err)
	}
	if len(trial.requester.outbound) != 0 || len(trial.requester.peerDetails) != 0 {
		t.Fatal("unbound caller acquired a details page")
	}
}

func TestPeerDetailsExplicitBindingAndLegacyMetricsIdentity(t *testing.T) {
	for _, name := range []string{"legacy-metrics-only", "binding-mismatch", "explicit-local-binding"} {
		t.Run(name, func(t *testing.T) {
			trial := newPeerDetailsTrial(t)
			main := trial.requester
			account := main.authenticatedAccountID
			main.server.RequireAuthentication = false
			main.authenticatedAccountID, main.metricsAccountID = "", account
			main.remote = "192.0.2.10:1000"
			if name == "explicit-local-binding" {
				main.server.LocalAccountBindings = map[string]string{"192.0.2.10": account}
			} else if name == "binding-mismatch" {
				main.server.LocalAccountBindings = map[string]string{"192.0.2.10": "another-account"}
			}
			if name != "explicit-local-binding" {
				if handled, err := main.subscribePeerDetails(trial.ctx, detailsRequest(trial.account)); !handled || err != nil || len(main.outbound) != 0 {
					t.Fatal("metrics identity authorized resource6", handled, err)
				}
				return
			}
			done := startDetailsSubscription(trial)
			parent := finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))
			if err := <-done; err != nil || detailsName(t, parent) != "details-subject" {
				t.Fatal("explicit local binding was not admitted", err)
			}
		})
	}
}

func TestPeerDetailsMalformedBoundIdentity(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	if _, err := trial.subject.server.Store.DB().ExecContext(trial.ctx,
		"UPDATE accounts SET parent_key_hex = ? WHERE id = ?", "not-a-runtime-key", trial.subject.authenticatedAccountID); err != nil {
		t.Fatal(err)
	}
	done := startDetailsSubscription(trial)
	parent := finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))
	if err := <-done; err != nil || detailsName(t, parent) != "" {
		t.Fatal("malformed source identity exposed a member name", err)
	}
}

// An orbiting observer may already have the other character's compact page
// when the subject lands. The card resolves activity through resource6, but
// that lookup must not grant the same-room roster or equipment view.
func TestRemoteActivityCardFollowsAdmittedCharacter(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	observer, subject, primary := trial.requester, trial.subject, trial.subjectActivity
	observer.sharedTower = nil
	subject.participationRoster.Unknown3D9 = resourcePointer(int8(1))
	_, character, err := subject.accountProjectionState(trial.ctx)
	if err != nil {
		t.Fatal(err)
	}
	key, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	rk := publicResourceKey{ResourceParentCompactActivity, trial.account}
	observer.resourceSequences = map[publicResourceKey]uint32{rk: 1}
	observer.publicPeerSubscriptions = map[publicResourceKey]compactSubscription{rk: {characterKey: key, activityIndex: -1}}
	_, err = subject.resourceActivity.selectActivity(towerActivity)
	if err != nil {
		t.Fatal(err)
	}
	gen := subject.resourceActivity.Generation
	const token = 124
	subject.resourceActivity.admit(gen, token, 1)
	lease := activityServiceLease{Session: primary, Role: SelectedAccountPrimaryStream, Generation: gen}
	binary.BigEndian.PutUint64(lease.Token[:], token)
	subject.activityServiceLeases = map[string]activityServiceLease{primary.id: lease}
	primary.resourceJoinGeneration = gen
	primary.resourceJoin = &SelectedAccountJoin{ServiceToken: token}

	done := startDetailsSubscription(trial)
	batch := nextStoryBatch(t, trial.ctx, observer)
	for batch.messages[0].msgID != MsgResourceList {
		if err := observer.writeMessages(batch.messages); err != nil {
			t.Fatal(err)
		}
		if batch.done != nil {
			batch.done <- nil
		}
		batch = nextStoryBatch(t, trial.ctx, observer)
	}
	checkIndex := func(batch outboundBatch, want int16) {
		t.Helper()
		page, err := ParseResourceListPayload(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		parent := page.Parents[0]
		if parent.Type != rk.Type || parent.Key != rk.Account || len(parent.Children) != 1 || parent.Children[0].Key != key {
			t.Fatalf("wrong compact page: %+v", parent)
		}
		fields, err := schemaFieldSpans(parent.Children[0].Body, 0x80801810)
		if err != nil || !fields[1].Present || int16(uint16(fields[1].Value)^0x8000) != want {
			t.Fatalf("missing activity index %d: %v", want, err)
		}
		if err := observer.writeMessages(batch.messages); err != nil {
			t.Fatal(err)
		}
	}
	checkIndex(batch, 1)
	parent := finishDetailsBatch(t, trial, nextDetailsBatch(t, trial))
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	link, err := schemaFieldSpans(parent.Children[0].Body, 0x808018dc)
	if err != nil || link[1].Value != key {
		t.Fatal("details did not resolve the compact character", err)
	}
	if len(parent.Children) != 2 || parent.Children[1].Key != key {
		t.Fatal("missing remote activity count")
	}
	fields, err := schemaFieldSpans(parent.Children[1].Body, 0x8080188a)
	if err != nil || !fields[1].Present {
		t.Fatal("missing remote details", err)
	}
	r := newBubbleReader(parent.Children[1].Body)
	r.Position = fields[1].Start + 1
	if r.u(7) != 1 || r.u(8) != 0x81 || r.Position != fields[1].End || r.err != nil {
		t.Fatal("remote details must contain only the reported one-player count")
	}
	if _, ok := capturePeerDetailsScope(trial.ctx, observer, subject, trial.account, ResourceParentProfile); ok {
		t.Fatal("compact visibility granted equipment inspection")
	}

	// A normal leave clears the joined stream but retains the director selection.
	primary.resourceJoin = nil
	if err := subject.observeFireteamTarget(trial.ctx, []byte{0}); err != nil {
		t.Fatal(err)
	}
	checkIndex(nextStoryBatch(t, trial.ctx, observer), -1)
}
