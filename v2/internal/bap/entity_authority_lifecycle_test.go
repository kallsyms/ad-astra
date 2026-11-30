package bap

import (
	"context"
	"errors"
	"testing"
)

func TestEntityAuthorityLifecycle(t *testing.T) {
	t.Parallel()
	for _, tower := range []bool{false, true} {
		name := "private"
		if tower {
			name = "tower"
		}
		t.Run(name, func(t *testing.T) {
			s, send, _, _ := authorityTestSession(t, tower)
			b := &s.towerBubble
			abandoned := authorityTestBody(3, 1, true)
			rows := send(0x19, abandoned)
			if len(rows) != 1 || rows[0].RowKind != 0x17 || rows[0].Body[0] != 1 || b.handoff || b.current.Ordinal != 24 {
				t.Fatal("standalone abandonment borrowed current membership", rows)
			}
			if rows := send(0x19, abandoned); len(rows) != 0 {
				t.Fatal("duplicate abandonment republished")
			}
			rows = send(0x20, authorityTestBody(3, 0, false))
			if len(rows) != 2 || rows[0].RowKind != SASensorAuthUpdate || rows[1].RowKind != SAReplicateMembership || b.purgeReceived || b.current.Ordinal != -1 {
				t.Fatal("empty abdication lost its earlier source claim or withdrawal")
			}
			send(0x1a, authorityTestPurge(1))
			epoch := b.epoch
			var current SchemaBitWriter
			current.WriteBit(true)
			writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: 16, Ordinal: 16, Hash: EmptyDefinitionHash}}})
			rows = send(SAClientAuthoritativeDataUpdate, current.Bytes())
			if !b.purgeReceived || b.pendingScene != nil || b.current.Index != 16 || b.sensorReleased != ([65]bool{}) {
				t.Fatal("purge/current did not complete source ownership handoff")
			}
			if len(rows) == 0 {
				t.Fatal("destination publication absent")
			}
			rows = send(0x19, authorityTestBody(3, 3, true))
			if len(rows) != 1 || rows[0].RowKind != 0x17 || rows[0].Body[0] != epoch || rows[0].Body[1] != 2 || !b.purgeReceived || b.pendingScene != nil || b.current.Ordinal != 16 {
				t.Fatal("late source delta restarted a completed destination or replayed old bits")
			}
			// A distinct map namespace must not lose an overlapping entity bit.
			rows = send(0x19, authorityTestBody(2, 2, true))
			if len(rows) != 1 || rows[0].Body[1] != 2 || b.handoff {
				t.Fatal("source namespaces merged")
			}
			// Re-entering map 3 creates a new source lifetime. Immediate source
			// reacquisition above did not: its late fragment still omitted bit 1.
			current = SchemaBitWriter{}
			current.WriteBit(true)
			writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: 24, Ordinal: 24, Hash: EmptyDefinitionHash}}})
			send(SAClientAuthoritativeDataUpdate, current.Bytes())
			rows = send(0x20, authorityTestBody(3, 1, false))
			if len(rows) != 3 || rows[2].RowKind != 0x17 || rows[2].Body[1] != 1 || b.current.Ordinal != -1 {
				t.Fatal("revisited source suppressed a new lifetime")
			}
		})
	}
}

