package bap

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestPackageSceneCatalogLoadsLazilyAndMatchesSensedSchemaIndex(t *testing.T) {
	t.Parallel()
	cache := newPackageSceneCatalogCache(sensorCatalogFiles)

	schemas, err := loadSensedSchemas()
	if err != nil {
		t.Fatalf("loadSensedSchemas failed: %v", err)
	}
	if len(schemas) == 0 {
		t.Fatal("loadSensedSchemas returned empty map")
	}
	if cache.loadedCount() != 0 {
		t.Fatalf("loadSensedSchemas eagerly loaded %d catalogs, want 0", cache.loadedCount())
	}

	// Unknown or invalid catalog names must return nil without growing the cache.
	for _, missing := range []string{"", "nonexistent-catalog", "../tower"} {
		scenes, err := cache.load(missing)
		if err != nil || scenes != nil {
			t.Fatalf("cache.load(%q) = (%d scenes, %v), want (nil, nil)", missing, len(scenes), err)
		}
	}
	if cache.loadedCount() != 0 {
		t.Fatalf("unknown catalog queries grew cache to %d", cache.loadedCount())
	}

	// Loading one catalog must load only that single catalog.
	towerScenes, err := cache.load("tower")
	if err != nil || len(towerScenes) == 0 {
		t.Fatalf("cache.load(tower) = (%d scenes, %v)", len(towerScenes), err)
	}
	if cache.loadedCount() != 1 {
		t.Fatalf("loading tower loaded %d catalogs, want 1", cache.loadedCount())
	}

	// Verify the static sensed schema index matches all embedded catalogs exactly.
	all, err := loadPackageScenes()
	if err != nil {
		t.Fatalf("loadPackageScenes failed: %v", err)
	}
	fromCatalogs, err := catalogSensedSchemas(all)
	if err != nil {
		t.Fatalf("catalogSensedSchemas failed: %v", err)
	}
	if !reflect.DeepEqual(schemas, fromCatalogs) {
		t.Fatalf("loadSensedSchemas() = %v, embedded catalogs = %v", schemas, fromCatalogs)
	}
}

