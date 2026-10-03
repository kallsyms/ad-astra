package bap

import (
	"context"
	"encoding/json"
	"fmt"
)

// BuildQuestObjectiveDelta writes only 80801732.root.6: eight positional
// objective values (biased i32). Trailing unspecified slots are zeroed.
// Essential Elements (Arc): slot 0 = materials / 10, slot 1 = Arc kills / 500.
// Live controls showed root.5 selectors do not determine their UI association;
// root.6 alone works even with all root.5 entries set to -1.
// This serializes progress; it awards no loot and changes no item identity.
func BuildQuestObjectiveDelta(progress []int32) ([]byte, error) {
	if len(progress) > 8 {
		return nil, fmt.Errorf("quest supports at most eight objective slots")
	}
	var values [8]int32
	copy(values[:], progress)
	var w SchemaBitWriter
	w.WriteUint(0, 6) // root.0..5 absent
	w.WriteBit(true)  // root.6 present
	for _, value := range values {
		if value < 0 {
			return nil, fmt.Errorf("negative quest progress is unsupported")
		}
		w.WriteUint(uint64(uint32(value)+0x80000000), 32)
	}
	return w.Bytes(), nil
}

// DecodeQuestObjectiveDelta accepts only this 263-bit / 33-byte sparse form.
// Other item fields and full snapshots require a general item decoder.
func DecodeQuestObjectiveDelta(body []byte) ([8]int32, error) {
	var values [8]int32
	r := newBubbleReader(body)
	if len(body) != 33 || r.u(6) != 0 || !r.bit() {
		return values, fmt.Errorf("unsupported quest objective delta")
	}
	for i := range values {
		values[i] = int32(r.u(32) - 0x80000000)
		if values[i] < 0 {
			return [8]int32{}, fmt.Errorf("negative quest progress is unsupported")
		}
	}
	if err := storyPadding(r, len(body)); err != nil {
		return [8]int32{}, err
	}
	return values, nil
}

// QuestObjectiveProbeRequest is the diagnostic payload consumed by BAP and
// validated by the account-facing Sandbox boundary.
type QuestObjectiveProbeRequest struct {
	RuntimeKeyHex string `json:"runtime_key_hex"`
	Materials     *int32 `json:"materials"`
	ArcKills      *int32 `json:"arc_kills"`
}

// Explicit diagnostic, deliberately not a harvest handler or persistent award.
// It isolates the UI projection from the still-unimplemented rare-drop policy.
func (s *Session) pushQuestObjectiveProbe(ctx context.Context, payload json.RawMessage) error {
	var req QuestObjectiveProbeRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		return err
	}
	if s.role != "main" || req.Materials == nil || req.ArcKills == nil ||
		*req.Materials < 0 || *req.Materials > 10 || *req.ArcKills < 0 || *req.ArcKills > 500 {
		return fmt.Errorf("main session and explicit materials 0..10 / arc_kills 0..500 required")
	}
	key, err := parseHexUint64(req.RuntimeKeyHex)
	if err != nil {
		return err
	}
	characterID, err := s.selectedCharacterID(ctx)
	if err != nil {
		return err
	}
	item, err := s.server.Store.ItemByRuntimeKey(ctx, fmt.Sprintf("%016x", key))
	if err != nil {
		return err
	}
	if item.CharacterID != characterID || item.RawBAPKind != 0x9738 || item.Bucket != "quest" {
		return fmt.Errorf("probe requires selected character's Essential Elements (Arc) quest")
	}
	states, err := s.server.Store.ListQuestProgress(ctx, characterID)
	if err != nil {
		return err
	}
	for _, state := range states {
		if state.RuntimeKeyHex == item.RuntimeKeyHex {
			return fmt.Errorf("quest has persisted progress; use /Sandbox/quests/progress")
		}
	}
	body, err := BuildQuestObjectiveDelta([]int32{*req.Materials, *req.ArcKills})
	if err != nil {
		return err
	}
	parentKey, _, err := ownedInvestmentKeys(ctx, s.server.Store, characterID)
	if err != nil {
		return err
	}
	list := ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Key: parentKey,
		Sequence: s.nextResourceSeq(ctx), Children: []ResourceChild{{Token: runtimeItemChildToken, Key: key, Body: body}}}}}
	wire, err := list.MarshalPayload()
	if err != nil {
		return err
	}
	message := outboundEncryptedMessage(MsgResourceList, s.nextAppSeq(ctx), wire)
	return s.enqueueBatch(ctx, []outboundMessage{message})
}