func TestEntityAuthorityZeroMaskAndFailedDelivery(t *testing.T) {
	t.Parallel()
	for _, tower := range []bool{false, true} {
		name := "private"
		if tower {
			name = "tower"
		}
		t.Run(name, func(t *testing.T) {
			s, send, delivered, fail := authorityTestSession(t, tower)
			b := &s.towerBubble
			if rows := send(0x20, authorityTestBody(4, 0, false)); len(rows) != 0 || b.handoff || b.current.Ordinal != 24 {
				t.Fatal("unowned empty admission report withdrew Current")
			}
			owner := b.sensorOwners[3]
			b.sensorOwners[3].enabled = false
			if rows := send(0x20, authorityTestBody(3, 0, false)); len(rows) != 0 || b.handoff || b.current.Ordinal != 24 {
				t.Fatal("matching unowned reference withdrew membership")
			}
			b.sensorOwners[3] = owner
			fail <- errors.New("injected transport failure")
			req := NewSelectedAccountRequest([8]byte{}, 0x20, authorityTestBody(3, 1, false), 0)
			var err error
			if tower {
				_, err = s.handleTowerBubble(context.Background(), req, 0, 0)
			} else {
				_, err = s.handlePrivateBubble(context.Background(), req, req.Body, authorityTestScene)
			}
			if err == nil {
				t.Fatal("delivery failure was ignored")
			}
			<-delivered
			if b.handoff || b.current.Ordinal != 24 || !b.sensorOwners[3].enabled || b.epoch != 0 {
				t.Fatal("failed write committed membership or ownership")
			}
			if release := b.entityReleases[3]; release != nil && (release.withdrawn || release.claimed != ([entityMaskBytes]byte{})) {
				t.Fatal("failed claim suppressed retry")
			}
			rows := send(0x20, authorityTestBody(3, 0, false))
			if len(rows) != 1 || rows[0].RowKind != SASensorAuthUpdate || !b.handoff || !b.purgeReceived || b.current.Ordinal != 24 || b.epoch != 0 {
				t.Fatal("real empty abdication waited for a nonexistent entity purge")
			}
			if rows := send(0x20, authorityTestBody(3, 0, false)); len(rows) != 0 {
				t.Fatal("empty duplicate repeated withdrawal")
			}
		})
	}
}

func authorityTestBody(source, first byte, abandon bool) []byte {
	body := make([]byte, 1+entityMaskBytes)
	body[0], body[1] = source, first
	if abandon {
		body = append(body, 0x80)
	}
	return body
}

func authorityTestScene(bubbleReference) ([]byte, error) {
	return (SensorStreamStatus{}).Marshal(), nil
}

func authorityTestSession(t *testing.T, tower bool) (*Session, func(SelectedAccountKind, []byte) []SelectedAccountResponse, chan []SelectedAccountResponse, chan error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	s := &Session{outbound: make(chan outboundBatch, 8)}
	b := &s.towerBubble
	*b = towerBubbleState{tower: tower, active: true, snapshotSent: true, sensorOwner: 1, current: &bubbleReference{Index: 24, Ordinal: 24, Hash: EmptyDefinitionHash}}
	b.sensorOwners[2] = bubbleSensorOwner{enabled: true, owner: 1, generation: 1}
	b.sensorOwners[3] = bubbleSensorOwner{enabled: true, owner: 1, generation: 1}
	delivered := make(chan []SelectedAccountResponse, 8)
	fail := make(chan error, 1)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case batch := <-s.outbound:
				var rows []SelectedAccountResponse
				var err error
				for _, message := range batch.messages {
					row, parseErr := ParseSelectedAccountResponse(message.payload)
					if parseErr != nil {
						err = parseErr
						break
					}
					rows = append(rows, row)
				}
				select {
				case err = <-fail:
				default:
				}
				delivered <- rows
				batch.done <- err
			}
		}
	}()
	send := func(kind SelectedAccountKind, body []byte) []SelectedAccountResponse {
		t.Helper()
		req := NewSelectedAccountRequest([8]byte{}, kind, body, 0)
		var handled bool
		var err error
		if tower {
			handled, err = s.handleTowerBubble(ctx, req, 0, 0)
		} else {
			handled, err = s.handlePrivateBubble(ctx, req, body, authorityTestScene)
		}
		if !handled || err != nil {
			t.Fatalf("kind %x handled=%v: %v", kind, handled, err)
		}
		select {
		case rows := <-delivered:
			return rows
		default:
			return nil
		}
	}
	return s, send, delivered, fail
}

func TestEntityAuthorityPurgeKeepsOtherSourcePending(t *testing.T) {
	t.Parallel()
	s, send, _, _ := authorityTestSession(t, false)
	b := &s.towerBubble
	b.epoch = 254
	send(0x19, authorityTestBody(3, 3, true))
	send(0x19, authorityTestBody(2, 4, true))
	rows := send(0x1a, authorityTestPurge(4))
	if b.epoch != 0 || readMSBUintBits(rows[0].Body, 3, 8) != 0 {
		t.Fatal("purge epoch did not wrap as native byte arithmetic")
	}
	send(0x20, authorityTestBody(3, 0, false))
	if b.purgeReceived {
		t.Fatal("unrelated source purge acknowledged this source's pending claim")
	}
	// One first-claim entity may be handled locally. The reported purge of
	// the other establishes this source's readiness without demanding both.
	send(0x1a, authorityTestPurge(1))
	if !b.purgeReceived || b.epoch != 1 {
		t.Fatal("partial first-claim purge did not acknowledge its source")
	}
	rows = send(0x19, authorityTestBody(3, 8, true))
	if len(rows) != 1 || rows[0].Body[0] != 1 || !b.purgeReceived {
		t.Fatal("late contribution froze the old epoch or reopened readiness")
	}
}

