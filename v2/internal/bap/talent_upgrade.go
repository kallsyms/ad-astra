package bap

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

const GeneratedTokenTalentNodeUpgrade uint16 = 0x0321

type TalentNodeUpgradeRequest struct {
	ItemKey   uint64
	NodeIndex int
}

// Native00473440 ->00c4f814 writes the owned runtime item key, then a
// sign-biased node index. June16 request54811 and its actual item mutation are
// retained in the talent-node-upgrade-contract.json source fixture.
func ParseTalentNodeUpgradeRequest(payload []byte) (TalentNodeUpgradeRequest, bool) {
	if len(payload) != 12 || binary.BigEndian.Uint16(payload[:2]) != GeneratedTokenTalentNodeUpgrade || payload[11] != 0 {
		return TalentNodeUpgradeRequest{}, false
	}
	request := TalentNodeUpgradeRequest{ItemKey: binary.BigEndian.Uint64(payload[2:10]), NodeIndex: int(payload[10]) - 128}
	return request, request.ItemKey>>60 == 6 && request.NodeIndex >= 0
}

func (s *Session) handleTalentNodeUpgrade(ctx context.Context, plain Plaintext) error {
	reject := func(reason string) error {
		slog.Info("talent node upgrade rejected", "reason", reason)
		return s.sendEncrypted(ctx, MsgGeneratedResponse, plain.Context, buildGeneratedFailure(GeneratedTokenTalentNodeUpgrade))
	}
	request, valid := ParseTalentNodeUpgradeRequest(plain.Payload)
	if !valid || s.role != "main" || s.server == nil || s.server.Store == nil {
		return reject("invalid selected-character upgrade request")
	}
	account, character, err := s.accountProjectionState(ctx)
	if err != nil || character.ID == "" {
		return reject("no owned selected character")
	}
	if _, _, err := s.server.Store.UpgradeItemTalent(ctx, db.TalentNodeUpgradeRequest{
		AccountID: account.ID, CharacterID: character.ID, RequestID: fmt.Sprintf("%s/%d", s.id, plain.Context),
		ItemKey: fmt.Sprintf("%016x", request.ItemKey), NodeIndex: request.NodeIndex,
	}); err != nil {
		return reject(err.Error())
	}
	// The common current inventory projection includes the persisted item talent
	// build, gameplay abilities and any qualified current quest changes. A retry
	// reads current state instead of replaying the original item snapshot.
	body, _ := json.Marshal(map[string]string{"character_id": character.ID})
	if err := s.pushAPIInventory(ctx, DebugEvent{Type: "api_inventory_sync", Payload: body}); err != nil {
		return err
	}
	// Actual hardware completions1838/54814 use the normal changing generated
	// sequence, unlike the claim-style zero completion used by0388.
	return s.sendEncrypted(ctx, MsgGeneratedResponse, plain.Context, NewGeneratedStatus(GeneratedTokenTalentNodeUpgrade, s.nextGeneratedSequence()).Marshal())
}
