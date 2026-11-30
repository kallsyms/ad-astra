package debugapi

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type characterUnlockFlagRequest struct {
	Action      string           `json:"action"`
	CharacterID string           `json:"character_id"`
	SourceSlot  *int             `json:"source_slot"`
	PublicHash  debugUint32Param `json:"public_hash"`
	RuntimeID   debugUint16Param `json:"runtime_id"`
	Value       *int             `json:"value"`
	DryRun      bool             `json:"dry_run"`
}

type unlockFlagDefinitionView struct {
	SourceSlot    int                          `json:"source_slot"`
	PublicHash    uint32                       `json:"public_hash"`
	PublicHashHex string                       `json:"public_hash_hex"`
	RuntimeID     uint16                       `json:"runtime_id"`
	RuntimeIDHex  string                       `json:"runtime_id_hex"`
	Name          *string                      `json:"name"`
	Annotation    string                       `json:"annotation,omitempty"`
	UsageCount    int                          `json:"usage_count"`
	Usages        []investment.UnlockFlagUsage `json:"usages,omitempty"`
}

type characterUnlockFlagView struct {
	SourceSlot    int                          `json:"source_slot"`
	PublicHash    uint32                       `json:"public_hash"`
	PublicHashHex string                       `json:"public_hash_hex"`
	RuntimeID     uint16                       `json:"runtime_id"`
	RuntimeIDHex  string                       `json:"runtime_id_hex"`
	Name          *string                      `json:"name"`
	Annotation    string                       `json:"annotation,omitempty"`
	UsageCount    int                          `json:"usage_count"`
	Usages        []investment.UnlockFlagUsage `json:"usages,omitempty"`
	Effective     uint8                        `json:"effective_value"`
	HasOverride   bool                         `json:"has_override"`
	Override      *uint8                       `json:"override_value,omitempty"`
}

func (s *Server) handleUnlockFlags(w http.ResponseWriter, r *http.Request) {
	definitions, err := unlockFlagDefinitionsForRequest(r)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	views := make([]unlockFlagDefinitionView, 0, len(definitions))
	for _, definition := range definitions {
		views = append(views, unlockFlagDefinitionResponse(definition))
	}
	s.writeJSON(w, http.StatusOK, map[string]any{
		"scope":           "selected_character",
		"count":           len(views),
		"total_count":     investment.UnlockFlagCount,
		"named_count":     investment.NamedDefinitionCount(),
		"source":          unlockFlagSourceResponse(),
		"value_semantics": unlockFlagValueSemanticsResponse(),
		"flags":           views,
	})
}

func (s *Server) handleCharacterUnlockFlags(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.handleGetCharacterUnlockFlags(w, r)
		return
	}
	s.handleSetCharacterUnlockFlag(w, r)
}

func (s *Server) handleGetCharacterUnlockFlags(w http.ResponseWriter, r *http.Request) {
	_, character, err := s.debugCharacterAccount(r.Context(), r.URL.Query().Get("character_id"))
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	overrides, err := investment.CharacterUnlockFlags(character.ProgressionJSON)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	payload, err := bap.ProjectCharacterInventory(r.Context(), s.Store, character.ID, 0)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	effective, err := bap.CharacterUnlockFlagValues(payload)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	definitions, err := unlockFlagDefinitionsForRequest(r)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	explicitOnly, err := queryBool(r, "explicit_only")
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	views := make([]characterUnlockFlagView, 0, len(definitions))
	for _, definition := range definitions {
		override, hasOverride := overrides[definition.SourceSlot]
		if explicitOnly && !hasOverride {
			continue
		}
		view := characterUnlockFlagResponse(definition, effective[definition.SourceSlot])
		view.HasOverride = hasOverride
		if hasOverride {
			value := override
			view.Override = &value
		}
		views = append(views, view)
	}
	s.writeJSON(w, http.StatusOK, map[string]any{
		"scope":                   "selected_character",
		"character_id":            character.ID,
		"account_id":              character.AccountID,
		"count":                   len(views),
		"total_count":             investment.UnlockFlagCount,
		"named_count":             investment.NamedDefinitionCount(),
		"explicit_override_count": len(overrides),
		"progression_key":         investment.UnlockFlagProgressionKey,
		"applies_on":              "next selected-character inventory projection (normally character select or relog)",
		"source":                  unlockFlagSourceResponse(),
		"value_semantics":         unlockFlagValueSemanticsResponse(),
		"flags":                   views,
	})
}

