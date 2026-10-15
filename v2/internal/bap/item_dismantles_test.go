package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestNativeWeaponDismantlePublishesRetirementCurrentMaterialsAndCore(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store, account, character := newQuestMutationTestStore(t, ctx)
	// The independent native Square request fixture identifies this exact
	// Gjallarhorn, kind34853. It uses0192, not the unobserved0194 neighbor.
	request, err := hex.DecodeString("0192b000000cf3abd9994412c000000080")
	if err != nil {
		t.Fatal(err)
	}
	decoded, valid := ParseUseRewardPackageRequest(request)
	if !valid || !decoded.HasKey || decoded.PackageKey != 0x60000019e757b332 || decoded.RawKind != 34853 || decoded.Count != 1 {
		t.Fatal("native dismantle schema changed", decoded, valid)
	}
	for _, row := range []struct {
		kind uint16
		key  string
	}{{34853, "60000019e757b332"}, {37366, "60000019f80091f6"}} {
		definition, known := investment.APIItemByRawKind(row.kind)
		if !known {
			t.Fatal("missing native item definition")
		}
		if _, err := store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: row.key, PublicHash: int64(definition.Hash), RawBAPKind: int(row.kind), Bucket: investment.BucketName(definition.BucketHash), Container: "backpack", StackCount: 1}); err != nil {
			t.Fatal(err)
		}
	}
	main := &Session{id: "native-dismantle", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 1)}
	for _, contextID := range []uint32{98, 98, 99} {
		batch := runGeneratedMutationRequest(t, ctx, main, contextID, request, nil)
		if len(batch.messages) != 2 || batch.messages[0].msgID != MsgResourceList || !bytes.Equal(batch.messages[1].payload, NewGeneratedStatus(GeneratedTokenUseRewardPackage, 0).Marshal()) {
			t.Fatal("missing retirement/current inventory before success", batch)
		}
		list, err := ParseResourceListPayload(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		retired, core := 0, 0
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token != runtimeItemChildToken {
					continue
				}
				if child.Key == decoded.PackageKey {
					if len(child.Body) != 0 {
						t.Fatal("retired weapon published as live")
					}
					retired++
				} else if len(child.Body) != 0 {
					item, err := store.ItemByRuntimeKey(ctx, fmt.Sprintf("%016x", child.Key))
					if err == nil && item.RawBAPKind == 37368 {
						core++
					}
				}
			}
		}
		if retired != 1 || core != 1 {
			t.Fatal("retirement and heavy coupling were not published together", retired, core)
		}
	}
}
