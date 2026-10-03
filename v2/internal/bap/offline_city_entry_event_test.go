//go:build offlineaudit

package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
	"testing/synctest"
)

// This starts at the earlier published membership boundary, not at C03. The
// event seed is genuinely unknown and remains freshly generated. Its 32 bits
// are an explicit equality gap; all remaining original payload bits are compared
// without rewriting either payload. No target data enters the producer.
func TestOfflineCityEntryFromPublishedMember(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		path, err := resolveRepoRelativePath(cityArrivalSource)
		if err != nil {
			t.Fatal(err)
		}
		// The first event precedes all lifetime/player snapshots. C03 and the
		// authored admission initialize its roster; no later snapshot is used.
		var prior startupAuditPrior
		for _, frame := range startupAuditConnectionFrames(t, path, 2, 3518) {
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
				prior.join, err = ParseSelectedAccountJoin(request.Body)
				if err != nil {
					t.Fatal(err)
				}
				prior.token = request.ServiceToken
			}
		}
		if prior.join.Identity.CharacterKey == 0 {
			t.Fatal("missing preceding join")
		}
		var generated []SelectedAccountResponse
		s, _, ctx := startupSessionWithJoin(t, cityArrivalActivity, prior.token, prior.join, func(batch outboundBatch) {
			generated = append(generated, feedbackBatchRows(t, batch)...)
		})
		a := &activityInstance{kind: "city-arrival"}
		a.sockets[0] = s
		s.activity, s.restorationSocket, s.serviceToken = a, 1, prior.token
		defer s.retireSelectedAccountCore()
		restoreCityPhaseAuditPrior(t, s, path, prior, 3546)
		core := s.selectedCore
		// The earlier3538 membership receipt is the declared entry boundary.
		// Recover its delta independently, after the full earlier prefix above.
		var prepared selectedAccountPreparedPublication
		for _, frame := range startupAuditConnectionFrames(t, path, 2, 3538) {
			if frame.Order != 3538 || frame.ID != MsgSelectedAccountResp {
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
			if row.RowKind == SAReplicateMembership {
				membership, ok := decodeTowerMembership(row.Body)
				if !ok {
					t.Fatal("earlier membership")
				}
				prepared.data.membership = &membership
			}
		}
		prepared.data.membership = resourcePointer(cloneMembershipDelta(core.Membership))
		if err := core.prepareActivityPlayerEntry(&prepared); err != nil {
			t.Fatal(err)
		}
		if prepared.playerEntry == nil {
			t.Fatal("earlier membership did not establish private entry")
		}
		core.noteActivityEntryMembership(&prepared)
		if err := s.resumeStartupAfterLoad(ctx, core); err != nil {
			t.Fatal(err)
		}
		if len(generated) != 1 {
			t.Fatal("entry stage rows", len(generated))
		}
		// First target read follows the actual stage write.
		frame := loadFixtureBAPFrameForTest(t, cityArrivalSource, MsgSelectedAccountResp, 3546)
		want, err := ParseSelectedAccountResponse(frame.Payload)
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
		if got.Context != frame.Context || got.ServiceToken != want.ServiceToken || got.RowKind != want.RowKind || len(g.Events) != 1 || len(w.Events) != 1 || g.Events[0] != w.Events[0] || g.Arguments != nil || w.Arguments != nil || len(g.Payload) != 58 || len(w.Payload) != 58 {
			t.Fatal("entry framing/envelope differs")
		}
		if !bytes.Equal(g.Payload[4:], w.Payload[4:]) {
			t.Fatal("entry payload after unknown initial serial differs")
		}
		t.Logf("entry response context%d: envelope and431 remaining payload bits plus padding exact; initial32-bit serial generated%x target%x remains unknown, no complete-row claim", got.Context, g.Payload[:4], w.Payload[:4])
	})
}
