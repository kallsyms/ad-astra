package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	defaultAccountParentKey            = 0x4000000007bad13f
	runtimeItemChildToken              = BAP7BTokenRuntimeItem
	accountSummaryChildToken           = BAP7BTokenAccountContainer
	selectedCharacterSummaryChildToken = BAP7BTokenSelectedActivity
	itemRowBodyLen                     = 155
	itemKindBitOffset                  = 217
	itemKindBitWidth                   = 16
	itemReferenceKindBeforeKey         = 17
)

const (
	DestinationProjectionModeTowerInventory                  = "tower_inventory"
	DestinationProjectionModeMoonInventory                   = "moon_inventory"
	DestinationProjectionModeMoonP0                          = "moon_p0"
	DestinationProjectionModeMoonP0P2                        = "moon_p0_p2"
	DestinationProjectionModeMoonP0P2P4                      = "moon_p0_p2_p4"
	DestinationProjectionModeMoonPre2A                       = "moon_pre2a"
	DestinationProjectionModeMoonFullCompanions              = "moon_full_companions"
	DestinationProjectionModeMarsExclusionZoneFullCompanions = "mars_exclusion_zone_full_companions"
	DestinationProjectionModeVenusMission                    = "venus_20260728_mission"
	DestinationProjectionModeReefInventory                   = "reef_20260731_inventory"
)

const ()

func ProjectCharacterInventory(ctx context.Context, store *db.Store, characterID string, sequence uint32) ([]byte, error) {
	return BuildCharacterInvestmentResources(ctx, store, characterID, sequence, true)
}

func CharacterDestinationProjectionMode(ctx context.Context, store *db.Store, characterID string) string {
	progression := characterProgressionMap(ctx, store, characterID)
	destination := normalizeProjectedDestination(progression["last_destination"])
	if destination == "" {
		destination = normalizeProjectedDestination(progression["orbit_background"])
	}
	if destination == "venus" {
		return DestinationProjectionModeVenusMission
	}
	if destination == "mars" {
		return DestinationProjectionModeMarsExclusionZoneFullCompanions
	}
	if destination != "moon" && destination != "reef" {
		return ""
	}
	mode, err := NormalizeDestinationProjectionMode(progression["destination_projection_mode"])
	if err != nil {
		return ""
	}
	if destination == "reef" && mode == "" {
		return DestinationProjectionModeReefInventory
	}
	return mode
}

func characterProgressionMap(ctx context.Context, store *db.Store, characterID string) map[string]any {
	progression := map[string]any{}
	if store == nil || strings.TrimSpace(characterID) == "" {
		return progression
	}
	character, err := store.Character(ctx, characterID)
	if err != nil || character.ProgressionJSON == "" {
		return progression
	}
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &progression); err != nil {
		return map[string]any{}
	}
	return progression
}

func normalizeProjectedDestination(value any) string {
	text, ok := value.(string)
	if !ok {
		return ""
	}
	text = strings.ToLower(strings.TrimSpace(text))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	switch text {
	case "moon", "luna", "the_moon":
		return "moon"
	default:
		return text
	}
}

// These modes select the remaining activity adapters only. Inventory and
// progression always come from the owned database, regardless of destination.
func SupportedDestinationProjectionModes() []string {
	return []string{DestinationProjectionModeTowerInventory, DestinationProjectionModeMoonInventory,
		DestinationProjectionModeMoonP0, DestinationProjectionModeMoonP0P2, DestinationProjectionModeMoonP0P2P4,
		DestinationProjectionModeMoonPre2A, DestinationProjectionModeMoonFullCompanions,
		DestinationProjectionModeReefInventory, DestinationProjectionModeVenusMission,
		DestinationProjectionModeMarsExclusionZoneFullCompanions}
}
func NormalizeDestinationProjectionMode(value any) (string, error) {
	text, ok := value.(string)
	if !ok {
		return "", nil
	}
	text = strings.ToLower(strings.TrimSpace(text))
	text = strings.ReplaceAll(strings.ReplaceAll(text, " ", "_"), "-", "_")
	switch text {
	case "", "default", "inventory", "selected_inventory", "moon":
		return DestinationProjectionModeMoonInventory, nil
	case "tower", "none", "no_moon_inventory":
		return DestinationProjectionModeTowerInventory, nil
	case "reef":
		return DestinationProjectionModeReefInventory, nil
	case "venus":
		return DestinationProjectionModeVenusMission, nil
	}
	for _, mode := range SupportedDestinationProjectionModes() {
		if text == mode {
			return mode, nil
		}
	}
	return "", fmt.Errorf("unsupported destination mode %q: capture inventory bisections were retired; edit owned inventory/history/native values instead", text)
}

