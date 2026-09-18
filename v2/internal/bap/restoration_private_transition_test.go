package bap

import (
	"context"
	"encoding/hex"
	"fmt"
	"testing"
	"time"
)

func TestRestorationPrivateLoadingExplicitAndCoalesced(t *testing.T) {
	for _, role := range []int{1, 2} {
		for _, stages := range [][]byte{{2, 2, 3, 2, 3}, {3, 3}} {
			t.Run(fmt.Sprintf("role%d/%v", role, stages), func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				s := &Session{server: &Server{}, activity: &activityInstance{kind: "restoration"}, restorationSocket: role, outbound: make(chan outboundBatch, 8)}
				setup := loadSelectedAccountBurstFixtureForTest(t, mothyardsSourceSetup(role))
				s.noteSelectedAccountSetup(setup.CapturedRequestPayload, setup.CapturedRequestPayload)
				s.serviceToken = [8]byte{1, 2, 3, 4, 5, 6, 7, 8}
				s.restorationWire().global = []byte{1}
				s.lunarTransition.requested = &worldReference{bubbleReference: bubbleReference{Ordinal: 104, Index: 104, Hash: 0xd2fc7db9, Kind: 0}}
				previous := 0
				for _, stage := range stages {
					// N frames1450/1451 were this exact state2-only request. State3
					// changes only its final biased three-bit state value.
					payload, _ := hex.DecodeString("0000f1376a2dc72801000000150000000200000000a160")
					if stage == 3 {
						payload[len(payload)-1] = 0x80
					}
					req, err := ParseSelectedAccountRequest(payload)
					if err != nil {
						t.Fatal(err)
					}
					req.ServiceToken = s.serviceToken
					done := make(chan error, 1)
					go func() {
						ok, err := s.handleLunarTransition(ctx, req)
						if !ok && err == nil {
							err = fmt.Errorf("unhandled")
						}
						done <- err
					}()
					var rows []SelectedAccountResponse
					collecting := true
					for collecting {
						select {
						case batch := <-s.outbound:
							for _, m := range batch.messages {
								r, err := ParseSelectedAccountResponse(m.payload)
								if err != nil {
									t.Fatal(err)
								}
								rows = append(rows, r)
							}
							batch.done <- nil
						case err := <-done:
							if err != nil {
								t.Fatal(err)
							}
							collecting = false
						case <-ctx.Done():
							t.Fatal("handler did not finish")
						}
					}
					if int(stage) < previous {
						if s.lunarTransition.stage != previous || len(rows) != 0 {
							t.Fatal("stale state rewound admission or published old state")
						}
						continue
					}
					if s.lunarTransition.stage != int(stage) {
						t.Fatalf("stage=%d want%d", s.lunarTransition.stage, stage)
					}
					if len(rows) == 0 {
						t.Fatal("no acknowledgment")
					}
					for _, r := range rows {
						if r.ServiceToken != s.serviceToken {
							t.Fatal("captured token escaped")
						}
						if r.RowKind == SASensorAuthUpdate {
							t.Fatal("scene before ownership admission")
						}
					}
					// Explicit state2 and repeated states must end in a sparse live
					// state acknowledgment, never a replayed scene/identity/peer table.
					if stage == 2 || previous == int(stage) {
						last := rows[len(rows)-1]
						expected := towerBubbleState{revision: uint32(readMSBUintBits(last.Body, 1, 32)) - 1}
						state := int8(stage)
						want := expected.worldMembership(worldAuthority{State: &state})
						if last.RowKind != SAReplicateMembership || string(last.Body) != string(want) {
							t.Fatalf("bad state%d acknowledgment: %x", stage, last.Body)
						}
					}
					if previous == int(stage) && len(rows) != 1 {
						t.Fatalf("duplicate replayed %d rows", len(rows))
					}
					previous = int(stage)
				}
			})
		}
	}
}
