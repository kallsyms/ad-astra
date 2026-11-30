package bap

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// Observe the complete encrypted transport passed to the ordinary writer.
// A failed attempt is retained separately from its whole-write receipt.
type lastRitesTravelConn struct {
	storyPartialWriteConn
	mu       sync.Mutex
	key      []byte
	nonce    []byte
	failLoad bool
	loads    [][]SelectedAccountResponse
}

func (conn *lastRitesTravelConn) Write(data []byte) (int, error) {
	conn.mu.Lock()
	defer conn.mu.Unlock()
	reader := bytes.NewReader(data)
	var rows []SelectedAccountResponse
	for reader.Len() != 0 {
		frame, err := ReadFrame(reader, defaultMaxBody)
		if err != nil {
			return 0, err
		}
		plain := frame.Body
		if frame.Kind == FrameKindEncrypted {
			if len(plain) < bapGCMTagSize {
				return 0, fmt.Errorf("short encrypted travel frame")
			}
			plain, err = bapwire.OpenClientFrame(conn.key, conn.nonce, plain[:bapGCMTagSize], plain[bapGCMTagSize:])
			if err != nil {
				return 0, err
			}
		} else if frame.Kind != FrameKindClear {
			return 0, fmt.Errorf("unsupported travel transport kind")
		}
		message, err := ParsePlaintext(plain)
		if err != nil {
			return 0, err
		}
		if message.ID != MsgSelectedAccountResp {
			continue
		}
		row, err := ParseSelectedAccountResponse(message.Payload)
		if err != nil {
			return 0, err
		}
		row.Context = message.Context
		rows = append(rows, row)
	}
	if len(rows) == 2 && rows[0].RowKind == SAGlobalActivityState && rows[1].RowKind == SAReplicateMembership {
		membership, ok := decodeTowerMembership(rows[1].Body)
		if !ok {
			return 0, fmt.Errorf("invalid travel membership")
		}
		load, err := ParseMembershipLoadState(membership.Load)
		if err != nil {
			return 0, err
		}
		if load.Goal.Index == 32 {
			conn.loads = append(conn.loads, rows)
			if conn.failLoad {
				return len(data) / 2, io.ErrClosedPipe
			}
		}
	}
	return len(data), nil
}

func (conn *lastRitesTravelConn) attempts() [][]SelectedAccountResponse {
	conn.mu.Lock()
	defer conn.mu.Unlock()
	return append([][]SelectedAccountResponse(nil), conn.loads...)
}

func lastRitesObserveTravel(trial lastRitesInputTrial, fail bool) *lastRitesTravelConn {
	trial.primary.mu.Lock()
	defer trial.primary.mu.Unlock()
	conn := &lastRitesTravelConn{key: bytes.Clone(trial.primary.crypto.key),
		nonce: bytes.Clone(trial.primary.crypto.txNonce), failLoad: fail}
	trial.primary.conn = conn
	return conn
}