func CharacterUnlockFlagValues(payload []byte) (map[int]uint8, error) {
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return nil, err
	}
	body, anchorBit, err := selectedCharacterUnlockFlagBody(list)
	if err != nil {
		return nil, err
	}
	values := make(map[int]uint8, investment.UnlockFlagCount)
	for sourceSlot := 0; sourceSlot < investment.UnlockFlagCount; sourceSlot++ {
		values[sourceSlot] = uint8(readMSBUintBits(body, anchorBit+sourceSlot*3, 3))
	}
	return values, nil
}

func selectedCharacterUnlockFlagBody(list ResourceList) ([]byte, int, error) {
	var candidateLengths []int
	for parentIndex := range list.Parents {
		parent := &list.Parents[parentIndex]
		for childIndex := range parent.Children {
			child := &parent.Children[childIndex]
			if child.Token != BAP7BTokenSelectedActivity {
				continue
			}
			candidateLengths = append(candidateLengths, len(child.Body))
			spans, err := selectedFieldSpans(child.Body)
			if err != nil {
				return nil, 0, err
			}
			if spans[11].Present {
				// Full initialization contains presence + two native value bits
				// per entry. The legacy API exposes value<<1|presence(next).
				if spans[11].End-spans[11].Start != 1+2048*3 {
					return nil, 0, fmt.Errorf("sparse history requires native projection")
				}
				return child.Body, spans[11].Start + 2, nil
			}
		}
	}
	return nil, 0, fmt.Errorf("resource list missing full selected-character unlock-flag body (candidate lengths %v)", candidateLengths)
}

func ProjectCreatedCharacterInitialResources(ctx context.Context, store *db.Store, characterID string, sequence uint32) ([]byte, error) {
	return BuildCharacterInvestmentResources(ctx, store, characterID, sequence, true)
}

func isWeaponDBItem(item db.Item) bool {
	switch strings.ToLower(item.Bucket) {
	case "primary", "special", "heavy":
		return true
	default:
		return false
	}
}

func writeMSBUintBits(buf []byte, bitOffset int, width int, value uint64) {
	for i := 0; i < width; i++ {
		shift := width - 1 - i
		bit := (value >> shift) & 1
		setMSBBit(buf, bitOffset+i, bit == 1)
	}
}

func setMSBBit(buf []byte, bitOffset int, value bool) {
	byteIndex := bitOffset / 8
	if byteIndex < 0 || byteIndex >= len(buf) {
		return
	}
	mask := byte(1 << uint(7-(bitOffset%8)))
	if value {
		buf[byteIndex] |= mask
		return
	}
	buf[byteIndex] &^= mask
}

func readMSBUintBits(buf []byte, bitOffset int, width int) uint64 {
	var out uint64
	for i := 0; i < width; i++ {
		byteIndex := (bitOffset + i) / 8
		if byteIndex < 0 || byteIndex >= len(buf) {
			return out
		}
		mask := byte(1 << uint(7-((bitOffset+i)%8)))
		out <<= 1
		if buf[byteIndex]&mask != 0 {
			out |= 1
		}
	}
	return out
}

func parseHexUint64(text string) (uint64, error) {
	if len(text) == 16 {
		return strconv.ParseUint(text, 16, 64)
	}
	if _, err := hex.DecodeString(text); err != nil {
		return 0, err
	}
	return strconv.ParseUint(text, 16, 64)
}
