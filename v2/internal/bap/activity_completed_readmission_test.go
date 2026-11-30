package bap

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// The completion is a labelled policy unit stimulus. C03, load and both player
// readiness cycles use the ordinary outer selected-account handlers and lease.
func TestNormalEarnedPendingReconnectKeepsResultsAfterPlayerReadmission(t *testing.T) {
	testNormalMissionPlayerReadmission(t, true)
}

func TestNormalUnfinishedReconnectRetriesPlayerAdmission(t *testing.T) {
	testNormalMissionPlayerReadmission(t, false)
}

func testNormalMissionPlayerReadmission(t *testing.T, completed bool) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	original := activityDefinitions[theArchiveSelection]
	fixture := original
	adapter := *original.Adapter
	adapter.Definition = func() game.Definition {
		return game.Definition{
			Activity: "the-archive",
			Source: `(function(ctx) {
    ctx.on("activity.created", function() {
        ctx.state.phase = "loading";
        ctx.state.stats = {kills: 0, precision: 0, deaths: 0, primary: 0};
    });
    ctx.on("activity.ready", function() {
        ctx.state.phase = "playing";
    });
    ctx.on("test.earned-completion", function() {
        ctx.state.completed = true;
        ctx.state.phase = "postgame";
        ctx.state.postgameControllerPhase = "complete";
        ctx.state.stats = {kills: 50, precision: 10, deaths: 4, primary: 50};
        ctx.emit("activity.complete", {id: "the-archive"});
        ctx.emit("activity.results", {id: "the_archive"});
    });
})`,
			Commands: []game.CommandCapability{
				{Type: "activity.complete", Names: []string{"the-archive"}},
				{Type: "activity.results", Names: []string{"the_archive"}},
			},
		}
	}
	fixture.Adapter = &adapter
	activityDefinitions[theArchiveSelection] = fixture
	t.Cleanup(func() { activityDefinitions[theArchiveSelection] = original })
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	_, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := main.server.Store.UpdateCharacterProgression(ctx, character.ID, map[string]any{"guardian_intro": false}); err != nil {
		t.Fatal(err)
	}
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(theArchiveSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(ctx, true, 1, theArchiveSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	t.Cleanup(activity.cancelMissionDeadline)
	requestError := func(s *Session, request SelectedAccountRequest) error {
		t.Helper()
		wait, stop := context.WithTimeout(ctx, 10*time.Second)
		defer stop()
		done := make(chan error, 1)
		go func() {
			err := s.handleSelectedAccount(ctx, Plaintext{Payload: request.Marshal()})
			// Standalone fixtures have no serving publication coordinator. Apply
			// its ordinary post-handler load boundary after the actual outer dispatch.
			if err == nil && s.selectedCore != nil {
				err = s.flushSelectedAccountPublication(ctx, s.selectedCore)
			}
			done <- err
		}()
		select {
		case err := <-done:
			return err
		case <-wait.Done():
			return wait.Err()
		}
	}
	handle := func(s *Session, request SelectedAccountRequest) {
		t.Helper()
		if err := requestError(s, request); err != nil {
			t.Fatal(err)
		}
	}
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	accountKey, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	characterKey, err := parseHexUint64(character.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	primary := &Session{id: "archive-normal-first", role: "activity", server: main.server,
		authenticatedAccountID: main.authenticatedAccountID, outbound: make(chan outboundBatch, 8)}
	startTriggerAdmissionWriter(t, primary)
	main.server.Registry.register(primary)
	if err := primary.issueActivityServiceLease(nil); err != nil {
		t.Fatal(err)
	}
	token := primary.currentServiceToken()
	identity := SelectedAccountJoin{ServiceToken: binary.BigEndian.Uint64(token[:]), Identity: SelectedAccountJoinIdentity{
		AccountKey: accountKey, CharacterKey: characterKey, HardwareID: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}, ConnectionIdentity: 9031}}
	body, err := identity.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	join := NewSelectedAccountRequest(token, SAJoinRequest, body, 0)
	if err := primary.observeResourceJoin(ctx, join.Marshal()); err != nil {
		t.Fatal(err)
	}
	handle(primary, join)
	handle(primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	handle(primary, movieCurrentRequest(join, 24, EmptyDefinitionHash))
	initial := primary.selectedCore.Load.Goal
	handle(primary, startupLoadRequest(join, 3, initial))
	handle(primary, startupLoadRequest(join, 0, initial))
	key := primary.selectedCore.primaryPlayerSensorKey()
	handle(primary, startupPlayerSensorRequest(t, join, key, 3, 1, true, false))
	handle(primary, startupPlayerSensorRequest(t, join, key, 3, 2, true, true))
	if !primary.selectedCore.Startup.Complete || !primary.selectedCore.Story.Started {
		t.Fatal("normal first admission did not earn Started")
	}
	// Explicitly declare the preceding main world-level resource baseline.
	publishInitialMissionLevelForTest(t, main, account, character)
	main.conn = &storyPartialWriteConn{}
	// Resource fixture declares service preparation only after the actual C03.
	prepareMissionResourcesForTest(t, main, primary, "the-archive")
	var receiptCommand string
	var receiptTime int64
	if completed {
		if err := activity.game.Dispatch(ctx, game.Event{ID: "labelled-earned-completion", Type: "test.earned-completion"}); err != nil {
			t.Fatal(err)
		}
		pending := activity.game.Snapshot().Pending
		if len(pending) != 2 {
			t.Fatal("missing labelled pending effects", pending)
		}
		main.conn.(*storyPartialWriteConn).fail = true
		if err := activity.drain(ctx); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("normal publication failure was not retained", err)
		}
		receipt, found, err := main.server.Store.ActivityAwardReceipt(ctx, activity.id, "mission-complete", character.ID)
		if err != nil || !found || receipt.CompletionCommandID != pending[0].ID {
			t.Fatal("normal pending award receipt lost", receipt, err)
		}
		receiptCommand, receiptTime = receipt.CompletionCommandID, receipt.CompletedAtUnixMilli
		main.conn.(*storyPartialWriteConn).fail = false
	}
	primary.closed.Store(true)
	main.server.Registry.unregister(primary.id)
	replacement := &Session{id: "archive-normal-replacement", role: "activity", server: main.server, authenticatedAccountID: main.authenticatedAccountID, outbound: make(chan outboundBatch, 8)}
	replacement.conn = &storyPartialWriteConn{}
	replacement.cryptoReady, replacement.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
	replacement.lifetime = ctx
	main.server.Registry.register(replacement)
	var mu sync.Mutex
	var lifetimes []ActivityLifetimePhase
	var writeErrors []error
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-replacement.outbound:
				writeErr := replacement.writeMessages(batch.messages)
				for _, message := range batch.messages {
					response, e := ParseSelectedAccountResponse(message.payload)
					if e != nil || response.RowKind != SASensorAuthUpdate {
						continue
					}
					parsed, e := parseSensorInitializationRecords(response.Body)
					if e != nil {
						writeErr = e
						continue
					}
					for _, record := range parsed.Records {
						if record.Key.Variant != 16 {
							continue
						}
						life, e := readActivityLifetimeRecord(record.initialSensorRecord)
						mu.Lock()
						if e != nil {
							writeErrors = append(writeErrors, e)
						} else {
							lifetimes = append(lifetimes, life.Phase)
						}
						mu.Unlock()
					}
				}
				if batch.done != nil {
					batch.done <- writeErr
				}
			}
		}
	}()
	t.Cleanup(func() { cancel(); <-done; replacement.retireSelectedAccountCore() })
	handle(replacement, join)
	core := replacement.selectedCore
	if !core.ResumedMission || !core.Story.PlayerReadmission || !core.Startup.Complete || core.Story.Started {
		t.Fatal("normal reconnect did not retain player-only admission", core.Story)
	}
	handle(replacement, NewSelectedAccountRequest(join.ServiceToken, SASendClientHeartbeat, []byte{0}, 0))
	handle(replacement, movieCurrentRequest(join, 24, EmptyDefinitionHash))
	goal := core.Load.Goal
	handle(replacement, startupLoadRequest(join, 3, goal))
	handle(replacement, startupLoadRequest(join, 0, goal))
	if len(activity.game.Snapshot().Pending) != 0 {
		t.Fatal("normal pending effects did not retire")
	}
	ready := startupPlayerSensorRequest(t, join, key, 3, 1, true, false)
	if !completed {
		replacement.conn.(*storyPartialWriteConn).fail = true
		if err := requestError(replacement, ready); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal("unfinished readmission did not retain a failed acknowledgement", err)
		}
		replacement.conn.(*storyPartialWriteConn).fail = false
	}
	handle(replacement, ready)
	handle(replacement, startupPlayerSensorRequest(t, join, key, 3, 2, true, true))
	mu.Lock()
	observed := append([]ActivityLifetimePhase(nil), lifetimes...)
	errs := append([]error(nil), writeErrors...)
	mu.Unlock()
	if len(errs) != 0 {
		t.Fatal("typed lifetime capture", errs)
	}
	seen := false
	for _, phase := range observed {
		if phase == ActivityLifetimeResults {
			seen = true
		}
		if seen && (phase == ActivityLifetimeInitial || phase == ActivityLifetimeReady || phase == ActivityLifetimePlaying) {
			t.Fatal("normal player readmission rewound Results", observed)
		}
	}
	if completed && !seen || !core.Story.Started {
		t.Fatal("missing Results or fresh Started", observed, core.Story, core.Load, core.Publication.loadPending(), core.Senses[core.primaryPlayerSensorKey()])
	}
	after, found, err := main.server.Store.ActivityAwardReceipt(ctx, activity.id, "mission-complete", character.ID)
	if err != nil || completed && (!found || after.CompletionCommandID != receiptCommand || after.CompletedAtUnixMilli != receiptTime) || !completed && found {
		t.Fatal("rejoin replaced the earned reward", after, err)
	}
	if !completed {
		playing := false
		for _, phase := range observed {
			playing = playing || phase == ActivityLifetimePlaying
		}
		if !playing || activity.game.Snapshot().State["completed"] == true {
			t.Fatal("unfinished mission no longer resumed gameplay", observed)
		}
	}
	t.Logf("normal leased reconnect completed=%v retained lifetime through fresh player Ready/Started: %v", completed, observed)
}