func lastRitesExitRequest(t *testing.T, trial lastRitesInputTrial, character uint64, serial uint32) SelectedAccountRequest {
	t.Helper()
	var payload SchemaBitWriter
	if err := (SensorIncidentHeader{Serial: serial, Subject: IncidentSubject{Kind: 1, Key: character}}).write(&payload); err != nil {
		t.Fatal(err)
	}
	if err := (SensorIncidentPlayer{CharacterKey: character}).write(&payload); err != nil {
		t.Fatal(err)
	}
	if err := (SensorReference{lastRitesMission, 29, 39}).write(&payload); err != nil {
		t.Fatal(err)
	}
	payload.WriteUint(0, 32)
	body, err := (StoryIncident{Events: []uint16{2665}, Payload: payload.Bytes()}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return NewSelectedAccountRequest(trial.primary.serviceToken, SAIncident, body, 0)
}

func TestLastRitesActualExitRequestsLensWithFrozenWholeWriteRetry(t *testing.T) {
	t.Parallel()
	trial := newLastRitesAbyssInputTrial(t)
	core, activity := trial.core, trial.activity
	if core.Load.Goal.Index == 32 || trial.primary.towerBubble.current.Index != 0 ||
		activity.game.Snapshot().State["abyssExited"] == true {
		t.Fatal("cold admission requested Lens before its exit", core.Load)
	}
	conn := lastRitesObserveTravel(trial, true)
	request := lastRitesExitRequest(t, trial, core.Join.Identity.CharacterKey, 501)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if err := trial.primary.handleGeneratedStory(ctx, request); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("actual exit did not reach the failed Lens transport", err)
	}
	state := activity.game.Snapshot()
	if state.State["abyssExited"] != true || state.State["lensEntered"] == true || state.State["scene"] != "abyss" ||
		len(state.Pending) != 1 || !core.MissionPublishing || trial.primary.towerBubble.current.Index != 0 {
		t.Fatal("partial travel fabricated arrival or lost its earned pending effect", state)
	}
	attempts := conn.attempts()
	if len(attempts) != 1 {
		t.Fatal("actual exit omitted the complete global/membership travel pair", len(attempts))
	}
	first := attempts[0]
	global, err := ParseGlobalActivityState(first[0].Body)
	if err != nil || global.ReferenceIndex != 32 || global.ReferenceHash != EmptyDefinitionHash {
		t.Fatal("travel global did not select the declared Lens/default insertion", global, err)
	}
	membership, ok := decodeTowerMembership(first[1].Body)
	load, err := ParseMembershipLoadState(membership.Load)
	if !ok || err != nil || load.GoalPhase != 2 || load.Goal.Index != 32 || load.Goal.Hash != EmptyDefinitionHash {
		t.Fatal("travel membership omitted the typed Lens request", load, err)
	}
	conn.mu.Lock()
	conn.failLoad = false
	conn.mu.Unlock()
	if err := activity.drain(ctx); err != nil {
		t.Fatal(err)
	}
	attempts = conn.attempts()
	if len(attempts) != 2 {
		t.Fatal("retry omitted or repeated the original travel", len(attempts))
	}
	for index, row := range first {
		if !bytes.Equal(row.Body, attempts[1][index].Body) || row.Context != attempts[1][index].Context {
			t.Fatal("partial-write retry regenerated the load body or context")
		}
	}
	if core.MissionPublishing || len(activity.game.Snapshot().Pending) != 0 || trial.primary.towerBubble.current.Index != 0 {
		t.Fatal("successful whole write retained pending ownership or manufactured Current32")
	}
	trial.advance(request)
	if len(conn.attempts()) != 2 {
		t.Fatal("duplicate owned exit replayed travel")
	}
	trial.current(32, 4)
	player := core.primaryPlayerSensorKey()
	trial.advance(startupPlayerSensorRequest(t, trial.join, player, 4, 3, true, false))
	if activity.game.Snapshot().State["scene"] != "abyss" || activity.game.Snapshot().State["lensEntered"] == true {
		t.Fatal("actual Lens Ready-only granted gameplay")
	}
	trial.advance(startupPlayerSensorRequest(t, trial.join, player, 4, 4, true, true))
	state = activity.game.Snapshot()
	if state.State["scene"] != "lens" || state.State["phase"] != "key" || state.State["lensEntered"] != true ||
		state.State["huskDelivered"] == true || state.State["coffinScanned"] == true || state.State["completed"] == true {
		t.Fatal("fresh actual Lens Started omitted admission or manufactured future credit", state)
	}
	if !core.MissionAuthority[StorySensorKey{lastRitesMission, 4, 30}].(ObjectInitialState).Enabled {
		t.Fatal("fresh actual Lens Started omitted the source Husk")
	}
}

func TestLastRitesExitTravelRejectsForeignAndReadyOnlyOccurrences(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"foreign character", "Ready only"} {
		t.Run(name, func(t *testing.T) {
			trial := newLastRitesAbyssAdmissionTrial(t, name != "Ready only")
			character := trial.core.Join.Identity.CharacterKey
			if name == "foreign character" {
				character++
			}
			conn := lastRitesObserveTravel(trial, false)
			before := trial.core.Load.Marshal()
			trial.advance(lastRitesExitRequest(t, trial, character, 502))
			if len(conn.attempts()) != 0 || !bytes.Equal(trial.core.Load.Marshal(), before) ||
				trial.activity.game.Snapshot().State["abyssExited"] == true {
				t.Fatal("unowned or unready exit requested Lens")
			}
		})
	}
}
