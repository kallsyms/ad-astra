package bap

import "testing"

func TestStoryPrivateLoadingExplicitAndCoalesced(t *testing.T) {
	for _, stages := range [][]int8{{2, 2, 3, 2, 3}, {3, 3}} {
		session, req, ctx := startupSession(t, restorationActivity, 0xf123456789abcdef)
		current := worldReference{bubbleReference: bubbleReference{Ordinal: 56, Index: 56, Hash: 0x2ea8fb98, Kind: 1}}
		requested := worldReference{bubbleReference: bubbleReference{Ordinal: 104, Index: 104, Hash: 0xd2fc7db9, Kind: 0}}
		flags := byte(9)
		wasReady := false
		for _, stage := range stages {
			var w SchemaBitWriter
			w.WriteBit(true)
			writeWorldDelta(&w, worldAuthority{Current: &current, Requested: &requested, Flags: &flags, State: &stage})
			if handled, err := session.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(req.ServiceToken, SAClientAuthoritativeDataUpdate, w.Bytes(), 0)); !handled || err != nil {
				t.Fatal(err)
			}
			found := false
			for _, member := range session.selectedCore.Membership.Members {
				if member.Index == 104 {
					found = true
					if member.Ready != (wasReady || stage == 3) {
						t.Fatal("reordered preload report changed committed readiness")
					}
				}
			}
			if !found {
				t.Fatal("requested private destination missing")
			}
			if session.selectedCore.VisitedScenes[104] {
				t.Fatal("scene published before destination becomes current")
			}
			wasReady = wasReady || stage == 3
		}
		flags++
		stage := int8(2)
		var w SchemaBitWriter
		w.WriteBit(true)
		writeWorldDelta(&w, worldAuthority{Current: &current, Requested: &requested, Flags: &flags, State: &stage})
		if _, err := session.handleSelectedAccountCore(ctx, NewSelectedAccountRequest(req.ServiceToken, SAClientAuthoritativeDataUpdate, w.Bytes(), 0)); err != nil {
			t.Fatal(err)
		}
		for _, member := range session.selectedCore.Membership.Members {
			if member.Index == 104 && member.Ready {
				t.Fatal("new request generation inherited old readiness")
			}
		}
	}
}
