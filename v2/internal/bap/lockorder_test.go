package bap

import (
	"context"
	"testing"
	"time"
)

func TestLockOrderValidHierarchyAndHandOverHand(t *testing.T) {
	var reg Registry
	var act activityInstance
	var grp missionGroup
	var sess Session

	// Full Tier 1 -> Tier 2 -> Tier 3 -> Tier 4 acquisition.
	reg.missionMu.Lock()
	sess.resourcePublishMu.Lock()
	act.mu.Lock()
	grp.mu.Lock()
	sess.mu.Lock()
	act.metaMu.RLock()
	reg.mu.RLock()
	sess.outboundMu.RLock()

	//lint:ignore SA2001 the test exercises lock-order tracking, not protected state.
	sess.outboundMu.RUnlock()
	reg.mu.RUnlock()
	act.metaMu.RUnlock()
	sess.mu.Unlock()
	grp.mu.Unlock()
	act.mu.Unlock()
	sess.resourcePublishMu.Unlock()
	reg.missionMu.Unlock()

	// Non-LIFO hand-over-hand unlock must leave the stack clean.
	sess.resourcePublishMu.Lock()
	act.mu.Lock()
	sess.resourcePublishMu.Unlock()
	grp.mu.Lock()
	act.mu.Unlock()
	grp.mu.Unlock()

	// Deterministic same-rank ordering via LockOrdered.
	var s1, s2 Session
	s1.id, s2.id = "sess-a", "sess-b"
	s1.role, s2.role = "main", "main"
	k1, k2 := sessionLockOrderKey(&s1), sessionLockOrderKey(&s2)
	if k1 >= k2 {
		t.Fatalf("expected %q < %q", k1, k2)
	}
	s1.resourcePublishMu.LockOrdered(k1)
	s2.resourcePublishMu.LockOrdered(k2)
	s2.resourcePublishMu.Unlock()
	s1.resourcePublishMu.Unlock()
}

func TestRegistryAccountKeyIndexSkipsUnrelatedMains(t *testing.T) {
	r := NewRegistry()
	s1 := &Session{id: "main-1", role: "main"}
	s2 := &Session{id: "main-2", role: "main"}
	s3 := &Session{id: "main-unindexed", role: "main"}
	r.register(s1)
	r.register(s2)
	r.register(s3)

	r.indexMainAccountKey(s1, 0x1111)
	r.indexMainAccountKey(s2, 0x2222)

	candidates := r.candidateMainsForAccountKey(0x1111)
	seen := make(map[*Session]bool, len(candidates))
	for _, c := range candidates {
		seen[c] = true
	}
	if !seen[s1] {
		t.Fatal("indexed target session missing from candidateMainsForAccountKey")
	}
	if seen[s2] {
		t.Fatal("unrelated indexed session should not be returned")
	}
	if !seen[s3] {
		t.Fatal("unindexed fallback session missing from candidateMainsForAccountKey")
	}

	// Unregister removes both indexed and unindexed entries cleanly.
	r.unregister(s1.id)
	r.unregister(s3.id)
	if got := r.candidateMainsForAccountKey(0x1111); len(got) != 0 {
		t.Fatalf("expected 0 candidates after unregister, got %d", len(got))
	}
}