func TestMissionGroupPublishFailureTriggersHostFailoverAndRetirement(t *testing.T) {
	t.Parallel()
	hostLifetime, cancelHost := context.WithCancel(context.Background())
	cancelHost() // Force enqueueSelectedAccountResponsesAndWait to fail immediately.

	hostActivity := &activityInstance{id: "inst-1", owner: "acc1/char1"}
	guestActivity := &activityInstance{id: "inst-1", owner: "acc2/char2"}

	hostID := make([]byte, 40)
	binary.BigEndian.PutUint64(hostID[:8], 0x1111222233334444)
	guestID := make([]byte, 40)
	binary.BigEndian.PutUint64(guestID[:8], 0x5555666677778888)

	host := &Session{
		id:                     "host-primary",
		role:                   "activity",
		lifetime:               hostLifetime,
		outbound:               make(chan outboundBatch, 1),
		resourceJoinGeneration: 7,
	}
	guest := &Session{
		id:                     "guest-primary",
		role:                   "activity",
		lifetime:               context.Background(),
		outbound:               make(chan outboundBatch, 4),
		resourceJoinGeneration: 3,
	}

	g := &missionGroup{
		host:         hostActivity,
		participants: []*activityInstance{hostActivity, guestActivity},
		slots:        map[*activityInstance]int{hostActivity: 0, guestActivity: 1},
		admitted:     map[*activityInstance]bool{hostActivity: true, guestActivity: true},
		rooms:        make(map[string]*missionReplicationRoom),
	}
	hostActivity.metaMu.Lock()
	hostActivity.group = g
	hostActivity.metaMu.Unlock()
	guestActivity.metaMu.Lock()
	guestActivity.group = g
	guestActivity.metaMu.Unlock()

	hostCore := &selectedAccountCore{
		Role:              SelectedAccountPrimaryStream,
		MissionGroup:      g,
		MissionRoomKey:    "primary",
		MissionGroupSlot:  0,
		MissionProjection: hostActivity,
	}
	guestCore := &selectedAccountCore{
		Role:              SelectedAccountPrimaryStream,
		MissionGroup:      g,
		MissionRoomKey:    "primary",
		MissionGroupSlot:  1,
		MissionProjection: guestActivity,
	}
	host.selectedCore = hostCore
	guest.selectedCore = guestCore

	room := &missionReplicationRoom{
		primary: true,
		host:    host,
		streams: map[*Session]int{host: 0, guest: 1},
		cores:   map[*Session]*selectedAccountCore{host: hostCore, guest: guestCore},
		epochReady: map[*Session]*selectedAccountCore{
			host:  hostCore,
			guest: guestCore,
		},
		entityOwners: make(entitySlotOwners),
	}
	room.state.Groups = 1
	room.state.Owner = append([]byte(nil), hostID[:8]...)
	room.state.Counters[0] = resourcePointer(uint32(0b11))
	room.state.Counters[1] = resourcePointer(uint32(0b11))
	room.state.Slots[0].Identity = hostID
	room.state.Slots[1].Identity = guestID

	var grant [entityMaskBytes]byte
	grant[0] = 0x0f
	room.allocated[0] = 0x0f
	room.entityOwners.retain(host, grant[:])
	g.rooms["primary"] = room

	row := NewSelectedAccountResponse(host.serviceToken, SAReplicateMembership, []byte{0x01})
	err := g.publishMissionWorldRows(context.Background(), room, host, []SelectedAccountResponse{row}, hostCore)
	if err == nil {
		t.Fatal("expected publishMissionWorldRows to fail on canceled host lifetime")
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	if room.host != guest {
		t.Fatalf("room.host = %v, want guest failover", room.host)
	}
	if g.host != guestActivity {
		t.Fatalf("g.host = %v, want guestActivity failover", g.host)
	}
	if g.admitted[hostActivity] {
		t.Fatal("hostActivity remained marked admitted after write failure")
	}
	if room.state.Groups != 2 {
		t.Fatalf("room.state.Groups = %d, want 2 after failover", room.state.Groups)
	}
	if !bytes.Equal(room.state.Owner, guestID[:8]) {
		t.Fatalf("room.state.Owner = %x, want %x", room.state.Owner, guestID[:8])
	}
	if room.state.Counters[0] == nil || *room.state.Counters[0] != 0b10 {
		t.Fatalf("room.state.Counters[0] = %v, want 0b10", room.state.Counters[0])
	}
	if room.allocated[0] != 0 {
		t.Fatalf("host entity allocation leaked: %02x", room.allocated[0])
	}
	if _, stillOwned := room.entityOwners[host]; stillOwned {
		t.Fatal("host remained in room.entityOwners after retirement")
	}
	host.mu.Lock()
	clearedCore := host.selectedCore == nil
	host.mu.Unlock()
	if !clearedCore {
		t.Fatal("host.selectedCore was not cleared on retirement")
	}
}

func TestMissionDisconnectCancelsTimersAndRetiresActivity(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		definition := game.Definition{
			Activity: "timer-disconnect-test",
			Source: `(function(ctx) {
				ctx.on("deadline.elapsed", function() { ctx.state.deadlineFired = true; });
				ctx.on("mission.countdown.elapsed", function() { ctx.state.resultsFired = true; });
			})`,
		}
		runtimeGame, err := game.OpenDefinition(t.Context(), "timer-disconnect", "acc/char", definition, nil)
		if err != nil {
			t.Fatal(err)
		}
		a := &activityInstance{
			id:   "timer-disconnect",
			kind: "timer-disconnect-test",
			game: runtimeGame,
		}
		main := &Session{id: "main-1", role: "main", activity: a}
		primary := &Session{id: "primary-1", role: "activity", activity: a}
		a.initializeMissionGroup(main)
		a.sockets[0] = primary

		a.mu.Lock()
		a.scheduleMissionDeadline(context.Background(), &missionDeadline{
			At:              time.Now().Add(5 * time.Second).UnixMilli(),
			RequiredStreams: []int{0},
			Event:           game.Event{ID: "deadline/disconnect", Type: "deadline.elapsed"},
		}, func(context.Context) {})
		a.scheduleMissionResultsTimer(context.Background(), primary, 10*time.Second)
		a.startupPresentationTimer = time.AfterFunc(15*time.Second, func() {
			t.Error("startupPresentationTimer fired after disconnect")
		})
		a.mu.Unlock()

		if a.missionTimer == nil || a.resultsTimer == nil || a.startupPresentationTimer == nil {
			t.Fatal("expected all three timers to be armed before disconnect")
		}

		// Disconnect the main session; all pending timers must stop and activity must retire.
		main.closed.Store(true)
		main.departMissionTransport()

		a.mu.Lock()
		retired := a.isRetired()
		missionTimerNil := a.missionTimer == nil
		resultsTimerNil := a.resultsTimer == nil
		startupTimerNil := a.startupPresentationTimer == nil
		a.mu.Unlock()

		if !retired || !missionTimerNil || !resultsTimerNil || !startupTimerNil {
			t.Fatalf("post-disconnect state: retired=%v missionTimerNil=%v resultsTimerNil=%v startupTimerNil=%v",
				retired, missionTimerNil, resultsTimerNil, startupTimerNil)
		}

		time.Sleep(30 * time.Second)
		synctest.Wait()

		snap := runtimeGame.Snapshot()
		if snap.State["deadlineFired"] == true || snap.State["resultsFired"] == true {
			t.Fatalf("timer fired after disconnect: state=%v", snap.State)
		}
	})
}

