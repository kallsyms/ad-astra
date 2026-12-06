package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

const (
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

func ProjectCharacterInventory(ctx context.Context, store *db.Store, characterID string, sequence uint32) ([]byte, error) {
	return BuildCharacterInvestmentResources(ctx, store, characterID, sequence, false)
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

// These legacy values remain accepted for stored/debug compatibility and
// admission metrics labels. They do not select an activity adapter, orbit
// background, inventory or progression. Native state comes from owned data
// and the validated Director selection.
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

func parseHexUint64(text string) (uint64, error) {
	if len(text) == 16 {
		return strconv.ParseUint(text, 16, 64)
	}
	if _, err := hex.DecodeString(text); err != nil {
		return 0, err
	}
	return strconv.ParseUint(text, 16, 64)
}
