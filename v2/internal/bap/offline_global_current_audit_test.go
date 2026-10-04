//go:build offlineaudit

package bap

import (
	"encoding/hex"
	"testing"
)

// Observational survey, not a generator oracle. Current observation and the
// next global publications are decoded separately; chronology alone does not
// establish which queued input caused a server publication.
func TestOfflineGlobalsAroundCurrentObservation(t *testing.T) {
	for _, sample := range []struct {
		name, path         string
		connection, cutoff int
	}{
		{"guardian-may", "captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl", 1, 1100},
		{"guardian-july30", "captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl", 1, 3400},
		{"venus-july28", "captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl", 2, 14500},
		{"dark-june16", "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl", 9, 45200},
	} {
		t.Run(sample.name, func(t *testing.T) {
			path, err := resolveRepoRelativePath(sample.path)
			if err != nil {
				t.Fatal(err)
			}
			frames := startupAuditConnectionFrames(t, path, sample.connection, sample.cutoff)
			var globals GlobalActivityState
			var haveGlobals bool
			var membership towerMembership
			var load MembershipLoadState
			var pending []int
			currents, publications := 0, 0
			for _, frame := range frames {
				payload, err := hex.DecodeString(frame.PayloadHex)
				if err != nil {
					t.Fatal(err)
				}
				if frame.ID == MsgSelectedAccountReq {
					request, err := ParseSelectedAccountRequest(payload)
					if err != nil {
						t.Fatal(err)
					}
					if request.Kind != SAClientAuthoritativeDataUpdate {
						continue
					}
					authority, ok := decodeWorldAuthority(request.Body)
					if !ok {
						t.Fatal("C15 decode", frame.Order)
					}
					if authority.Current == nil || authority.Current.Index < 0 || !haveGlobals {
						continue
					}
					var goal *WorldSliceTransitionState
					if authority.SliceTransitionState != nil {
						value, err := ParseWorldSliceTransitionState(authority.SliceTransitionState)
						if err != nil {
							t.Fatal(err)
						}
						goal = &value
					}
					var state any = "absent"
					if authority.State != nil {
						state = *authority.State
					}
					currents++
					pending = append(pending, frame.Order)
					t.Logf("Current frame%d new%d oldGlobal%d serverGoal%d/%d clientGoal%+v state%v", frame.Order, authority.Current.Index, globals.InsertionPoint, load.GoalPhase, load.Goal.Index, goal, state)
					continue
				}
				if frame.ID != MsgSelectedAccountResp {
					continue
				}
				row, err := ParseSelectedAccountResponse(payload)
				if err != nil {
					t.Fatal(err)
				}
				switch row.RowKind {
				case SAReplicateMembership:
					delta, ok := decodeTowerMembership(row.Body)
					if !ok {
						t.Fatal("membership decode", frame.Order)
					}
					mergeTowerMembership(&membership, delta)
					if len(membership.Load) != 0 {
						load, err = ParseMembershipLoadState(membership.Load)
						if err != nil {
							t.Fatal(err)
						}
					}
				case SAGlobalActivityState:
					globals, err = ParseGlobalActivityState(row.Body)
					if err != nil {
						t.Fatal(err)
					}
					haveGlobals = true
					publications++
					if len(pending) != 0 {
						t.Logf("Next global frame%d context%d insertion%d serverGoal%d afterCurrents%v", frame.Order, frame.Context, globals.InsertionPoint, load.GoalPhase, pending)
						pending = nil
					}
				}
			}
			if currents == 0 || publications == 0 {
				t.Fatal("missing survey boundaries", currents, publications)
			}
			t.Logf("decoded Current reports%d global publications%d", currents, publications)
		})
	}
}