func TestPeerDetailsWriterDoesNotBlockOnDatabase(t *testing.T) {
	trial := newPeerDetailsTrial(t)
	done := startDetailsSubscription(trial)
	queued := nextDetailsBatch(t, trial)

	// Exhaust the subject's SQLite connection pool (1 conn held). If
	// validPeerDetailsPublication touched the DB on Session.writer(),
	// writeMessages would block until the context timed out.
	database := trial.subject.server.Store.DB()
	database.SetMaxOpenConns(1)
	held, err := database.Conn(trial.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	waitsBefore := database.Stats().WaitCount

	written := make(chan error, 1)
	go func() {
		written <- trial.requester.writeMessages(queued.messages)
	}()
	select {
	case err := <-written:
		if err != nil {
			t.Fatalf("writeMessages failed with held DB conn: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Session.writer() blocked on DB during validPeerDetailsPublication")
	}
	if waitsAfter := database.Stats().WaitCount; waitsAfter != waitsBefore {
		t.Fatalf("validPeerDetailsPublication waited on DB pool: before=%d after=%d", waitsBefore, waitsAfter)
	}
	if !queued.messages[0].peerDetailsPublication.written.Load() {
		t.Fatal("valid peer details publication was not committed")
	}
	queued.done <- nil
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestMissionGroupPeerReservationReleasesLocksBeforePublishing(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	r := NewRegistry()
	hostMain := newPeerPublicationSession(t, r, nil, "res-host")
	guestMain := newPeerPublicationSession(t, r, nil, "res-guest")
	if err := hostMain.selectMissionInstance(ctx, true, 1, darkWithinActivity); err != nil {
		t.Fatal(err)
	}
	if err := guestMain.selectMissionInstance(ctx, true, 1, darkWithinActivity); err != nil {
		t.Fatal(err)
	}
	hostAct := hostMain.missionInstance()
	g := hostAct.missionGroup()
	guestAccount, guestChar, err := guestMain.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	guestAccountKey, err := parseHexUint64(guestAccount.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	guestCharKey, err := parseHexUint64(guestChar.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	guestID := SelectedAccountJoinIdentity{
		HardwareID:   [8]byte{1, 2, 3, 4, 5, 6, 7, 8},
		AccountKey:   guestAccountKey,
		CharacterKey: guestCharKey,
	}
	hostID := SelectedAccountJoinIdentity{
		HardwareID:   [8]byte{9, 9, 9, 9, 9, 9, 9, 9},
		AccountKey:   guestAccountKey + 1,
		CharacterKey: guestCharKey + 1,
	}
	hostJoin := SelectedAccountJoin{ServiceToken: 101, Identity: hostID}
	hostCore := &selectedAccountCore{
		MissionGroup:      g,
		MissionGroupSlot:  0,
		MissionRoomKey:    "primary",
		MissionProjection: hostAct,
		Join:              hostJoin,
		Role:              SelectedAccountPrimaryStream,
		Selection:         darkWithinActivity,
	}
	hostStream := &Session{
		id:                     "res-host-stream",
		role:                   "activity",
		remote:                 hostMain.remote,
		authenticatedAccountID: hostMain.authenticatedAccountID,
		server:                 hostMain.server,
		activity:               hostAct,
		selectedCore:           hostCore,
		outbound:               make(chan outboundBatch, 4),
		cryptoReady:            true,
		crypto:                 newSessionCryptoFromPlaintext(sessionPlaintext()),
	}
	room := &missionReplicationRoom{
		primary: true,
		host:    hostStream,
		state:   initialSelectedAccountMembership(hostJoin),
		streams: map[*Session]int{hostStream: 0},
		cores:   map[*Session]*selectedAccountCore{hostStream: hostCore},
	}
	g.mu.Lock()
	g.rooms["primary"] = room
	g.mu.Unlock()

	var body SchemaBitWriter
	body.WriteUint(uint64(room.state.Groups), 32)
	body.WriteUint(1, 5)
	for _, b := range guestID.Marshal() {
		body.WriteUint(uint64(b), 8)
	}

	done := make(chan error, 1)
	go func() {
		_, err := hostStream.handleMissionPeerReservation(ctx, NewSelectedAccountRequest(hostStream.serviceToken, SARequestPeerReservation, body.Bytes(), 0))
		done <- err
	}()

	var batch outboundBatch
	select {
	case batch = <-hostStream.outbound:
	case err := <-done:
		t.Fatalf("reservation returned before publishing membership: %v", err)
	case <-ctx.Done():
		t.Fatal("reservation never queued membership publication")
	}

	// While publishMissionMembership is blocked waiting on hostStream's writer,
	// r.missionMu, hostAct.mu, hostMain.resourcePublishMu, and guestMain.resourcePublishMu
	// must all be unlocked.
	if !r.missionMu.TryLock() {
		t.Fatal("Registry.missionMu remained held during publishMissionMembership")
	}
	r.missionMu.Unlock()
	if !hostAct.mu.TryLock() {
		t.Fatal("activityInstance.mu remained held during publishMissionMembership")
	}
	hostAct.mu.Unlock()
	if !hostMain.resourcePublishMu.TryLock() {
		t.Fatal("hostMain.resourcePublishMu remained held during publishMissionMembership")
	}
	hostMain.resourcePublishMu.Unlock()
	if !guestMain.resourcePublishMu.TryLock() {
		t.Fatal("guestMain.resourcePublishMu remained held during publishMissionMembership")
	}
	guestMain.resourcePublishMu.Unlock()

	batch.done <- nil
	if err := <-done; err != nil {
		t.Fatalf("handleMissionPeerReservation failed: %v", err)
	}
}