func TestMissionDeadlineDoesNotRescheduleWhenStreamClosed(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		definition := game.Definition{
			Activity: "deadline-closed-test",
			Source: `(function(ctx) {
				ctx.on("deadline.elapsed", function() { ctx.emit("fail-cmd", "test.fail", "x"); });
			})`,
		}
		runtimeGame, err := game.OpenDefinition(t.Context(), "deadline-closed", "acc/char", definition, nil)
		if err != nil {
			t.Fatal(err)
		}
		a := &activityInstance{id: "deadline-closed", kind: "deadline-closed-test", game: runtimeGame}
		primary := &Session{id: "primary-1", role: "activity"}
		a.sockets[0] = primary

		a.mu.Lock()
		a.scheduleMissionDeadline(context.Background(), &missionDeadline{
			At:              time.Now().Add(50 * time.Millisecond).UnixMilli(),
			RequiredStreams: []int{0},
			Event:           game.Event{ID: "deadline/closed", Type: "deadline.elapsed"},
		}, func(context.Context) {})
		a.mu.Unlock()

		primary.closed.Store(true)
		time.Sleep(2 * time.Second)
		synctest.Wait()

		a.mu.Lock()
		timerNil := a.missionTimer == nil
		a.mu.Unlock()
		if !timerNil {
			t.Fatal("missionDeadline rescheduled even though required stream is closed")
		}
	})
}

func TestDisconnectResourceLeaksCleanedUp(t *testing.T) {
	t.Parallel()
	// 1. Empty world room pruning + entity owner release in retireMissionGroupStreamLocked.
	a := &activityInstance{id: "leak-test"}
	g := &missionGroup{
		host:         a,
		participants: []*activityInstance{a},
		slots:        map[*activityInstance]int{a: 0},
		admitted:     map[*activityInstance]bool{a: true},
		rooms:        make(map[string]*missionReplicationRoom),
	}
	a.metaMu.Lock()
	a.group = g
	a.metaMu.Unlock()

	aux := &Session{id: "aux-world-1", role: "activity"}
	roomKey := "world/" + aux.id
	core := &selectedAccountCore{
		Role:              SelectedAccountCurrentWorldStream,
		MissionGroup:      g,
		MissionRoomKey:    roomKey,
		MissionGroupSlot:  0,
		MissionProjection: a,
	}
	room := &missionReplicationRoom{
		primary:      false,
		host:         aux,
		streams:      map[*Session]int{aux: 0},
		cores:        map[*Session]*selectedAccountCore{aux: core},
		entityOwners: make(entitySlotOwners),
	}
	var grant [entityMaskBytes]byte
	grant[0] = 0b1010
	room.allocated[0] = 0b1010
	room.entityOwners.retain(aux, grant[:])
	g.rooms[roomKey] = room

	retired := aux.retireMissionGroupStreamLocked(core)
	if !retired {
		t.Fatal("retireMissionGroupStreamLocked returned false")
	}
	if room.allocated[0] != 0 || len(room.entityOwners) != 0 {
		t.Fatalf("entity slots leaked: allocated=%02x owners=%d", room.allocated[0], len(room.entityOwners))
	}
	g.mu.Lock()
	_, roomStillPresent := g.rooms[roomKey]
	g.mu.Unlock()
	if roomStillPresent {
		t.Fatalf("empty auxiliary room %q was not pruned from g.rooms", roomKey)
	}

	// 2. unsubscribeFireteamTarget deletes resourceSequences entry.
	s := &Session{
		id:                    "main-fireteam",
		role:                  "main",
		fireteamSubscriptions: map[uint64]bool{0x123456789abcdef0: true},
		resourceSequences: map[publicResourceKey]uint32{
			{ResourceParentJoinTarget, 0x123456789abcdef0}: 5,
		},
	}
	unsub := make([]byte, 9)
	unsub[0] = byte(ResourceParentJoinTarget)
	binary.BigEndian.PutUint64(unsub[1:], 0x123456789abcdef0)
	s.unsubscribeFireteamTarget(unsub)
	if _, ok := s.fireteamSubscriptions[0x123456789abcdef0]; ok {
		t.Fatal("fireteam subscription not deleted")
	}
	if _, ok := s.resourceSequences[publicResourceKey{ResourceParentJoinTarget, 0x123456789abcdef0}]; ok {
		t.Fatal("fireteam resourceSequence entry leaked after unsubscribe")
	}
}