func authorityTestPurge(first byte) []byte {
	var w SchemaBitWriter
	w.WriteUint(3, 3)
	w.WriteUint(uint64(first), 8)
	for range entityMaskBytes - 1 {
		w.WriteUint(0, 8)
	}
	return w.Bytes()
}

func TestEntityAuthorityEmptyInitialLoadWithoutCurrent(t *testing.T) {
	t.Parallel()
	s, send, _, _ := authorityTestSession(t, false)
	b := &s.towerBubble
	b.current = nil
	rows := send(0x20, authorityTestBody(3, 0, false))
	if len(rows) != 1 || rows[0].RowKind != SASensorAuthUpdate || b.current != nil || b.sensorOwners[3].enabled || !b.purgeReceived {
		t.Fatal("owned initial map required a fabricated membership source or entity purge")
	}
	var current SchemaBitWriter
	current.WriteBit(true)
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: 24, Ordinal: 24, Hash: EmptyDefinitionHash}}})
	rows = send(SAClientAuthoritativeDataUpdate, current.Bytes())
	maps, scenes := 0, 0
	for _, row := range rows {
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		if row.Body[1]&0x80 != 0 {
			maps++
		} else {
			scenes++
		}
	}
	if maps != 1 || scenes != 1 || !b.sensorOwners[3].enabled || b.sensorOwners[3].generation != 2 || b.current.Ordinal != 24 {
		t.Fatal("committed Current did not reacquire the original source map and initialize its scene")
	}
}

func TestEntityAuthorityEmptyAbdicationThenEntities(t *testing.T) {
	t.Parallel()
	for _, abandon := range []bool{false, true} {
		name := "abdication"
		if abandon {
			name = "abandonment"
		}
		t.Run(name, func(t *testing.T) {
			s, send, _, _ := authorityTestSession(t, false)
			b := &s.towerBubble
			rows := send(0x20, authorityTestBody(3, 0, false))
			if len(rows) != 1 || rows[0].RowKind != SASensorAuthUpdate || b.current.Ordinal != 24 {
				t.Fatal("empty abdication incorrectly withdrew membership")
			}
			kind := SelectedAccountKind(0x20)
			if abandon {
				kind = 0x19
			}
			rows = send(kind, authorityTestBody(3, 1, abandon))
			if len(rows) != 2 || rows[0].RowKind != SAReplicateMembership || rows[1].RowKind != 0x17 || b.current.Ordinal != -1 || b.purgeReceived {
				t.Fatal("earlier map withdrawal erased ownership evidence for the nonempty handoff")
			}
			if rows := send(kind, authorityTestBody(3, 1, abandon)); len(rows) != 0 {
				t.Fatal("repeated entity fragment repeated membership withdrawal")
			}
		})
	}
}

func TestEntityAuthoritySliceChangeKeepsMapLifetime(t *testing.T) {
	t.Parallel()
	s, send, _, _ := authorityTestSession(t, false)
	send(0x19, authorityTestBody(3, 1, true))
	var current SchemaBitWriter
	current.WriteBit(true)
	// The low three bits select a slice, not an authority generation.
	writeWorldDelta(&current, worldAuthority{Current: &worldReference{bubbleReference: bubbleReference{Index: 25, Ordinal: 25, Hash: EmptyDefinitionHash}}})
	send(SAClientAuthoritativeDataUpdate, current.Bytes())
	epoch := s.towerBubble.epoch
	if rows := send(0x19, authorityTestBody(3, 1, true)); len(rows) != 0 || s.towerBubble.epoch != epoch {
		t.Fatal("same-map slice change replayed the source claim")
	}
}

