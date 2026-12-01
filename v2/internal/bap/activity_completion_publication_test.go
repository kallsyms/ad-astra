package bap

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// Reward-focused fixtures explicitly declare the preceding service preparation.
// Live admission tests use the same helper only after their actual C03 handler.
func prepareMissionResourcesForTest(t *testing.T, main, primary *Session, kind string) {
	t.Helper()
	selection, ok := map[string]DirectorSelection{
		"guardian-intro": guardianActivity, "restoration": restorationActivity,
		"city-arrival": cityArrivalActivity,
		"dark-within":  darkWithinActivity, "warmind": warmindActivity,
		"devils-lair": devilsLairActivity, "last-array": lastArraySelection,
		"fist-of-crota":      fistOfCrotaSelection,
		"siege-warmind":      siegeOfTheWarmindSelection,
		"the-dreadnaught":    theDreadnaughtSelection,
		"enemy-of-my-enemy":  enemyOfMyEnemySelection,
		"promethean-code":    prometheanCodeSelection,
		"last-rites":         lastRitesSelection,
		"regicide":           regicideSelection,
		"lost-to-light":      lostToLightSelection,
		"the-archive":        theArchiveSelection,
		"sword-crota":        swordCrotaSelection,
		"scourge-of-winter":  scourgeOfWinterSelection,
		"eye-of-a-gate-lord": eyeGateLordSelection,
		"the-wakening":       theWakeningSelection,
		"exclusion-zone":     marsExclusionZoneActivity,
		"buried-city":        marsBuriedCityActivity,
		"gardens-spire":      marsGardensSpireActivity,
		"rising-tide":        marsRisingTideActivity,
		"black-garden":       marsBlackGardenActivity,
		"ruling-house":       rulingHouseSelection,
		"queens-ransom":      queensRansomSelection,
		"wolves-gambit":      wolvesGambitSelection,
		"a-kell-rising":      aKellRisingSelection,
		"the-silent-fang":    silentFangSelection,
		"chamber-night":      chamberNightSelection,
		"shrine-oryx":        shrineOryxSelection,
	}[kind]
	if !ok {
		t.Fatal("unknown fixture mission", kind)
	}
	if _, err := main.resourceActivity.selectActivity(selection); err != nil {
		t.Fatal(err)
	}
	if primary.serviceToken == ([8]byte{}) {
		primary.serviceToken[7] = 1
	}
	if primary.selectedCore == nil {
		primary.selectedCore = &selectedAccountCore{Role: SelectedAccountPrimaryStream}
	}
	core := primary.selectedCore
	core.Join.ServiceToken = binary.BigEndian.Uint64(primary.serviceToken[:])
	primary.resourceJoinGeneration = main.resourceActivity.Generation
	main.resourceActivity.admit(primary.resourceJoinGeneration, core.Join.ServiceToken, core.Join.Identity.ConnectionIdentity)
	main.resourceActivity.prepare(primary.resourceJoinGeneration, core.Join.ServiceToken)
}

func TestParticipationFinalByteDoesNotPublishActivityCompletion(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "completion-boundary")
	_, _ = main.resourceActivity.selectActivity(guardianActivity)
	a := &activityInstance{kind: "guardian-intro"}
	main.activity = a
	primary, _ := admitGeneratedMissionForTest(t, main, "primary", guardianActivity)
	if err := primary.attachGeneratedMission(a.kind); err != nil {
		t.Fatal(err)
	}
	prepareMissionResourcesForTest(t, main, primary, a.kind)
	main.outbound = make(chan outboundBatch, 8)
	main.cryptoReady = true
	main.crypto = newSessionCryptoFromPlaintext(sessionPlaintext())
	main.conn = &storyPartialWriteConn{}
	fieldValue := int8(1)
	body, err := (bapwire.SelectedActivityDelta{Roster: &bapwire.ParticipationRoster{Unknown3D9: &fieldValue}}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	fields, err := selectedFieldSpans(body)
	if err != nil {
		t.Fatal(err)
	}
	var participation SchemaBitWriter
	copySchemaBits(&participation, body, fields[7].Start+1, fields[7].End)
	request := append([]byte{0x02, 0xbe}, participation.Bytes()...)
	if err := main.handleGenerated(ctx, Plaintext{Payload: request, Context: 41}); err != nil {
		t.Fatal(err)
	}
	var sawFinalByte bool
	for len(main.outbound) > 0 {
		batch := <-main.outbound
		for _, message := range batch.messages {
			if message.msgID != MsgResourceList {
				continue
			}
			list, err := ParseResourceListPayload(message.payload)
			if err != nil {
				t.Fatal(err)
			}
			for _, parent := range list.Parents {
				for _, child := range parent.Children {
					if child.Token != BAP7BTokenSelectedActivity {
						continue
					}
					fields, err := scanSelectedSchemaState(newBubbleReader(child.Body), SchemaSelectedCharacter, -1, 0, true)
					if err != nil {
						t.Fatal(err)
					}
					if fields[6].Present {
						t.Fatal("participation final byte published the activity completion edge")
					}
					if fields[7].Present {
						var report SchemaBitWriter
						copySchemaBits(&report, child.Body, fields[7].Start+1, fields[7].End)
						parsed, err := parseParticipationReport(report.Bytes(), bapwire.ClientBuildPS3)
						if err != nil {
							t.Fatal(err)
						}
						roster, err := parsed.roster(bapwire.ParticipationRoster{})
						if err != nil {
							t.Fatal(err)
						}
						sawFinalByte = sawFinalByte || roster.Unknown3D9 != nil && *roster.Unknown3D9 == 1
					}
				}
			}
		}
		if err := main.writeMessages(batch.messages); err != nil {
			t.Fatal(err)
		}
	}
	if !sawFinalByte || main.participationRoster.Unknown3D9 == nil || *main.participationRoster.Unknown3D9 != 1 || main.resourceActivity.Activity.Activated {
		t.Fatal("participation final byte was lost or converted into completion")
	}
}