func TestRegistrySessionsAndActivityMetadataRaceFree(t *testing.T) {
	t.Parallel()
	reg := NewRegistry()
	a := &activityInstance{id: "initial-id", owner: "acc/char"}
	s := &Session{id: "main-race", role: "main", activity: a}
	a.initializeMissionGroup(s)
	reg.register(s)

	var wg sync.WaitGroup
	stop := make(chan struct{})

	// Goroutine 1: repeatedly calls Registry.Sessions() (formerly held r.mu -> s.mu).
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				_ = reg.Sessions()
			}
		}
	}()

	// Goroutine 2: holds s.mu and exercises activity metadata & group reads.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				s.mu.Lock()
				_ = a.instanceID()
				_ = a.isRetired()
				_ = a.missionGroup()
				s.mu.Unlock()
			}
		}
	}()

	// Goroutine 3: mutates activity metadata under metaMu and group.host under group.mu.
	wg.Add(1)
	go func() {
		defer wg.Done()
		other := &activityInstance{id: "other"}
		g := a.missionGroup()
		for i := 0; i < 200; i++ {
			a.metaMu.Lock()
			a.id = "rebound-id"
			a.metaMu.Unlock()
			a.setRetired(i%2 == 0)
			g.mu.Lock()
			if i%2 == 0 {
				g.host = other
			} else {
				g.host = a
			}
			g.mu.Unlock()
		}
		close(stop)
	}()

	wg.Wait()
}

func TestFlushPreparedSelectedAccountPublicationUnblocksOnConnectionDone(t *testing.T) {
	t.Parallel()
	lifetime, cancelLifetime := context.WithCancel(context.Background())
	s := &Session{
		id:       "pub-unblock",
		role:     "activity",
		lifetime: lifetime,
		outbound: make(chan outboundBatch, 1), // No writer draining it.
	}
	core := &selectedAccountCore{}
	prepared := &selectedAccountPreparedPublication{
		rows: []SelectedAccountResponse{
			NewSelectedAccountResponse(s.serviceToken, SAReplicateMembership, []byte{0x01}),
		},
	}
	core.Publication.prepared = prepared
	s.selectedCore = core

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.flushPreparedSelectedAccountPublication(context.Background(), core, prepared)
	}()

	// Give the goroutine a moment to enqueue and block waiting for done / connectionDone.
	time.Sleep(20 * time.Millisecond)
	cancelLifetime()

	select {
	case err := <-errCh:
		if !errors.Is(err, net.ErrClosed) {
			t.Fatalf("flushPreparedSelectedAccountPublication err = %v, want net.ErrClosed", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("flushPreparedSelectedAccountPublication hung after connection closed")
	}
}

func TestReadFrameIncrementalBoundedAllocation(t *testing.T) {
	t.Parallel()
	// 1. Slowloris header claiming 8 MiB followed by EOF must return ErrUnexpectedEOF
	// without allocating 8 MiB.
	var hdr [frameHeaderLen]byte
	hdr[0] = 0x01
	hdr[1] = FrameKindEncrypted
	binary.BigEndian.PutUint32(hdr[2:6], defaultMaxBody)

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	_, err := ReadFrame(bytes.NewReader(hdr[:]), defaultMaxBody)
	runtime.ReadMemStats(&after)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated 8MiB frame err = %v, want io.ErrUnexpectedEOF", err)
	}
	allocated := after.TotalAlloc - before.TotalAlloc
	if allocated > 512<<10 {
		t.Fatalf("truncated 8MiB frame allocated %d bytes (> 512 KiB)", allocated)
	}

	// 2. Valid frame larger than 64 KiB round-trips intact.
	payload := bytes.Repeat([]byte{0xab}, 128<<10)
	wire := BuildFrame(FrameKindClear, payload)
	frame, err := ReadFrame(bytes.NewReader(wire), defaultMaxBody)
	if err != nil {
		t.Fatalf("ReadFrame large valid frame failed: %v", err)
	}
	if frame.Kind != FrameKindClear || !bytes.Equal(frame.Body, payload) {
		t.Fatalf("large frame mismatch: kind=%d len=%d", frame.Kind, len(frame.Body))
	}
}

