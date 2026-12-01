package bap

import (
	"context"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func TestROICampaignNativeVendorTuplesAdvanceOwnedStepsAndRetryPublication(t *testing.T) {
	for _, native := range []struct {
		name          string
		prerequisites int
		requestHex    string
		successor     uint32
	}{
		{"Saladin122", 2, "0388fa800480007fffffff00", 1484598280},
		{"Tyra121", 4, "0388f9800980007fffffff00", 3021092578},
		{"Shiro120", 5, "0388f8800b80007fffffff00", 991959023},
	} {
		t.Run(native.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			store, _, character := newQuestMutationTestStore(t, ctx)
			main := &Session{id: t.Name(), role: "main", server: &Server{Store: store, clientBuild: bapwire.ClientBuildOrbis56578}, outbound: make(chan outboundBatch, 1)}
			earnROICampaignPrerequisitesForTest(t, main, native.prerequisites)
			request, err := hex.DecodeString(native.requestHex)
			if err != nil {
				t.Fatal(err)
			}
			for offset, name := range map[int]string{2: "NPC", 4: "event", 6: "action", 10: "sale"} {
				wrong := append([]byte(nil), request...)
				if offset == 10 {
					copy(wrong[7:11], []byte{0x80, 0, 0, 0}) // A valid sale0 is not dialog sale-1.
				} else {
					wrong[offset]++
				}
				batch := runGeneratedMutationRequest(t, ctx, main, uint32(100+offset), wrong, nil)
				if len(batch.messages) != 1 {
					t.Fatal("different native " + name + " consumed the owned dialog")
				}
				assertGeneratedFailure(t, batch.messages[0].payload, GeneratedTokenQuestProgression)
			}
			writeFailure := errors.New("native dialog inventory whole-write failed")
			runGeneratedMutationRequest(t, ctx, main, 200, request, writeFailure)
			claims, err := store.ListQuestRewardClaims(ctx, character.ID)
			if err != nil || len(claims) != native.prerequisites+1 {
				t.Fatal("native source tuple did not commit one ordered claim", len(claims), err)
			}
			batch := runGeneratedMutationRequest(t, ctx, main, 200, request, nil)
			if len(batch.messages) != 2 || batch.messages[0].msgID != MsgResourceList {
				t.Fatal("native retry did not publish current Orbis quest inventory")
			}
			progress, err := store.ListQuestProgress(ctx, character.ID)
			matches := 0
			for _, state := range progress {
				if state.Definition.PublicHash == native.successor {
					matches++
				}
			}
			if err != nil || matches != 1 {
				t.Fatal("native dialog lost the ordered successor", progress, err)
			}
			after, err := store.ListQuestRewardClaims(ctx, character.ID)
			if err != nil || len(after) != len(claims) {
				t.Fatal("native retry duplicated a conversation claim", after, err)
			}
		})
	}
}