func TestEntityAuthorityAndSceneResetQueueOrder(t *testing.T) {
	t.Parallel()
	for _, resetFirst := range []bool{false, true} {
		name := "claim-first"
		if resetFirst {
			name = "reset-first"
		}
		t.Run(name, func(t *testing.T) {
			s := &Session{outbound: make(chan outboundBatch, 2), selectedCoreOwned: true, restorationSocket: 1}
			a := &activityInstance{kind: "devils-lair"}
			s.activity = a
			a.sockets[0] = s
			b := &s.towerBubble
			*b = towerBubbleState{sensorOwner: 1, current: &bubbleReference{Index: 24, Ordinal: 24}}
			b.sensorOwners[3] = bubbleSensorOwner{enabled: true, owner: 1, generation: 1}
			result := make(chan error, 2)
			claim := func() {
				req := NewSelectedAccountRequest([8]byte{}, 0x20, authorityTestBody(3, 1, false), 0)
				handled, err := s.handleGeneratedCheckpointControl(context.Background(), req)
				if !handled && err == nil {
					err = errors.New("strike control did not own release")
				}
				result <- err
			}
			reset := func() {
				// Checkpoint reconstruction owns activity.mu through its
				// state/queue/delivery transaction, as does the real release
				// route. This minimal reset isolates that shared boundary.
				a.mu.Lock()
				defer a.mu.Unlock()
				s.mu.Lock()
				b.sensorEpoch++
				b.epoch = 8
				b.entityReleases = nil
				b.sensorReleased = [65]bool{}
				b.claimEpochStarted = false
				b.sensorOwners[3] = bubbleSensorOwner{enabled: true, owner: 1, generation: 2}
				b.current = &bubbleReference{Index: 24, Ordinal: 24}
				row := b.sensorResponse([8]byte{}, (SensorStreamStatus{}).Marshal())
				s.mu.Unlock()
				result <- s.sendSelectedAccountResponsesAndWait(context.Background(), []SelectedAccountResponse{row})
			}
			if resetFirst {
				go reset()
			} else {
				go claim()
			}
			first := <-s.outbound
			if resetFirst {
				go claim()
			} else {
				go reset()
			}
			// The second operation cannot acquire the shared lifecycle lock
			// and queue before the first writer acknowledges its whole batch.
			if a.mu.TryLock() {
				a.mu.Unlock()
				t.Fatal("publication released lifecycle ownership before write completion")
			}
			select {
			case <-s.outbound:
				t.Fatal("reset and old-scene claim interleaved")
			default:
			}
			first.done <- nil
			second := <-s.outbound
			second.done <- nil
			for range 2 {
				if err := <-result; err != nil {
					t.Fatal(err)
				}
			}
			claimBatch := first
			wantEpoch := byte(1)
			if resetFirst {
				claimBatch = second
				wantEpoch = 9
			}
			found := false
			for _, message := range claimBatch.messages {
				row, err := ParseSelectedAccountResponse(message.payload)
				if err != nil {
					t.Fatal(err)
				}
				if row.RowKind == 0x17 {
					found = true
					if row.Body[0] != wantEpoch {
						t.Fatal("claim used the wrong scene's live epoch")
					}
				}
			}
			if !found || b.sensorEpoch != 1 || b.sensorOwners[3].generation != 2 {
				t.Fatal("ordered publication lost claim or replaced the new lifetime")
			}
		})
	}
}

func TestEntityAuthorityPreparedBeforeSceneRetirementIsSilent(t *testing.T) {
	t.Parallel()
	s := &Session{outbound: make(chan outboundBatch, 1)}
	b := &s.towerBubble
	value := EntityAuthorityMask{SourceMapSlot: 3}
	value.Entities[0] = 1
	next, rows := b.prepareEntityAuthority([8]byte{}, value, false)
	b.sensorEpoch++
	if err := s.publishEntityAuthority(context.Background(), b, nil, next, rows); err != nil {
		t.Fatal(err)
	}
	select {
	case <-s.outbound:
		t.Fatal("retired scene claim entered the new scene's queue")
	default:
	}
	if b.entityReleases != nil {
		t.Fatal("retired scene bookkeeping committed")
	}
}
