package bap

import (
	"context"
	"testing"
	"time"
)

func TestTowerDestinationCommitAndReleaseOrder(t *testing.T) {
	for _, commitFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "release-first", true: "commit-first"}[commitFirst], func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			s := &Session{server: &Server{}, outbound: make(chan outboundBatch, 8)}
			for _, row := range []SelectedAccountResponse{crossingResponse(t, 836, SASensorAuthUpdate), crossingResponse(t, 896, SAReplicateMembership)} {
				s.towerBubble.observe(row)
			}
			b := &s.towerBubble
			b.tower = true
			b.active = true
			b.snapshotSent = true
			b.current = &bubbleReference{Ordinal: 24, Hash: EmptyDefinitionHash, Index: 24, Kind: 0, Mode: 1}
			source := *b.current
			pending := &bubbleRelease{source: &source, timer: time.NewTimer(time.Hour)}
			defer pending.timer.Stop()
			mask := EntityAuthorityMask{SourceGroup: 1}
			mask.Entities[0] = 0x80
			pending.addEntityAuthorityMask(mask)
			b.pending = pending
			batches := make(chan []SelectedAccountResponse, 8)
			go func() {
				for {
					select {
					case <-ctx.Done():
						return
					case batch := <-s.outbound:
						var rows []SelectedAccountResponse
						for _, message := range batch.messages {
							row, err := ParseSelectedAccountResponse(message.payload)
							if err != nil {
								batch.done <- err
								return
							}
							rows = append(rows, row)
						}
						batches <- rows
						batch.done <- nil
					}
				}
			}()
			request := func(frame int, kind SelectedAccountKind, size ...int) []SelectedAccountResponse {
				t.Helper()
				req, err := ParseSelectedAccountRequest(crossingPacket(t, frame, 8, kind, size...))
				if err != nil {
					t.Fatal(err)
				}
				handled, err := s.handleTowerBubble(ctx, req, 0, 0)
				if !handled || err != nil {
					t.Fatal(handled, err)
				}
				select {
				case rows := <-batches:
					return rows
				case <-ctx.Done():
					t.Fatal(ctx.Err())
					return nil
				}
			}
			var release []SelectedAccountResponse
			if !commitFirst {
				if err := s.flushTowerBubbleRelease(ctx, pending); err != nil {
					t.Fatal(err)
				}
				release = <-batches
			}
			committed := request(1102, SAClientAuthoritativeDataUpdate, 22)
			if commitFirst {
				release = committed
			}
			if b.current.Index != 16 || b.pendingScene == nil || b.pending != nil {
				t.Fatal("destination was not retained pending purge")
			}
			if b.sensorOwners[3].enabled || !b.sensorOwners[2].enabled {
				t.Fatal("release withdrew destination instead of saved Plaza source")
			}
			if _, ok := selectedAccountResponseOfKind(release, 0x17); !ok {
				t.Fatal("missing source entity claim")
			}
			for _, row := range committed {
				if row.RowKind == SASensorAuthUpdate && len(row.Body) > 1000 {
					t.Fatal("destination initialized before purge")
				}
			}
			epoch := b.epoch
			if err := s.flushTowerBubbleRelease(ctx, pending); err != nil {
				t.Fatal(err)
			}
			if b.epoch != epoch {
				t.Fatal("stale callback advanced transition")
			}
			for attempt := range 2 {
				rows := request(1103, 0x1a)
				starts := 0
				for _, row := range rows {
					if row.RowKind != SASensorAuthUpdate || len(row.Body) < 1000 {
						continue
					}
					starts++
					records, err := readInitialSensorRecords(row.Body)
					if err != nil {
						t.Fatal(err)
					}
					for key := range records {
						if key.Key == 0x40aebf90 || key.Key == 0xf2d88bd0 {
							t.Fatal("crossing reset activity-wide state")
						}
					}
				}
				if starts != 1-attempt {
					t.Fatalf("purge %d initialized scene %d times", attempt, starts)
				}
			}
		})
	}
}