func TestActivityCompletionReceiptRequiresWholeWriteAndExactAdmission(t *testing.T) {
	t.Parallel()
	a := &activityInstance{kind: "guardian-intro"}
	main := &Session{activity: a, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	primary := &Session{activity: a}
	prepareMissionResourcesForTest(t, main, primary, a.kind)
	connection := &storyPartialWriteConn{fail: true}
	main.conn = connection
	receipt, err := main.captureActivityCompletion(primary, a)
	if err != nil {
		t.Fatal(err)
	}
	message := outboundEncryptedMessage(MsgResourceList, 1, []byte{0, 0, 0, 0})
	message.activityCompletion = receipt
	if err := main.writeMessages([]outboundMessage{message}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("partial transport failure missing", err)
	}
	if main.resourceActivity.Activity.Activated {
		t.Fatal("partial write committed completion")
	}
	connection.fail = false
	old := primary.selectedCore
	replacement := *old
	primary.selectedCore = &replacement
	if err := main.writeMessages([]outboundMessage{message}); !errors.Is(err, errStoryStreamPending) {
		t.Fatal("old same-token admission was accepted", err)
	}
	if main.resourceActivity.Activity.Activated {
		t.Fatal("stale admission committed completion")
	}
	message.activityCompletion, err = main.captureActivityCompletion(primary, a)
	if err != nil {
		t.Fatal(err)
	}
	if err := main.writeMessages([]outboundMessage{message}); err != nil {
		t.Fatal(err)
	}
	if !main.resourceActivity.Activity.Activated || main.resourceActivity.prepare(main.resourceActivity.Generation, replacement.Join.ServiceToken) {
		t.Fatal("successful completion was lost to repeated preparation")
	}
	_, _ = main.resourceActivity.selectActivity(restorationActivity)
	if err := main.writeMessages([]outboundMessage{message}); !errors.Is(err, errStoryStreamPending) {
		t.Fatal("retired selection was accepted", err)
	}
}

type completionBlockedConn struct {
	net.Conn
	entered chan struct{}
	release chan struct{}
}

func (c *completionBlockedConn) Write(body []byte) (int, error) {
	close(c.entered)
	<-c.release
	return len(body), nil
}

func TestActivityCompletionLateWriteAfterWaiterCancellation(t *testing.T) {
	t.Parallel()
	for _, replace := range []bool{false, true} {
		name := "current"
		if replace {
			name = "same-token-replacement"
		}
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			a := &activityInstance{kind: "guardian-intro"}
			conn := &completionBlockedConn{entered: make(chan struct{}), release: make(chan struct{})}
			main := &Session{activity: a, conn: conn, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext()), outbound: make(chan outboundBatch, 1)}
			primary := &Session{activity: a}
			prepareMissionResourcesForTest(t, main, primary, a.kind)
			receipt, err := main.captureActivityCompletion(primary, a)
			if err != nil {
				t.Fatal(err)
			}
			message := outboundEncryptedMessage(MsgResourceList, 1, []byte{0, 0, 0, 0})
			message.activityCompletion = receipt
			waited := make(chan error, 1)
			go func() { waited <- main.enqueueBatchAndWait(ctx, []outboundMessage{message}) }()
			batch := nextStoryBatch(t, ctx, main)
			written := make(chan error, 1)
			writeDone := make(chan struct{})
			go func() { defer close(writeDone); written <- finishStoryBatch(main, batch) }()
			var release sync.Once
			t.Cleanup(func() { release.Do(func() { close(conn.release) }); <-writeDone })
			select {
			case <-conn.entered:
			case err := <-written:
				t.Fatal("writer failed before the transport boundary", err)
			case <-ctx.Done():
				t.Fatal("writer did not reach the transport boundary", ctx.Err())
			}
			cancel()
			waitErr := <-waited
			main.mu.Lock()
			early := main.resourceActivity.Activity.Activated
			main.mu.Unlock()
			if replace {
				primary.mu.Lock()
				next := *primary.selectedCore
				primary.selectedCore = &next
				primary.mu.Unlock()
			}
			release.Do(func() { close(conn.release) })
			writeErr := <-written
			if !errors.Is(waitErr, context.Canceled) || writeErr != nil || early {
				t.Fatal("blocked/canceled write boundary", waitErr, writeErr, early)
			}
			if main.resourceActivity.Activity.Activated == replace {
				t.Fatal("late receipt did not respect the exact admission")
			}
		})
	}
}

func (c *completionBlockedConn) SetWriteDeadline(time.Time) error { return nil }