func (s *Server) handleSetCharacterUnlockFlag(w http.ResponseWriter, r *http.Request) {
	var req characterUnlockFlagRequest
	if err := s.decodeJSON(r, &req, true); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	definition, err := resolveUnlockFlagDefinition(req)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	_, character, err := s.debugCharacterAccount(r.Context(), req.CharacterID)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	values, err := investment.CharacterUnlockFlags(character.ProgressionJSON)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	previous, hadPrevious := values[definition.SourceSlot]
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action == "" {
		action = "set"
	}
	var current *uint8
	switch action {
	case "set":
		if req.Value == nil {
			s.writeError(w, http.StatusBadRequest, fmt.Errorf("value is required for action set"))
			return
		}
		value := *req.Value
		if value < 0 || value > 7 {
			s.writeError(w, http.StatusBadRequest, fmt.Errorf("value %d exceeds the three-bit range 0..7", value))
			return
		}
		encoded := uint8(value)
		values[definition.SourceSlot] = encoded
		current = &encoded
	case "clear", "delete":
		if req.Value != nil {
			s.writeError(w, http.StatusBadRequest, fmt.Errorf("value is not valid for action %s", action))
			return
		}
		delete(values, definition.SourceSlot)
		action = "clear"
	default:
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("unsupported action %q; use set or clear", req.Action))
		return
	}
	result := map[string]any{
		"status":          "dry_run",
		"dry_run":         req.DryRun,
		"action":          action,
		"scope":           "selected_character",
		"character_id":    character.ID,
		"account_id":      character.AccountID,
		"flag":            unlockFlagDefinitionResponse(definition),
		"has_previous":    hadPrevious,
		"previous_value":  nil,
		"value":           current,
		"progression_key": investment.UnlockFlagProgressionKey,
		"applies_on":      "next selected-character inventory projection (normally character select or relog)",
		"value_semantics": unlockFlagValueSemanticsResponse(),
	}
	if hadPrevious {
		result["previous_value"] = previous
	}
	if req.DryRun {
		s.writeJSON(w, http.StatusOK, result)
		return
	}
	updated, old, err := s.Store.UpdateCharacterUnlockFlag(r.Context(), character.ID, definition.SourceSlot, current)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	result["has_previous"] = old != nil
	result["previous_value"] = old
	result["status"] = "persisted"
	result["character"] = updated
	var loggedValue any
	if current != nil {
		loggedValue = *current
	}
	slog.Info("debug character unlock flag persisted",
		"character_id", character.ID,
		"source_slot", definition.SourceSlot,
		"action", action,
		"value", loggedValue)
	s.writeJSON(w, http.StatusAccepted, result)
}

func unlockFlagDefinitionsForRequest(r *http.Request) ([]investment.UnlockFlagDefinition, error) {
	definitions := investment.Definitions()
	query := r.URL.Query()
	var sourceSlot *int
	if text := strings.TrimSpace(query.Get("source_slot")); text != "" {
		parsed, err := parseFlexibleUint(text, 16)
		if err != nil {
			return nil, fmt.Errorf("source_slot: %w", err)
		}
		value := int(parsed)
		sourceSlot = &value
	}
	var publicHash *uint32
	if text := strings.TrimSpace(query.Get("public_hash")); text != "" {
		parsed, err := parseFlexibleUint(text, 32)
		if err != nil {
			return nil, fmt.Errorf("public_hash: %w", err)
		}
		value := uint32(parsed)
		publicHash = &value
	}
	var runtimeID *uint16
	if text := strings.TrimSpace(query.Get("runtime_id")); text != "" {
		parsed, err := parseFlexibleUint(text, 16)
		if err != nil {
			return nil, fmt.Errorf("runtime_id: %w", err)
		}
		value := uint16(parsed)
		runtimeID = &value
	}
	search := strings.ToLower(strings.TrimSpace(query.Get("q")))
	usedOnly, err := queryBool(r, "used_only")
	if err != nil {
		return nil, err
	}
	filtered := make([]investment.UnlockFlagDefinition, 0, len(definitions))
	for _, definition := range definitions {
		if sourceSlot != nil && definition.SourceSlot != *sourceSlot {
			continue
		}
		if publicHash != nil && definition.PublicHash != *publicHash {
			continue
		}
		if runtimeID != nil && definition.RuntimeID != *runtimeID {
			continue
		}
		if usedOnly && len(definition.Usages) == 0 {
			continue
		}
		if search != "" && !unlockFlagDefinitionMatchesSearch(definition, search) &&
			!strings.Contains(strconv.Itoa(definition.SourceSlot), search) &&
			!strings.Contains(fmt.Sprintf("0x%08x", definition.PublicHash), search) &&
			!strings.Contains(fmt.Sprintf("0x%04x", definition.RuntimeID), search) {
			continue
		}
		filtered = append(filtered, definition)
	}
	return filtered, nil
}

