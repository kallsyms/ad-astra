//go:build offlineaudit

package bap

import (
	"bytes"
	"encoding/hex"
	"testing"
	"testing/synctest"
	"time"
)

// Actual C24/C15 input follows typed state before3680. The selected-account
// coordinator's complete write is the boundary; the later main-stream history41
// obligation remains pending and is not an input to this selected-stream oracle.
func TestOfflineCityResultOperationFromPriorState(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		path, err := resolveRepoRelativePath(cityArrivalSource)
		if err != nil {
			t.Fatal(err)
		}
		prior := readStartupAuditPrior(t, path, 2, 3680)
		var generated []SelectedAccountResponse
		s, _, ctx := startupSessionWithJoin(t, cityArrivalActivity, prior.token, prior.join, func(batch outboundBatch) {
			generated = append(generated, feedbackBatchRows(t, batch)...)
		})
		a := &activityInstance{kind: "city-arrival"}
		a.sockets[0] = s
		s.activity, s.restorationSocket, s.serviceToken = a, 1, prior.token
		defer s.retireSelectedAccountCore()
		restoreCityPhaseAuditPrior(t, s, path, prior, 3680)
		s.selectedCore.City.CompletionPublished = false
		t.Logf("prior City phase%d applied load%+v", s.selectedCore.City.Phase, s.selectedCore.Load)
		for _, request := range guardianChronologyRequests(t, path, 2, 3680) {
			if err := s.handleSelectedAccount(ctx, request); err != nil {
				t.Fatal(err)
			}
		}
		queued, err := s.queueSelectedAccountPublication(ctx, s.selectedCore, nil)
		if err != nil || queued == nil {
			t.Fatal("result coordinator", err)
		}
		select {
		case err := <-queued.done:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("result operation write timed out")
		}
		t.Logf("prepared load%+v applied%v phase%d events%d", queued.prepared.data.load, queued.prepared.loadPrepared, s.selectedCore.City.Phase, len(queued.prepared.events))
		for _, row := range queued.prepared.rows {
			t.Logf("prepared kind%02x bytes%d", row.RowKind, len(row.Body))
		}
		var expected []SelectedAccountResponse
		for _, frame := range startupAuditConnectionFrames(t, path, 2, 3683) {
			if frame.Order <= 3680 || frame.ID != MsgSelectedAccountResp {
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
			expected = append(expected, row)
		}
		if len(generated) != len(expected) || len(expected) != 5 {
			t.Fatal("result operation counts", len(generated), len(expected))
		}
		for i, row := range generated {
			want := expected[i]
			equal := row.Context == want.Context && bytes.Equal(row.Marshal(), want.Marshal())
			t.Logf("result row%d kind%02x/%02x context%d/%d bytes%d/%d exact%v", i, row.RowKind, want.RowKind, row.Context, want.Context, len(row.Body), len(want.Body), equal)
			if !equal {
				t.Errorf("complete result operation row%d differs", i)
			}
		}
	})
}
