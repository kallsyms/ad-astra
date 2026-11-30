package bap

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestPublicEventPatrolAdmittedDispatchPersistsAndReloads(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name      string
		selection DirectorSelection
		index     int32
	}{
		{"earth", cosmodromePatrolActivity, 48},
		{"moon", moonPatrolActivity, 8},
		{"mars", marsPatrolActivity, 144},
	} {
		t.Run(trial.name, func(t *testing.T) {
			main := newPeerPublicationSession(t, NewRegistry(), nil, "public-event-dispatch-"+trial.name)
			_, _ = main.resourceActivity.selectActivity(trial.selection)
			if err := main.selectMissionInstance(t.Context(), true, 1, trial.selection); err != nil {
				t.Fatal(err)
			}
			primary, _ := admitGeneratedMissionForTest(t, main, "primary", trial.selection)
			if err := primary.attachGeneratedMission(main.activity.kind); err != nil {
				t.Fatal(err)
			}
			source, sourceJoin := admitGeneratedMissionForTest(t, main, "ambient", trial.selection)
			core := source.selectedCore
			// Publish the actual admitted baseline and enter Current through C03.
			// Do not seed Published, ClientSceneInitialized or a scene claim:
			// the real handler/write receipts establish them below.
			source.conn = &storyPartialWriteConn{}
			source.cryptoReady, source.crypto = true, newSessionCryptoFromPlaintext(sessionPlaintext())
			initial, err := source.publishSelectedAccountCore(sourceJoin)
			if err != nil {
				t.Fatal(err)
			}
			if err := source.writeMessages(selectedAccountResponseBatch(initial)); err != nil {
				t.Fatal(err)
			}
			source.outbound = make(chan outboundBatch, 8)
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			writerDone := make(chan struct{})
			defer func() {
				source.mu.Lock()
				core.Publication.stopScheduling()
				source.mu.Unlock()
				cancel()
				<-writerDone
			}()
			go func() {
				defer close(writerDone)
				for {
					select {
					case batch := <-source.outbound:
						err := source.writeMessages(batch.messages)
						if batch.done != nil {
							batch.done <- err
						}
					case <-ctx.Done():
						return
					}
				}
			}()
			reference := &worldReference{bubbleReference: phaseSceneReferenceForTest(t, core.Catalog, trial.index), Peer: &worldPeer{Owner: core.Join.ServiceToken}}
			var body SchemaBitWriter
			body.WriteBit(true)
			writeWorldDelta(&body, worldAuthority{WorldPresent: true, Current: reference})
			current := NewSelectedAccountRequest(source.serviceToken, SAClientAuthoritativeDataUpdate, body.Bytes(), 0)
			if err := source.handleGeneratedStory(ctx, current); err != nil {
				t.Fatal(err)
			}
			if !core.Published || !core.ClientSceneInitialized {
				t.Fatal("cold Current did not establish native scene publication")
			}
			if trial.name == "earth" && (source.missionInstance() != main.activity || source.restorationSocket != 3) {
				t.Fatal("real Cosmodrome C03 did not bind Mothyards auxiliary socket")
			}
			request := NewSelectedAccountRequest(source.serviceToken, SASendClientHeartbeat, []byte{0}, 0)
			t.Logf("role=%v catalog=%s source-bound=%v game-backed=%v", core.Role, core.Catalog, source.missionInstance() != nil, main.activity.game != nil)
			if err := source.handleGeneratedStory(ctx, request); err != nil {
				t.Fatal(err)
			}
			activity := main.activity
			if activity.publicEvents == nil || activity.publicEvents.Events[trial.index] == nil {
				t.Fatal("admitted patrol traffic did not allocate its source event")
			}
			owner := strings.SplitN(activity.owner, "/", 2)
			saved, err := source.server.Store.LoadPublicEventCheckpoint(ctx, owner[0], owner[1], activity.id)
			if err != nil || saved.Revision == 0 {
				t.Fatal("missing durable checkpoint", saved, err)
			}
			var events map[int32]*patrolPublicEvent
			if err := json.Unmarshal(saved.State, &events); err != nil || events[trial.index] == nil {
				t.Fatal("missing saved source event", err)
			}
			if source.restorationSocket != 0 {
				socket := source.restorationSocket - 1
				activity.sockets[socket] = nil
				activity.publicEvents = nil
				if err := source.handleGeneratedStory(ctx, request); err != nil {
					t.Fatal(err)
				}
				if activity.publicEvents != nil {
					t.Fatal("foreign socket entered public-event dispatch")
				}
				activity.sockets[socket] = source
			}
			activity.publicEvents = nil
			if err := source.handleGeneratedStory(ctx, request); err != nil {
				t.Fatal(err)
			}
			if activity.publicEvents.Events[trial.index].SiteID != events[trial.index].SiteID {
				t.Fatal("ordinary dispatch/reload lost the source occurrence")
			}
		})
	}
}
