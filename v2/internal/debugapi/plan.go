package debugapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func itemReceivedPacketPlan(input bap.ItemReceivedBundleInput) (map[string]any, error) {
	if bap.NormalizeItemReceivedSelectedReferenceMode(input.SelectedReferenceMode) != "current" {
		return nil, fmt.Errorf("historical and sparse selected_reference_mode values are retired; use current")
	}
	return inventoryMutationPacketPlan(input.ParentKeyHex, input.Sequence, "", input.RuntimeKeyHex), nil
}

// Mutations have not committed when a dry-run is prepared. The packet is built
// at dispatch from current persisted state, so a precommit byte hash or length
// would describe a different snapshot.
func inventoryMutationPacketPlan(parent string, sequence uint32, removed, created string) map[string]any {
	return map[string]any{
		"supported_for_dispatch": true, "transport": "bap", "packet_id": "0x7b",
		"sequence": sequence, "constructed": true, "uses_runtime_capture_file": false,
		"embedded_fixture": false, "source": "current persisted account and character at dispatch",
		"parent_key_hex": parent, "parents": []any{map[string]any{"type": 4, "key": parent}}, "removed_runtime_key_hex": removed, "created_runtime_key_hex": created,
		"includes": []string{"owned account state", "owned character references and progression", "owned runtime item state", "explicit removed-item tombstones"},
	}
}

func questUpdatePacketPlan(input bap.QuestUpdateBundleInput) (map[string]any, error) {
	return inventoryMutationPacketPlan(input.ParentKeyHex, input.Sequence, input.OldRuntimeKeyHex, input.RuntimeKeyHex), nil
}

func questProgressionPacketPlan(ctx context.Context, store *db.Store, characterID, marker string, sequence uint32, includeWorld bool) (map[string]any, error) {
	payload, list, err := bap.BuildQuestProgressionResourcesForBuild(ctx, store, characterID, sequence, includeWorld, bapwire.ClientBuildOrbis56578)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(payload)
	return map[string]any{
		"supported_for_dispatch": true, "transport": "bap", "packet_id": "0x7b",
		"sequence": fmt.Sprintf("0x%x", sequence), "uses_runtime_capture_file": false,
		"embedded_fixture": false, "marker": marker, "source": "current persisted account and character",
		"result":      "refresh persisted quest state; this operation does not grant or complete quests",
		"payload_len": len(payload), "payload_sha256": hex.EncodeToString(sum[:]),
		"parent_count": list.ParentCount(), "child_count": list.ChildCount(), "companion_state_included": includeWorld,
	}, nil
}

func markResourcePacketPlanLiveAllocated(packetPlan map[string]any, _ uint32) {
	packetPlan["sequence"] = "live_next_resource_sequence"
	delete(packetPlan, "payload_sha256")
	delete(packetPlan, "payload_len")
}

func debugDispatchSequenceValue(explicit bool, sequence uint32) any {
	if explicit {
		return sequence
	}
	return "live_next_resource_sequence"
}

func debugItemReceivedResponseSequenceValue(dryRun bool, explicit bool, sequence uint32) any {
	if dryRun || explicit {
		return sequence
	}
	return "live_next_resource_sequence"
}

func debugQuestResponseSequenceValue(dryRun bool, explicit bool, sequence uint32) any {
	if dryRun || explicit {
		return sequence
	}
	return "live_next_resource_sequence"
}