func unlockFlagDefinitionMatchesSearch(definition investment.UnlockFlagDefinition, search string) bool {
	if strings.Contains(strings.ToLower(definition.Name), search) ||
		strings.Contains(strings.ToLower(definition.Annotation), search) {
		return true
	}
	for _, usage := range definition.Usages {
		if strings.Contains(strings.ToLower(usage.Kind), search) ||
			strings.Contains(strings.ToLower(usage.Description), search) ||
			strings.Contains(strings.ToLower(usage.Evidence), search) {
			return true
		}
	}
	return false
}

func resolveUnlockFlagDefinition(req characterUnlockFlagRequest) (investment.UnlockFlagDefinition, error) {
	var resolved *investment.UnlockFlagDefinition
	merge := func(definition investment.UnlockFlagDefinition, ok bool, selector string) error {
		if !ok {
			return fmt.Errorf("no active investment unlock flag matches %s", selector)
		}
		if resolved != nil && resolved.SourceSlot != definition.SourceSlot {
			return fmt.Errorf("unlock-flag selectors resolve to different source slots %d and %d", resolved.SourceSlot, definition.SourceSlot)
		}
		copyDef := definition
		resolved = &copyDef
		return nil
	}
	if req.SourceSlot != nil {
		definition, ok := investment.DefinitionBySourceSlot(*req.SourceSlot)
		if err := merge(definition, ok, fmt.Sprintf("source_slot %d", *req.SourceSlot)); err != nil {
			return investment.UnlockFlagDefinition{}, err
		}
	}
	if req.PublicHash.Set {
		definition, ok := investment.DefinitionByPublicHash(req.PublicHash.Value)
		if err := merge(definition, ok, fmt.Sprintf("public_hash 0x%08x", req.PublicHash.Value)); err != nil {
			return investment.UnlockFlagDefinition{}, err
		}
	}
	if req.RuntimeID.Set {
		definition, ok := investment.DefinitionByRuntimeID(req.RuntimeID.Value)
		if err := merge(definition, ok, fmt.Sprintf("runtime_id 0x%04x", req.RuntimeID.Value)); err != nil {
			return investment.UnlockFlagDefinition{}, err
		}
	}
	if resolved == nil {
		return investment.UnlockFlagDefinition{}, fmt.Errorf("source_slot, public_hash, or runtime_id is required")
	}
	return *resolved, nil
}

func unlockFlagDefinitionResponse(definition investment.UnlockFlagDefinition) unlockFlagDefinitionView {
	view := unlockFlagDefinitionView{
		SourceSlot:    definition.SourceSlot,
		PublicHash:    definition.PublicHash,
		PublicHashHex: fmt.Sprintf("0x%08x", definition.PublicHash),
		RuntimeID:     definition.RuntimeID,
		RuntimeIDHex:  fmt.Sprintf("0x%04x", definition.RuntimeID),
		Annotation:    definition.Annotation,
		UsageCount:    len(definition.Usages),
		Usages:        definition.Usages,
	}
	if definition.Name != "" {
		name := definition.Name
		view.Name = &name
	}
	return view
}

func characterUnlockFlagResponse(definition investment.UnlockFlagDefinition, effective uint8) characterUnlockFlagView {
	view := unlockFlagDefinitionResponse(definition)
	return characterUnlockFlagView{
		SourceSlot:    view.SourceSlot,
		PublicHash:    view.PublicHash,
		PublicHashHex: view.PublicHashHex,
		RuntimeID:     view.RuntimeID,
		RuntimeIDHex:  view.RuntimeIDHex,
		Name:          view.Name,
		Annotation:    view.Annotation,
		UsageCount:    view.UsageCount,
		Usages:        view.Usages,
		Effective:     effective,
	}
}

func unlockFlagSourceResponse() map[string]any {
	return map[string]any{
		"package":                    investment.UnlockFlagPackageName,
		"tag":                        fmt.Sprintf("0x%08x", investment.UnlockFlagTag),
		"reference":                  fmt.Sprintf("0x%08x", investment.UnlockFlagReference),
		"selected_array_offset":      fmt.Sprintf("0x%x", investment.UnlockFlagTableOffset),
		"record_width":               investment.UnlockFlagRecordWidth,
		"record_count":               investment.UnlockFlagCount,
		"wire_capacity":              investment.UnlockFlagCapacity,
		"source_row_sha256":          investment.UnlockFlagRowSHA256,
		"normalized_registry_sha256": investment.UnlockFlagRegistrySHA256,
		"package_fields":             []string{"source_slot (record index)", "public_hash", "runtime_id"},
		"package_has_names":          false,
		"annotation_note":            "name, annotation, and usages are reverse-engineering joins, not display names stored in this package row",
		"catalog_note":               "derived names identify known consumers and are not claims that a flag exclusively controls that feature",
	}
}

func unlockFlagValueSemanticsResponse() map[string]any {
	return map[string]any{
		"encoding":         "raw_selected_character_three_bit_status",
		"minimum":          0,
		"maximum":          7,
		"boolean_coercion": false,
	}
}
