package debugapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

type lastDestinationRequest struct {
	CharacterID     string `json:"character_id"`
	Destination     string `json:"destination"`
	OrbitBackground string `json:"orbit_background"`
	ProjectionMode  string `json:"projection_mode"`
	DryRun          bool   `json:"dry_run"`
}

func (s *Server) handleLastDestination(w http.ResponseWriter, r *http.Request) {
	var req lastDestinationRequest
	if err := s.decodeJSON(r, &req, false); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	character, destination, patch, err := s.prepareLastDestination(r.Context(), req)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	orbitProven := lastDestinationLiveVerified(destination, patch["destination_projection_mode"])
	unlockProven := lastDestinationUnlockVerified(destination, patch["destination_projection_mode"])
	projection := lastDestinationProjection(destination, patch["destination_projection_mode"])
	result := map[string]any{
		"status":                         "dry_run",
		"dry_run":                        req.DryRun,
		"character_id":                   character.ID,
		"destination":                    destination,
		"projection_mode":                patch["destination_projection_mode"],
		"live_orbit_background_proven":   orbitProven,
		"live_destination_unlock_proven": unlockProven,
		"state_mutations": []any{map[string]any{
			"action":       "update_character_progression",
			"character_id": character.ID,
			"patch":        patch,
		}},
		"packets":        []any{},
		"evidence":       lastDestinationEvidence(),
		"projection":     projection,
		"required_state": lastDestinationRequiredState(),
		"reason":         lastDestinationReason(destination),
	}
	if req.DryRun {
		slog.Info("debug last_destination dry-run",
			"character_id", character.ID,
			"destination", destination)
		s.writeJSON(w, http.StatusOK, result)
		return
	}
	updated, err := s.Store.UpdateCharacterProgression(r.Context(), character.ID, patch)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	liveVerified, _ := projection["live_verified"].(bool)
	if liveVerified {
		result["status"] = "persisted_projected_live_verified"
	} else {
		result["status"] = "persisted_unverified_live_effect"
	}
	result["character"] = updated
	slog.Info("debug last_destination persisted",
		"character_id", character.ID,
		"destination", destination,
		"projection_mode", patch["destination_projection_mode"])
	s.writeJSON(w, http.StatusAccepted, result)
}

func (s *Server) prepareLastDestination(ctx context.Context, req lastDestinationRequest) (db.Character, string, map[string]any, error) {
	var character db.Character
	var err error
	if strings.TrimSpace(req.CharacterID) == "" {
		_, character, err = s.Store.SelectedAccount(ctx)
	} else {
		character, err = s.Store.Character(ctx, strings.TrimSpace(req.CharacterID))
	}
	if err != nil {
		return db.Character{}, "", nil, err
	}
	destination := normalizeDestinationName(req.Destination)
	if destination == "" {
		destination = normalizeDestinationName(req.OrbitBackground)
	}
	if destination == "" {
		return db.Character{}, "", nil, fmt.Errorf("destination or orbit_background is required")
	}
	patch := map[string]any{
		"last_destination":           destination,
		"orbit_background":           destination,
		"last_destination_debug_set": true,
	}
	if destination != "moon" && destination != "reef" && destination != "mars" {
		patch["destination_projection_mode"] = nil
		return character, destination, patch, nil
	}
	if strings.TrimSpace(req.ProjectionMode) != "" {
		mode, err := bap.NormalizeDestinationProjectionMode(req.ProjectionMode)
		if err != nil {
			return db.Character{}, "", nil, err
		}
		patch["destination_projection_mode"] = mode
	} else if destination == "mars" {
		patch["destination_projection_mode"] = bap.DestinationProjectionModeMarsExclusionZoneFullCompanions
	}
	return character, destination, patch, nil
}

func normalizeDestinationName(value string) string {
	text := strings.ToLower(strings.TrimSpace(value))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	switch text {
	case "", "none", "null":
		return ""
	case "luna", "the_moon":
		return "moon"
	case "earth", "old_russia", "cosmodrome":
		return "earth"
	case "tower":
		return "tower"
	default:
		return text
	}
}

func lastDestinationEvidence() []string {
	return []string{"notes/server-state-audit.md: inventory, progression, history and unlock values are persisted per account and character", "notes/capture-replacement-plan.md: historical inventory bisections are retired"}
}

func lastDestinationRequiredState() []string {
	return []string{"owned character inventory and progression", "persisted native history and unlock values", "a coherent activity session for launch"}
}

func lastDestinationLiveVerified(destination string, modeValue any) bool   { return false }
func lastDestinationUnlockVerified(destination string, modeValue any) bool { return false }

func lastDestinationProjection(destination string, modeValue any) map[string]any {
	mode, _ := bap.NormalizeDestinationProjectionMode(modeValue)
	return map[string]any{
		"applies_on":                 "stored preference; no client projection",
		"mode":                       mode,
		"source":                     "current account and character database state",
		"live_verified":              false,
		"live_orbit_background":      false,
		"live_destination_unlock":    false,
		"result":                     "stored preference does not change the orbit background, selected activity, inventory, quests or unlocks",
		"supported_projection_modes": bap.SupportedDestinationProjectionModes(),
	}
}

func lastDestinationReason(destination string) string {
	return "This stores a destination preference. It does not change the orbit background, selected activity, inventory, quests or unlocks."
}
