//go:build offlineaudit

package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
	"testing/synctest"
)

// This declares the earlier published member as the receipt boundary. The
// initial event serial remains live randomness; its unknown32 bits are excluded
// explicitly. No target row is read before the actual event write completes.
func TestOfflineActivityEntryFromPublishedMember(t *testing.T) {
	for _, sample := range []struct {
		name, source       string
		connection, target int
		selection          DirectorSelection
	}{
		{"guardian", guardianSource, 1, 525, guardianActivity},
		{"strike", "captures/ps3/analysis/20260914-strike-matchmaking/devils-lair-startup.jsonl", 2, 1778, devilsLairActivity},
		{"restoration", restorationFixtureSource, 2, 1950, restorationActivity},
		{"dark", restorationFixtureSource, 9, 44785, darkWithinActivity},
		{"warmind", restorationFixtureSource, 13, 54911, warmindActivity},
		{"venus", "captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl", 2, 13849, venusIshtarActivity},
		{"patrol", "captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl", 10, 13546, cosmodromePatrolActivity},
		{"tower", "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl", 1, 311, towerActivity},
	} {
		t.Run(sample.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				path, err := resolveRepoRelativePath(sample.source)
				if err != nil {
					t.Fatal(err)
				}
				prefix := startupAuditConnectionFrames(t, path, sample.connection, sample.target-1)
				var join SelectedAccountJoin
				var token [8]byte
				for _, frame := range prefix {
					if frame.ID != MsgSelectedAccountReq {
						continue
					}
					payload, err := hex.DecodeString(frame.PayloadHex)
					if err != nil {
						t.Fatal(err)
					}
					request, err := ParseSelectedAccountRequest(payload)
					if err != nil {
						t.Fatal(err)
					}
					if request.Kind == SAJoinRequest {
						join, err = ParseSelectedAccountJoin(request.Body)
						if err != nil {
							t.Fatal(err)
						}
						token = request.ServiceToken
					}
				}
				if join.Identity.CharacterKey == 0 {
					t.Fatal("missing admitted prefix identity")
				}
				var generated []SelectedAccountResponse
				s, _, ctx := startupSessionWithJoin(t, sample.selection, token, join, func(batch outboundBatch) {
					generated = append(generated, feedbackBatchRows(t, batch)...)
				})
				defer s.retireSelectedAccountCore()
				s.serviceToken = token // Earlier admitted C03, not comparison target.
				core := s.selectedCore
				core.Membership = towerMembership{}
				var binding *towerMembership
				for _, frame := range prefix {
					if frame.ID != MsgSelectedAccountResp {
						continue
					}
					payload, err := hex.DecodeString(frame.PayloadHex)
					if err != nil {
						t.Fatal(err)
					}
					row, err := ParseSelectedAccountResponse(payload)
					if err != nil {
						t.Fatal(err)
					}
					row.Context = frame.Context
					s.towerBubble.observe(row)
					if row.RowKind != SAReplicateMembership {
						continue
					}
					delta, ok := decodeTowerMembership(row.Body)
					if !ok {
						t.Fatal("prior member decode")
					}
					core.mergeMembership(delta)
					group, ok := core.localMembershipGroup()
					if !ok {
						continue
					}
					authority := delta.Slots[group].Authority
					if authority != nil && authority.Identity[3] == join.ServiceToken {
						binding = resourcePointer(cloneMembershipDelta(delta))
					}
				}
				if binding == nil {
					t.Fatal("missing earlier published service binding")
				}
				prepared := &selectedAccountPreparedPublication{data: selectedAccountPublicationData{membership: binding}}
				prepared.data.membership = resourcePointer(cloneMembershipDelta(core.Membership))
				if err := core.prepareActivityPlayerEntry(prepared); err != nil {
					t.Fatal(err)
				}
				if prepared.playerEntry == nil {
					t.Fatal("published binding did not establish entry")
				}
				core.noteActivityEntryMembership(prepared)
				if err := s.flushSelectedAccountPublication(ctx, core); err != nil {
					t.Fatal(err)
				}
				if len(generated) != 1 {
					t.Fatal("entry row count", len(generated))
				}
				target := loadFixtureBAPFrameForTest(t, sample.source, MsgSelectedAccountResp, sample.target)
				want, err := ParseSelectedAccountResponse(target.Payload)
				if err != nil {
					t.Fatal(err)
				}
				got := generated[0]
				g, err := DecodeStoryIncident(got.Body)
				if err != nil {
					t.Fatal(err)
				}
				w, err := DecodeStoryIncident(want.Body)
				if err != nil {
					t.Fatal(err)
				}
				if got.Context != target.Context || got.ServiceToken != want.ServiceToken || got.RowKind != want.RowKind || len(g.Events) != 1 || len(w.Events) != 1 || g.Events[0] != w.Events[0] || g.Arguments != nil || w.Arguments != nil || len(g.Payload) != 58 || len(w.Payload) != 58 {
					t.Fatalf("entry envelope/context differs: context%d/%d", got.Context, target.Context)
				}
				if !bytes.Equal(g.Payload[4:], w.Payload[4:]) {
					gotEvent, _ := DecodeActivityPlayerIncident(g.Payload)
					wantEvent, _ := DecodeActivityPlayerIncident(w.Payload)
					t.Fatalf("entry fields differ: got%+v want%+v", gotEvent, wantEvent)
				}
				t.Logf("context%d envelope and431 non-serial payload bits plus padding exact; initial32-bit serial excluded, published-member boundary only", got.Context)
			})
		})
	}
}