func TestPublicPeersMalformedKeyAndNilStoreSafety(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	reg := NewRegistry()

	// Peer with nil server/Store must not panic in lookup or fireteam subscribe.
	nilPeer := &Session{id: "main-nil-store", role: "main", localOnlineName: "ghost"}
	reg.register(nilPeer)

	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "peers.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	// Create a peer with a malformed ParentKeyHex.
	badAccount, _, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB().ExecContext(ctx, `UPDATE accounts SET parent_key_hex = 'not-valid-hex' WHERE id = ?`, badAccount.ID); err != nil {
		t.Fatal(err)
	}

	badPeer := &Session{
		id:                     "main-bad-key",
		role:                   "main",
		authenticatedAccountID: badAccount.ID,
		server:                 &Server{Store: store, Registry: reg, SharedTower: true},
	}
	reg.register(badPeer)

	requester := &Session{
		id:       "main-requester",
		role:     "main",
		server:   &Server{Store: store, Registry: reg, SharedTower: true, authenticated: true},
		outbound: make(chan outboundBatch, 4),
	}
	reg.register(requester)

	// Subscribe for ResourceParentCompactActivity (type 2): malformed peer key must be skipped, not error out.
	subPayload := make([]byte, 9)
	subPayload[0] = byte(ResourceParentCompactActivity)
	binary.BigEndian.PutUint64(subPayload[1:], 0xdeadbeef)
	handled, err := requester.sendPublicPeerResources(ctx, Plaintext{Payload: subPayload})
	if err != nil || handled {
		t.Fatalf("sendPublicPeerResources with malformed peer key = (%v, %v), want (false, nil)", handled, err)
	}

	// subscribeFireteamTarget with nilPeer registered must not panic.
	ftPayload := make([]byte, 9)
	ftPayload[0] = byte(ResourceParentJoinTarget)
	binary.BigEndian.PutUint64(ftPayload[1:], 0xdeadbeef)
	handled, err = requester.subscribeFireteamTarget(ctx, ftPayload)
	if err != nil || !handled {
		t.Fatalf("subscribeFireteamTarget with nilPeer = (%v, %v), want (true, nil)", handled, err)
	}
}

func TestInventoryDepositPrimaryAndChestRejectWrongBuckets(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		op   InventoryAction
		kind uint16 // wrong bucket item kind
	}{
		{name: "Primary deposit rejects Special weapon", op: InventoryDepositPrimaryWeapon, kind: 34786},
		{name: "Primary deposit rejects General item", op: InventoryDepositPrimaryWeapon, kind: 34372},
		{name: "Chest deposit rejects Primary weapon", op: InventoryDepositChestArmor, kind: 36366},
		{name: "Chest deposit rejects Special weapon", op: InventoryDepositChestArmor, kind: 34786},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			store, account, character := newQuestMutationTestStore(t, ctx)
			before := grantSpecialStoreTestItem(t, ctx, store, account.ID, character.ID, tc.kind)
			main := &Session{id: "vault-bucket-check", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 2)}
			request := make([]byte, 19)
			binary.BigEndian.PutUint16(request, GeneratedTokenVaultTransfer)
			binary.BigEndian.PutUint16(request[2:], uint16(tc.op))
			binary.BigEndian.PutUint64(request[4:], 0x6000001ad457b334)
			binary.BigEndian.PutUint16(request[12:], tc.kind)
			binary.BigEndian.PutUint32(request[14:], uint32(1)^0x80000000)
			batch := runGeneratedMutationRequest(t, ctx, main, 95, request, nil)
			if len(batch.messages) != 1 || batch.messages[0].msgID != MsgGeneratedResponse {
				t.Fatal("refused vault store published inventory")
			}
			assertGeneratedFailure(t, batch.messages[0].payload, GeneratedTokenVaultTransfer)
			after, err := store.ItemByRuntimeKey(ctx, before.RuntimeKeyHex)
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatal("refused vault store modified item", before, after, err)
			}
		})
	}
}
