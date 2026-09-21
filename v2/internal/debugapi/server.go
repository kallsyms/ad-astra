package debugapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type Dispatcher interface {
	Sessions() []bap.SessionInfo
	DispatchDebugEvent(context.Context, bap.DebugEvent) (map[string]any, error)
}

type Server struct {
	Store      *db.Store
	Dispatcher Dispatcher
}

type eventRequest struct {
	Type      string          `json:"type"`
	SessionID string          `json:"session_id"`
	Payload   json.RawMessage `json:"payload"`
}

type cutscenePlayRequest struct {
	Cutscene  string `json:"cutscene"`
	SessionID string `json:"session_id"`
	DryRun    bool   `json:"dry_run"`
}

type itemReceivedRequest struct {
	CharacterID                  string              `json:"character_id"`
	OwnerAccountID               string              `json:"owner_account_id"`
	RuntimeKeyHex                string              `json:"runtime_key_hex"`
	PublicHash                   int64               `json:"public_hash"`
	RawBAPKind                   debugUint16Param    `json:"raw_bap_kind"`
	CompactItemKind              debugUint16Param    `json:"compact_item_kind"`
	Name                         string              `json:"name"`
	Bucket                       string              `json:"bucket"`
	Container                    string              `json:"container"`
	PowerLevel                   int                 `json:"power_level"`
	Quantity                     int                 `json:"quantity"`
	StackCount                   int                 `json:"stack_count"`
	Locked                       bool                `json:"locked"`
	Plugs                        []db.GrantPlugInput `json:"plugs"`
	Marker                       string              `json:"marker"`
	Sequence                     debugUint32Param    `json:"sequence"`
	SelectedReferenceMode        string              `json:"selected_reference_mode"`
	SelectedReferenceCount       debugUint32Param    `json:"selected_reference_count"`
	SelectedSlot                 *int                `json:"selected_slot"`
	DispatchGeneratedCompletion  bool                `json:"dispatch_generated_completion"`
	GeneratedContext             debugUint32Param    `json:"generated_context"`
	SessionID                    string              `json:"session_id"`
	DryRun                       bool                `json:"dry_run"`
	DispatchConstructedInventory bool                `json:"dispatch_constructed_inventory"`
}

type lastDestinationRequest struct {
	CharacterID     string `json:"character_id"`
	Destination     string `json:"destination"`
	OrbitBackground string `json:"orbit_background"`
	ProjectionMode  string `json:"projection_mode"`
	DryRun          bool   `json:"dry_run"`
}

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

type questProgressionRequest struct {
	CharacterID                 string           `json:"character_id"`
	Quest                       string           `json:"quest"`
	Marker                      string           `json:"marker"`
	Step                        string           `json:"step"`
	Sequence                    debugUint32Param `json:"sequence"`
	SkipCompanionState          bool             `json:"skip_companion_state"`
	DispatchGeneratedCompletion bool             `json:"dispatch_generated_completion"`
	GeneratedContext            debugUint32Param `json:"generated_context"`
	SessionID                   string           `json:"session_id"`
	DryRun                      bool             `json:"dry_run"`
}

type questDebugRequest struct {
	Action                 string           `json:"action"`
	CharacterID            string           `json:"character_id"`
	OwnerAccountID         string           `json:"owner_account_id"`
	RuntimeKeyHex          string           `json:"runtime_key_hex"`
	NewRuntimeKeyHex       string           `json:"new_runtime_key_hex"`
	Quest                  string           `json:"quest"`
	PublicHash             debugUint32Param `json:"public_hash"`
	RawBAPKind             debugUint16Param `json:"raw_bap_kind"`
	CompactItemKind        debugUint16Param `json:"compact_item_kind"`
	WireID                 debugUint16Param `json:"wire_id"`
	TailSelector           debugUint16Param `json:"tail_selector"`
	Name                   string           `json:"name"`
	SelectedReferenceCount debugUint32Param `json:"selected_reference_count"`
	SelectedSlot           *int             `json:"selected_slot"`
	Meta0                  *int             `json:"meta0"`
	Meta1                  *int             `json:"meta1"`
	Meta2                  *int             `json:"meta2"`
	Sequence               debugUint32Param `json:"sequence"`
	SessionID              string           `json:"session_id"`
	DryRun                 bool             `json:"dry_run"`
	Dispatch               *bool            `json:"dispatch"`
}

type rahoolDecryptRequest struct {
	CharacterID            string           `json:"character_id"`
	EngramRuntimeKeyHex    string           `json:"engram_runtime_key_hex"`
	DecryptedRuntimeKeyHex string           `json:"decrypted_runtime_key_hex"`
	DecryptedRawBAPKind    debugUint16Param `json:"decrypted_raw_bap_kind"`
	RawBAPKind             debugUint16Param `json:"raw_bap_kind"`
	PublicHash             int64            `json:"public_hash"`
	Name                   string           `json:"name"`
	Bucket                 string           `json:"bucket"`
	Container              string           `json:"container"`
	StackCount             int              `json:"stack_count"`
	Marker                 string           `json:"marker"`
	Sequence               debugUint32Param `json:"sequence"`
	SessionID              string           `json:"session_id"`
	DryRun                 bool             `json:"dry_run"`
}

type debugUint16Param struct {
	Value uint16
	Set   bool
}

type debugUint32Param struct {
	Value uint32
	Set   bool
}

func (p *debugUint16Param) UnmarshalJSON(raw []byte) error {
	parsed, set, err := parseDebugUintParam(raw, 16)
	if err != nil || !set {
		return err
	}
	p.Value = uint16(parsed)
	p.Set = true
	return nil
}

func (p *debugUint32Param) UnmarshalJSON(raw []byte) error {
	parsed, set, err := parseDebugUintParam(raw, 32)
	if err != nil || !set {
		return err
	}
	p.Value = uint32(parsed)
	p.Set = true
	return nil
}

func parseDebugUintParam(raw []byte, bitSize int) (uint64, bool, error) {
	text := strings.TrimSpace(string(raw))
	if text == "" || text == "null" {
		return 0, false, nil
	}
	var parsed uint64
	var err error
	if strings.HasPrefix(text, `"`) {
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return 0, false, err
		}
		if strings.TrimSpace(value) == "" {
			return 0, false, nil
		}
		parsed, err = parseFlexibleUint(value, bitSize)
	} else {
		parsed, err = strconv.ParseUint(text, 10, bitSize)
	}
	if err != nil {
		return 0, false, err
	}
	return parsed, true, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimSuffix(r.URL.Path, "/")
	switch {
	case r.Method == http.MethodGet && path == "/debug/health":
		s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	case r.Method == http.MethodGet && path == "/debug/sessions":
		s.handleSessions(w, r)
	case r.Method == http.MethodGet && path == "/debug/accounts":
		s.handleAccounts(w, r)
	case r.Method == http.MethodGet && path == "/debug/characters":
		s.handleCharacters(w, r)
	case r.Method == http.MethodGet && path == "/debug/items":
		s.handleItems(w, r)
	case (r.Method == http.MethodGet || r.Method == http.MethodPost) && path == "/debug/bounties":
		s.handleBounties(w, r)
	case (r.Method == http.MethodGet || r.Method == http.MethodPost) && (path == "/debug/quests/progress" || path == "/debug/bounties/progress"):
		s.handleQuestProgress(w, r)
	case (r.Method == http.MethodGet || r.Method == http.MethodPost) && path == "/debug/quests":
		s.handleQuests(w, r)
	case r.Method == http.MethodGet && path == "/debug/unlock_flags":
		s.handleUnlockFlags(w, r)
	case (r.Method == http.MethodGet || r.Method == http.MethodPost) && path == "/debug/character_unlock_flags":
		s.handleCharacterUnlockFlags(w, r)
	case r.Method == http.MethodPost && path == "/debug/events":
		s.handleEvent(w, r)
	case r.Method == http.MethodPost && path == "/debug/cutscene_play":
		s.handleCutscenePlay(w, r)
	case r.Method == http.MethodPost && path == "/debug/item_received":
		s.handleItemReceived(w, r)
	case r.Method == http.MethodPost && path == "/debug/last_destination":
		s.handleLastDestination(w, r)
	case r.Method == http.MethodPost && path == "/debug/quest_progression":
		s.handleQuestProgression(w, r)
	case r.Method == http.MethodPost && path == "/debug/rahool_decrypt":
		s.handleRahoolDecrypt(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	if s.Dispatcher == nil {
		s.writeJSON(w, http.StatusOK, []bap.SessionInfo{})
		return
	}
	s.writeJSON(w, http.StatusOK, s.Dispatcher.Sessions())
}

func (s *Server) handleAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := s.Store.ListAccounts(r.Context())
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeJSON(w, http.StatusOK, accounts)
}

func (s *Server) handleCharacters(w http.ResponseWriter, r *http.Request) {
	characters, err := s.Store.ListCharacters(r.Context())
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeJSON(w, http.StatusOK, characters)
}

func (s *Server) handleItems(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.ListItems(r.Context())
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	s.writeJSON(w, http.StatusOK, items)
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
	_, character, err := s.questDebugCharacter(r.Context(), r.URL.Query().Get("character_id"))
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
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	definition, err := resolveUnlockFlagDefinition(req)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	_, character, err := s.questDebugCharacter(r.Context(), req.CharacterID)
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
	encoded, err := investment.EncodeCharacterUnlockFlags(values)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	var progressionValue any = encoded
	if len(encoded) == 0 {
		progressionValue = nil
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
	updated, err := s.Store.UpdateCharacterProgression(r.Context(), character.ID, map[string]any{
		investment.UnlockFlagProgressionKey: progressionValue,
	})
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	result["status"] = "persisted"
	result["character"] = updated
	slog.Info("debug character unlock flag persisted",
		"character_id", character.ID,
		"source_slot", definition.SourceSlot,
		"action", action,
		"value", current)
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
		copy := definition
		resolved = &copy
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

func queryBool(r *http.Request, name string) (bool, error) {
	text := strings.TrimSpace(r.URL.Query().Get(name))
	if text == "" {
		return false, nil
	}
	value, err := strconv.ParseBool(text)
	if err != nil {
		return false, fmt.Errorf("%s: %w", name, err)
	}
	return value, nil
}

type questDebugDefinition struct {
	RawBAPKind      int    `json:"raw_bap_kind"`
	RawBAPKindHex   string `json:"raw_bap_kind_hex"`
	PublicHash      uint32 `json:"public_hash"`
	PublicHashHex   string `json:"public_hash_hex"`
	Name            string `json:"name"`
	TailSelector    uint16 `json:"tail_selector"`
	TailSelectorHex string `json:"tail_selector_hex"`
	SelectedSlot    int    `json:"selected_slot"`
}

type questDebugRecord struct {
	CharacterID            string                    `json:"character_id"`
	RuntimeKeyHex          string                    `json:"runtime_key_hex"`
	PublicHash             int64                     `json:"public_hash"`
	PublicHashHex          string                    `json:"public_hash_hex,omitempty"`
	RawBAPKind             int                       `json:"raw_bap_kind"`
	RawBAPKindHex          string                    `json:"raw_bap_kind_hex"`
	Name                   string                    `json:"name"`
	Bucket                 string                    `json:"bucket,omitempty"`
	Container              string                    `json:"container,omitempty"`
	SelectedSlot           *int                      `json:"selected_slot,omitempty"`
	SelectedReferenceCount *int                      `json:"selected_reference_count,omitempty"`
	SelectedReference      *db.SelectedItemReference `json:"selected_reference,omitempty"`
	Definition             *questDebugDefinition     `json:"definition,omitempty"`
}

type preparedQuestDebugMutation struct {
	Action           string
	Character        db.Character
	ParentKeyHex     string
	Sequence         uint32
	Dispatch         bool
	ItemInput        *db.GrantItemInput
	SelectedRefInput *db.SelectedItemReferenceInput
	OldRuntimeKeyHex string
	Existing         *questDebugRecord
	BundleInput      bap.QuestUpdateBundleInput
	StateMutations   []any
}

func (s *Server) handleQuests(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		character, records, err := s.questDebugRecordsForRequest(r.Context(), r.URL.Query().Get("character_id"))
		if err != nil {
			s.writeError(w, http.StatusBadRequest, err)
			return
		}
		s.writeJSON(w, http.StatusOK, map[string]any{
			"character_id":       character.ID,
			"quests":             records,
			"known_quest_kinds":  questDebugKnownDefinitions(),
			"packet_update_path": "server-to-client BAP 0x7b p4 resource-list under 0x4000000007bad13f",
		})
		return
	}

	var req questDebugRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	action := normalizeQuestDebugAction(req.Action)
	if action == "" {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("unsupported quest action %q", req.Action))
		return
	}
	if action == "list" {
		character, records, err := s.questDebugRecordsForRequest(r.Context(), req.CharacterID)
		if err != nil {
			s.writeError(w, http.StatusBadRequest, err)
			return
		}
		s.writeJSON(w, http.StatusOK, map[string]any{
			"status":       "ok",
			"character_id": character.ID,
			"quests":       records,
		})
		return
	}

	prepared, err := s.prepareQuestDebugMutation(r.Context(), req, action)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	packetPlan, err := questUpdatePacketPlan(prepared.BundleInput)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	if !req.DryRun && !req.Sequence.Set {
		markQuestUpdatePacketPlanLiveAllocated(packetPlan, prepared.Sequence)
	}
	dispatchSequenceValue := debugQuestResponseSequenceValue(req.DryRun, req.Sequence.Set, prepared.Sequence)
	result := map[string]any{
		"status":           "dry_run",
		"dry_run":          req.DryRun,
		"action":           prepared.Action,
		"character_id":     prepared.Character.ID,
		"sequence":         dispatchSequenceValue,
		"packet_plan":      packetPlan,
		"state_mutations":  prepared.StateMutations,
		"known_incomplete": questUpdateKnownIncomplete(),
		"dispatch": map[string]any{
			"requested": !req.DryRun && prepared.Dispatch,
			"sent":      false,
			"sequence":  dispatchSequenceValue,
		},
	}
	if prepared.Existing != nil {
		result["existing_quest"] = prepared.Existing
	}
	if prepared.Action == "next_step" {
		result["chain_complete"] = prepared.ItemInput == nil
	}
	if req.DryRun {
		slog.Info("debug quests dry-run",
			"action", prepared.Action,
			"character_id", prepared.Character.ID,
			"old_runtime_key", prepared.BundleInput.OldRuntimeKeyHex,
			"runtime_key", prepared.BundleInput.RuntimeKeyHex,
			"raw_bap_kind", fmt.Sprintf("0x%04x", prepared.BundleInput.RawBAPKind),
			"packet_id", "0x7b",
			"payload_len", packetPlan["payload_len"],
			"payload_sha256", packetPlan["payload_sha256"])
		s.writeJSON(w, http.StatusOK, result)
		return
	}

	if prepared.ItemInput != nil {
		item, err := s.Store.GrantItem(r.Context(), *prepared.ItemInput)
		if err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
		result["item"] = item
		if selectedReference, err := s.Store.SelectedItemReference(r.Context(), prepared.ItemInput.CharacterID, prepared.ItemInput.RuntimeKeyHex); err == nil {
			result["selected_reference"] = selectedReference
		}
	}
	if prepared.OldRuntimeKeyHex != "" {
		removed, err := s.Store.DeleteItemByRuntimeKey(r.Context(), prepared.OldRuntimeKeyHex)
		if err != nil {
			s.writeError(w, http.StatusInternalServerError, err)
			return
		}
		result["old_runtime_removed"] = removed
	}

	if prepared.Dispatch {
		dispatchSequence := uint32(0)
		if req.Sequence.Set {
			dispatchSequence = prepared.Sequence
		}
		eventPayload := questUpdateEventPayload(prepared.BundleInput, dispatchSequence)
		dispatch, err := s.dispatchAndRecordDebugEvent(r.Context(), "quest_update_bundle", req.SessionID, eventPayload)
		dispatch["sequence"] = dispatchSequenceValue
		result["dispatch"] = dispatch
		if err != nil {
			result["status"] = "persisted_dispatch_failed"
			result["error"] = err.Error()
			s.writeJSON(w, http.StatusAccepted, result)
			return
		}
		result["status"] = "persisted_dispatched"
	} else {
		result["status"] = "persisted"
	}
	slog.Info("debug quests persisted",
		"action", prepared.Action,
		"character_id", prepared.Character.ID,
		"old_runtime_key", prepared.BundleInput.OldRuntimeKeyHex,
		"runtime_key", prepared.BundleInput.RuntimeKeyHex,
		"raw_bap_kind", fmt.Sprintf("0x%04x", prepared.BundleInput.RawBAPKind),
		"dispatch", prepared.Dispatch,
		"packet_id", "0x7b",
		"payload_len", packetPlan["payload_len"],
		"payload_sha256", packetPlan["payload_sha256"])
	s.writeJSON(w, http.StatusAccepted, result)
}

func (s *Server) handleEvent(w http.ResponseWriter, r *http.Request) {
	var req eventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	req.Type = strings.TrimSpace(req.Type)
	if req.Type == "" {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("event type is required"))
		return
	}
	if len(req.Payload) == 0 {
		req.Payload = json.RawMessage(`{}`)
	}
	eventID, err := s.Store.InsertDebugEvent(r.Context(), req.Type, req.SessionID, string(req.Payload))
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	result, err := s.applyEvent(r.Context(), eventID, req)
	status := "sent"
	if err != nil {
		status = "failed"
		result = map[string]any{"error": err.Error()}
	}
	resultJSON, _ := json.Marshal(result)
	if markErr := s.Store.MarkDebugEvent(r.Context(), eventID, status, string(resultJSON)); markErr != nil {
		slog.Warn("failed to update debug event", "event_id", eventID, "err", markErr)
	}
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	s.writeJSON(w, http.StatusAccepted, map[string]any{"id": eventID, "status": status, "result": result})
}

func (s *Server) handleCutscenePlay(w http.ResponseWriter, r *http.Request) {
	var req cutscenePlayRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	cutscene := strings.TrimSpace(req.Cutscene)
	if cutscene == "" {
		cutscene = "moon_fly_in"
	}
	result := unsupportedCutscenePlan(cutscene)
	result["dry_run"] = req.DryRun
	result["session_id"] = strings.TrimSpace(req.SessionID)
	result["packets"] = []any{}
	result["state_mutations"] = []any{}
	slog.Info("debug cutscene_play unsupported",
		"cutscene", cutscene,
		"dry_run", req.DryRun,
		"reason", result["reason"])
	s.writeJSON(w, http.StatusUnprocessableEntity, result)
}

func unsupportedCutscenePlan(cutscene string) map[string]any {
	return map[string]any{
		"status":    "unsupported",
		"supported": false,
		"cutscene":  cutscene,
		"reason": "standalone cutscene-time packet injection was live-tested and did not start a fly-in or arbitrary cutscene; " +
			"current evidence points to Director/activity launch state, not a dedicated server play-cutscene packet",
		"evidence": []string{
			"notes/quests-cutscenes-inventory-npc-deliverables.md: packet-only Moon cutscene negative on Tower baseline",
			"progress_logs/2026-06-18-cutscene-launch-correlation.md: cutscene-packet-only-towerbase-20260618",
			"captures/ps3/traffic/20260616-161919 LOG 17:18:54 launch / 17:19:25 cutscene",
			"captures/ps3/traffic/20260616-172247 LOG 17:24:37 launch / 17:25:10 cutscene",
		},
		"required_state": []string{
			"Moon Director subtype-4 request selection tuple",
			"matching 0x2a/0x2b launch response cluster",
			"0x10/0x11 activity handoff",
			"activity selected-account setup/state stream for the Moon activity",
		},
	}
}

func (s *Server) handleItemReceived(w http.ResponseWriter, r *http.Request) {
	var req itemReceivedRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	itemInput, parentKeyHex, err := s.prepareItemReceivedInput(r.Context(), req)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	marker := strings.TrimSpace(req.Marker)
	if marker == "" {
		marker = bap.ItemReceivedSterling954B
	}
	marker = bap.NormalizeItemReceivedMarker(marker)
	sequence := uint32(0x18b)
	if req.Sequence.Set {
		sequence = req.Sequence.Value
	}
	dispatchSequenceValue := debugDispatchSequenceValue(req.Sequence.Set, sequence)
	selectedReferenceInput := itemReceivedSelectedReferenceInput(itemInput, marker, req)
	itemInput.SelectedRef = &selectedReferenceInput
	bundleInput := itemReceivedBundleInput(parentKeyHex, itemInput, marker, sequence, req)
	packetPlan, err := itemReceivedPacketPlan(bundleInput)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.DispatchGeneratedCompletion {
		packetPlan["generated_completion"] = map[string]any{
			"transport":                 "bap",
			"packet_id":                 "0x0b",
			"context":                   debugDispatchContextValue(req.GeneratedContext.Set, req.GeneratedContext.Value),
			"token":                     "0x0192",
			"payload_hex":               "00c801921800000000",
			"captured_request_required": true,
			"experimental_out_of_band":  true,
		}
	}
	if !req.DryRun && !req.Sequence.Set {
		markItemReceivedPacketPlanLiveAllocated(packetPlan, sequence)
	}
	result := map[string]any{
		"status":           "dry_run",
		"dry_run":          req.DryRun,
		"marker":           marker,
		"sequence":         debugItemReceivedResponseSequenceValue(req.DryRun, req.Sequence.Set, sequence),
		"packet_plan":      packetPlan,
		"state_mutations":  []any{itemReceivedStateMutation(itemInput), itemReceivedSelectedReferenceStateMutation(selectedReferenceInput)},
		"known_incomplete": itemReceivedKnownIncomplete(),
		"dispatch": map[string]any{
			"requested": req.DispatchConstructedInventory,
			"sent":      false,
			"sequence":  dispatchSequenceValue,
			"generated_completion": map[string]any{
				"requested": req.DispatchGeneratedCompletion,
				"context":   debugDispatchContextValue(req.GeneratedContext.Set, req.GeneratedContext.Value),
				"token":     "0x0192",
				"payload":   "00c801921800000000",
			},
		},
	}
	if req.DryRun {
		slog.Info("debug item_received dry-run",
			"character_id", itemInput.CharacterID,
			"runtime_key", itemInput.RuntimeKeyHex,
			"raw_bap_kind", fmt.Sprintf("0x%04x", itemInput.RawBAPKind),
			"packet_id", "0x7b",
			"child_tokens", "0xeb4b8439,0x0eb6ac38",
			"payload_len", packetPlan["payload_len"],
			"payload_sha256", packetPlan["payload_sha256"])
		s.writeJSON(w, http.StatusOK, result)
		return
	}
	item, err := s.Store.GrantItem(r.Context(), itemInput)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	result["status"] = "persisted"
	result["item"] = item
	if selectedReference, err := s.Store.SelectedItemReference(r.Context(), itemInput.CharacterID, itemInput.RuntimeKeyHex); err == nil {
		result["selected_reference"] = selectedReference
	}
	if req.DispatchConstructedInventory {
		dispatchSequence := uint32(0)
		if req.Sequence.Set {
			dispatchSequence = sequence
		}
		payload := map[string]any{
			"parent_key_hex":           parentKeyHex,
			"runtime_key_hex":          itemInput.RuntimeKeyHex,
			"raw_bap_kind":             itemInput.RawBAPKind,
			"marker":                   marker,
			"sequence":                 dispatchSequence,
			"selected_reference_mode":  bundleInput.SelectedReferenceMode,
			"selected_reference_count": bundleInput.SelectedReferenceCount,
			"generated_completion":     req.DispatchGeneratedCompletion,
		}
		if req.GeneratedContext.Set {
			payload["generated_context"] = req.GeneratedContext.Value
		}
		if bundleInput.SelectedReferenceSlot != nil {
			payload["selected_slot"] = *bundleInput.SelectedReferenceSlot
		}
		dispatch, err := s.dispatchAndRecordDebugEvent(r.Context(), "item_received_bundle", req.SessionID, payload)
		dispatch["sequence"] = dispatchSequenceValue
		result["dispatch"] = dispatch
		if err != nil {
			result["status"] = "persisted_dispatch_failed"
			result["error"] = err.Error()
			s.writeJSON(w, http.StatusAccepted, result)
			return
		}
	}
	slog.Info("debug item_received persisted",
		"character_id", itemInput.CharacterID,
		"runtime_key", itemInput.RuntimeKeyHex,
		"raw_bap_kind", fmt.Sprintf("0x%04x", itemInput.RawBAPKind),
		"bucket", itemInput.Bucket,
		"container", itemInput.Container,
		"dispatch_constructed_inventory", req.DispatchConstructedInventory,
		"packet_id", "0x7b",
		"child_tokens", "0xeb4b8439,0x0eb6ac38",
		"payload_len", packetPlan["payload_len"],
		"payload_sha256", packetPlan["payload_sha256"])
	s.writeJSON(w, http.StatusAccepted, result)
}

func (s *Server) prepareItemReceivedInput(ctx context.Context, req itemReceivedRequest) (db.GrantItemInput, string, error) {
	selectedAccount, selectedCharacter, err := s.Store.SelectedAccount(ctx)
	if err != nil {
		return db.GrantItemInput{}, "", err
	}
	character := selectedCharacter
	if strings.TrimSpace(req.CharacterID) != "" {
		character, err = s.Store.Character(ctx, strings.TrimSpace(req.CharacterID))
		if err != nil {
			return db.GrantItemInput{}, "", err
		}
	}
	rawKind, err := req.itemKind()
	if err != nil {
		return db.GrantItemInput{}, "", err
	}
	runtimeKeyHex, err := normalizeRuntimeKeyHex(req.RuntimeKeyHex)
	if err != nil {
		return db.GrantItemInput{}, "", err
	}
	if runtimeKeyHex == "" {
		runtimeKeyHex, err = s.Store.NextItemRuntimeKey(ctx)
		if err != nil {
			return db.GrantItemInput{}, "", err
		}
	}
	ownerAccountID := strings.TrimSpace(req.OwnerAccountID)
	if ownerAccountID == "" {
		ownerAccountID = character.AccountID
	}
	if ownerAccountID == "" {
		ownerAccountID = selectedAccount.ID
	}
	bucket := strings.TrimSpace(req.Bucket)
	if bucket == "" {
		bucket = "primary"
	}
	container := strings.TrimSpace(req.Container)
	if container == "" {
		container = "backpack"
	}
	stackCount := req.StackCount
	if stackCount == 0 {
		stackCount = req.Quantity
	}
	if stackCount == 0 {
		stackCount = 1
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = fmt.Sprintf("debug-item-0x%04x", rawKind)
	}
	parentKeyHex := selectedAccount.ParentKeyHex
	if character.AccountID != "" && character.AccountID != selectedAccount.ID {
		if account, err := s.Store.Account(ctx, character.AccountID); err == nil && account.ParentKeyHex != "" {
			parentKeyHex = account.ParentKeyHex
		}
	}
	return db.GrantItemInput{
		OwnerAccountID: ownerAccountID,
		CharacterID:    character.ID,
		RuntimeKeyHex:  runtimeKeyHex,
		PublicHash:     req.PublicHash,
		RawBAPKind:     int(rawKind),
		Name:           name,
		Bucket:         bucket,
		Container:      container,
		PowerLevel:     req.PowerLevel,
		StackCount:     stackCount,
		Locked:         req.Locked,
		Plugs:          req.Plugs,
	}, parentKeyHex, nil
}

func (r itemReceivedRequest) itemKind() (uint16, error) {
	if r.CompactItemKind.Set && r.RawBAPKind.Set && r.CompactItemKind.Value != r.RawBAPKind.Value {
		return 0, fmt.Errorf("compact_item_kind 0x%04x does not match raw_bap_kind 0x%04x", r.CompactItemKind.Value, r.RawBAPKind.Value)
	}
	if r.CompactItemKind.Set {
		return r.CompactItemKind.Value, nil
	}
	if r.RawBAPKind.Set {
		return r.RawBAPKind.Value, nil
	}
	return 0, fmt.Errorf("compact_item_kind or raw_bap_kind is required")
}

func itemReceivedBundleInput(parentKeyHex string, item db.GrantItemInput, marker string, sequence uint32, req itemReceivedRequest) bap.ItemReceivedBundleInput {
	input := bap.ItemReceivedBundleInput{
		ParentKeyHex:          parentKeyHex,
		Sequence:              sequence,
		RuntimeKeyHex:         item.RuntimeKeyHex,
		RawBAPKind:            uint16(item.RawBAPKind),
		Marker:                marker,
		SelectedReferenceMode: req.SelectedReferenceMode,
		SelectedReferenceSlot: req.SelectedSlot,
	}
	if req.SelectedReferenceCount.Set {
		input.SelectedReferenceCount = req.SelectedReferenceCount.Value
	}
	return input
}

func itemReceivedSelectedReferenceInput(item db.GrantItemInput, marker string, req itemReceivedRequest) db.SelectedItemReferenceInput {
	selectedSlot := 59
	if req.SelectedSlot != nil {
		selectedSlot = *req.SelectedSlot
	}
	selectedCount := 112
	if req.SelectedReferenceCount.Set {
		selectedCount = int(req.SelectedReferenceCount.Value)
	}
	meta0 := 1
	meta1 := 109
	return db.SelectedItemReferenceInput{
		CharacterID:   item.CharacterID,
		RuntimeKeyHex: item.RuntimeKeyHex,
		RawBAPKind:    item.RawBAPKind,
		Slot:          selectedSlot,
		SelectedCount: selectedCount,
		Meta0:         &meta0,
		Meta1:         &meta1,
		Source:        marker,
	}
}

func itemReceivedPacketPlan(input bap.ItemReceivedBundleInput) (map[string]any, error) {
	payload, list, err := bap.BuildItemReceivedBundle(input)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(payload)
	selectedMode := bap.NormalizeItemReceivedSelectedReferenceMode(input.SelectedReferenceMode)
	selectedSlot := 59
	if input.SelectedReferenceSlot != nil {
		selectedSlot = *input.SelectedReferenceSlot
	}
	selectedCount := input.SelectedReferenceCount
	if selectedCount == 0 {
		selectedCount = 112
	}
	selectedBodyLen := 0
	runtimeBodyLen := 0
	for _, parent := range list.Parents {
		for _, child := range parent.Children {
			switch child.Token {
			case bap.BAP7BTokenSelectedActivity:
				selectedBodyLen = len(child.Body)
			case bap.BAP7BTokenRuntimeItem:
				runtimeBodyLen = len(child.Body)
			}
		}
	}
	return map[string]any{
		"transport":                 "bap",
		"packet_id":                 "0x7b",
		"context":                   2,
		"sequence":                  fmt.Sprintf("0x%x", input.Sequence),
		"constructed":               true,
		"uses_runtime_capture_file": false,
		"embedded_fixture":          true,
		"marker":                    input.Marker,
		"source":                    "captures/ps3/traffic/20260616-161919 frame_order=85773",
		"selected_reference_mode":   selectedMode,
		"payload_len":               len(payload),
		"payload_sha256":            hex.EncodeToString(sum[:]),
		"parent_count":              list.ParentCount(),
		"child_count":               list.ChildCount(),
		"parents": []any{map[string]any{
			"type":         4,
			"key":          input.ParentKeyHex,
			"sequence":     fmt.Sprintf("0x%x", input.Sequence),
			"flags":        0,
			"child_count":  2,
			"child_tokens": []string{"0xeb4b8439", "0x0eb6ac38"},
			"children": []any{map[string]any{
				"token":             "0xeb4b8439",
				"key":               "0x200000000ef35ec8",
				"body_len":          selectedBodyLen,
				"selected_slot":     selectedSlot,
				"selected_count":    selectedCount,
				"selected_metadata": "1,109,-",
				"raw_bap_kind":      fmt.Sprintf("0x%04x", input.RawBAPKind),
				"runtime_key_hex":   input.RuntimeKeyHex,
			}, map[string]any{
				"token":        "0x0eb6ac38",
				"key":          input.RuntimeKeyHex,
				"body_len":     runtimeBodyLen,
				"raw_bap_kind": fmt.Sprintf("0x%04x", input.RawBAPKind),
			}},
		}},
	}, nil
}

func itemReceivedStateMutation(item db.GrantItemInput) map[string]any {
	return map[string]any{
		"action":           "grant_item",
		"owner_account_id": item.OwnerAccountID,
		"character_id":     item.CharacterID,
		"runtime_key_hex":  item.RuntimeKeyHex,
		"public_hash":      item.PublicHash,
		"raw_bap_kind":     fmt.Sprintf("0x%04x", item.RawBAPKind),
		"name":             item.Name,
		"bucket":           item.Bucket,
		"container":        item.Container,
		"power_level":      item.PowerLevel,
		"stack_count":      item.StackCount,
		"locked":           item.Locked,
	}
}

func itemReceivedSelectedReferenceStateMutation(ref db.SelectedItemReferenceInput) map[string]any {
	mutation := map[string]any{
		"action":          "upsert_selected_item_reference",
		"character_id":    ref.CharacterID,
		"runtime_key_hex": ref.RuntimeKeyHex,
		"raw_bap_kind":    fmt.Sprintf("0x%04x", ref.RawBAPKind),
		"slot":            ref.Slot,
		"selected_count":  ref.SelectedCount,
		"source":          ref.Source,
	}
	if ref.Meta0 != nil {
		mutation["meta0"] = *ref.Meta0
	}
	if ref.Meta1 != nil {
		mutation["meta1"] = *ref.Meta1
	}
	if ref.Meta2 != nil {
		mutation["meta2"] = *ref.Meta2
	}
	return mutation
}

func itemReceivedKnownIncomplete() []string {
	return []string{
		"typed_sparse selected-reference construction is available for comparison but is not live-accepted yet",
		"captured generated-completion cadence is available as an opt-in experiment, but the real retail sequence is tied to an in-flight client 0x0192 request context",
		"acquisition/history counters are not modeled independently in the DB because no separate counter row has been proven yet",
		"notification-only behavior without inventory admission has not been separated from the accepted resource bundle",
	}
}

func markItemReceivedPacketPlanLiveAllocated(packetPlan map[string]any, templateSequence uint32) {
	templatePayloadSHA, _ := packetPlan["payload_sha256"].(string)
	packetPlan["sequence"] = "live_next_resource_sequence"
	packetPlan["payload_sha256"] = "depends_on_live_resource_sequence"
	packetPlan["template_sequence"] = fmt.Sprintf("0x%x", templateSequence)
	packetPlan["template_payload_sha256"] = templatePayloadSHA
	if parents, ok := packetPlan["parents"].([]any); ok && len(parents) > 0 {
		if parent, ok := parents[0].(map[string]any); ok {
			parent["sequence"] = "live_next_resource_sequence"
			parent["template_sequence"] = fmt.Sprintf("0x%x", templateSequence)
		}
	}
}

func debugItemReceivedResponseSequenceValue(dryRun bool, explicit bool, sequence uint32) any {
	if dryRun || explicit {
		return sequence
	}
	return "live_next_resource_sequence"
}

func (s *Server) prepareQuestDebugMutation(ctx context.Context, req questDebugRequest, action string) (preparedQuestDebugMutation, error) {
	account, character, err := s.questDebugCharacter(ctx, req.CharacterID)
	if err != nil {
		return preparedQuestDebugMutation{}, err
	}
	refs, err := s.Store.ListSelectedItemReferences(ctx, character.ID)
	if err != nil {
		return preparedQuestDebugMutation{}, err
	}
	records, err := s.listQuestDebugRecords(ctx, character.ID)
	if err != nil {
		return preparedQuestDebugMutation{}, err
	}
	sequence := uint32(0x107)
	if req.Sequence.Set {
		sequence = req.Sequence.Value
	}
	prepared := preparedQuestDebugMutation{
		Action:       action,
		Character:    character,
		ParentKeyHex: account.ParentKeyHex,
		Sequence:     sequence,
		Dispatch:     questDebugDispatchRequested(req.Dispatch),
	}

	switch action {
	case "add":
		rawKind, publicHash, def, hasDef, err := questDebugResolveKind(req)
		if err != nil {
			return preparedQuestDebugMutation{}, err
		}
		slot := questDebugSelectedSlot(req, def, hasDef, records)
		existing := questDebugRecordBySlot(records, slot)
		runtimeKeyHex, err := normalizeRuntimeKeyHex(req.RuntimeKeyHex)
		if err != nil {
			return preparedQuestDebugMutation{}, err
		}
		if runtimeKeyHex == "" {
			runtimeKeyHex, err = s.Store.NextItemRuntimeKey(ctx)
			if err != nil {
				return preparedQuestDebugMutation{}, err
			}
		}
		selectedCount := questDebugSelectedCount(req, refs)
		meta, meta32, err := questDebugSelectedMeta(req, action, selectedCount, existing)
		if err != nil {
			return preparedQuestDebugMutation{}, err
		}
		itemInput := questDebugGrantItemInput(account, character, req, runtimeKeyHex, rawKind, publicHash, def, hasDef)
		selectedRef := db.SelectedItemReferenceInput{
			CharacterID:   character.ID,
			RuntimeKeyHex: runtimeKeyHex,
			RawBAPKind:    int(rawKind),
			Slot:          slot,
			SelectedCount: selectedCount,
			Meta0:         meta[0],
			Meta1:         meta[1],
			Meta2:         meta[2],
			Source:        "debug_quest_update:add",
		}
		itemInput.SelectedRef = &selectedRef
		prepared.ItemInput = &itemInput
		prepared.SelectedRefInput = &selectedRef
		prepared.Existing = existing
		if existing != nil && existing.RuntimeKeyHex != runtimeKeyHex {
			prepared.OldRuntimeKeyHex = existing.RuntimeKeyHex
		}
		tailSelector := questDebugTailSelector(req, def, hasDef)
		prepared.BundleInput = bap.QuestUpdateBundleInput{
			ParentKeyHex:             account.ParentKeyHex,
			Sequence:                 sequence,
			OldRuntimeKeyHex:         prepared.OldRuntimeKeyHex,
			RuntimeKeyHex:            runtimeKeyHex,
			RawBAPKind:               rawKind,
			TailSelector:             tailSelector,
			SelectedReferenceCount:   uint32(selectedCount),
			SelectedSlot:             slot,
			SelectedMeta:             meta32,
			IncludeSelectedReference: true,
		}
		if prepared.OldRuntimeKeyHex != "" {
			prepared.StateMutations = append(prepared.StateMutations, map[string]any{
				"action":          "delete_item",
				"runtime_key_hex": prepared.OldRuntimeKeyHex,
				"reason":          "selected quest slot replacement",
			})
		}
		prepared.StateMutations = append(prepared.StateMutations, itemReceivedStateMutation(itemInput), itemReceivedSelectedReferenceStateMutation(selectedRef))
	case "next_step":
		existing, err := questDebugFindRecord(records, req)
		if err != nil {
			return preparedQuestDebugMutation{}, err
		}
		if existing.RawBAPKind <= 0 || existing.RawBAPKind >= 0xffff {
			return preparedQuestDebugMutation{}, fmt.Errorf("cannot advance raw BAP kind 0x%04x", existing.RawBAPKind)
		}
		step, chainHash, ok := investment.QuestChainStepByKind(uint16(existing.RawBAPKind))
		if !ok {
			return preparedQuestDebugMutation{}, fmt.Errorf("quest step 0x%04x has no declared successor definition", existing.RawBAPKind)
		}
		if step.SuccessorHash == 0 {
			// Sandbox advancement removes the final step, without claiming rewards
			// or inferring a grant from the next numerical item kind.
			prepared.Existing = existing
			prepared.OldRuntimeKeyHex = existing.RuntimeKeyHex
			prepared.BundleInput = bap.QuestUpdateBundleInput{
				ParentKeyHex: account.ParentKeyHex, Sequence: sequence,
				OldRuntimeKeyHex: existing.RuntimeKeyHex,
			}
			prepared.StateMutations = []any{map[string]any{
				"action": "delete_item", "runtime_key_hex": existing.RuntimeKeyHex,
				"reason": "end of declared quest chain",
			}}
			break
		}
		next, ok := investment.APIItemByHash(step.SuccessorHash)
		if !ok || next.QuestlineHash != chainHash {
			return preparedQuestDebugMutation{}, fmt.Errorf("quest successor %d is unavailable or belongs to another chain", step.SuccessorHash)
		}
		rawKind, publicHash := next.RawKind, next.Hash
		def, hasDef := bap.KnownQuestKindByRawKind(rawKind)
		runtimeKeyHex, err := normalizeRuntimeKeyHex(req.NewRuntimeKeyHex)
		if err != nil {
			return preparedQuestDebugMutation{}, fmt.Errorf("new_runtime_key_hex: %w", err)
		}
		if runtimeKeyHex == "" {
			runtimeKeyHex, err = s.Store.NextItemRuntimeKey(ctx)
			if err != nil {
				return preparedQuestDebugMutation{}, err
			}
		}
		slot := questDebugExistingSlot(existing, req, def, hasDef)
		selectedCount := questDebugSelectedCount(req, refs)
		meta, meta32, err := questDebugSelectedMeta(req, action, selectedCount, existing)
		if err != nil {
			return preparedQuestDebugMutation{}, err
		}
		itemInput := questDebugGrantItemInput(account, character, req, runtimeKeyHex, rawKind, publicHash, def, hasDef)
		selectedRef := db.SelectedItemReferenceInput{
			CharacterID:   character.ID,
			RuntimeKeyHex: runtimeKeyHex,
			RawBAPKind:    int(rawKind),
			Slot:          slot,
			SelectedCount: selectedCount,
			Meta0:         meta[0],
			Meta1:         meta[1],
			Meta2:         meta[2],
			Source:        "debug_quest_update:next_step",
		}
		itemInput.SelectedRef = &selectedRef
		prepared.ItemInput = &itemInput
		prepared.SelectedRefInput = &selectedRef
		prepared.Existing = existing
		if existing.RuntimeKeyHex != runtimeKeyHex {
			prepared.OldRuntimeKeyHex = existing.RuntimeKeyHex
		}
		tailSelector := questDebugTailSelector(req, def, hasDef)
		prepared.BundleInput = bap.QuestUpdateBundleInput{
			ParentKeyHex:             account.ParentKeyHex,
			Sequence:                 sequence,
			OldRuntimeKeyHex:         prepared.OldRuntimeKeyHex,
			RuntimeKeyHex:            runtimeKeyHex,
			RawBAPKind:               rawKind,
			TailSelector:             tailSelector,
			SelectedReferenceCount:   uint32(selectedCount),
			SelectedSlot:             slot,
			SelectedMeta:             meta32,
			IncludeSelectedReference: true,
		}
		if prepared.OldRuntimeKeyHex != "" {
			prepared.StateMutations = append(prepared.StateMutations, map[string]any{
				"action":          "delete_item",
				"runtime_key_hex": prepared.OldRuntimeKeyHex,
				"reason":          "quest next_step tombstone",
			})
		}
		prepared.StateMutations = append(prepared.StateMutations, itemReceivedStateMutation(itemInput), itemReceivedSelectedReferenceStateMutation(selectedRef))
	case "delete":
		existing, err := questDebugFindRecord(records, req)
		if err != nil {
			return preparedQuestDebugMutation{}, err
		}
		prepared.Existing = existing
		prepared.OldRuntimeKeyHex = existing.RuntimeKeyHex
		prepared.BundleInput = bap.QuestUpdateBundleInput{
			ParentKeyHex:     account.ParentKeyHex,
			Sequence:         sequence,
			OldRuntimeKeyHex: existing.RuntimeKeyHex,
		}
		prepared.StateMutations = append(prepared.StateMutations, map[string]any{
			"action":          "delete_item",
			"runtime_key_hex": existing.RuntimeKeyHex,
		})
	default:
		return preparedQuestDebugMutation{}, fmt.Errorf("unsupported quest action %q", action)
	}
	return prepared, nil
}

func (s *Server) questDebugRecordsForRequest(ctx context.Context, characterID string) (db.Character, []questDebugRecord, error) {
	_, character, err := s.questDebugCharacter(ctx, characterID)
	if err != nil {
		return db.Character{}, nil, err
	}
	records, err := s.listQuestDebugRecords(ctx, character.ID)
	return character, records, err
}

func (s *Server) questDebugCharacter(ctx context.Context, characterID string) (db.Account, db.Character, error) {
	selectedAccount, selectedCharacter, err := s.Store.SelectedAccount(ctx)
	if err != nil {
		return db.Account{}, db.Character{}, err
	}
	character := selectedCharacter
	if strings.TrimSpace(characterID) != "" {
		character, err = s.Store.Character(ctx, strings.TrimSpace(characterID))
		if err != nil {
			return db.Account{}, db.Character{}, err
		}
	}
	account := selectedAccount
	if character.AccountID != "" && character.AccountID != selectedAccount.ID {
		if loaded, err := s.Store.Account(ctx, character.AccountID); err == nil {
			account = loaded
		}
	}
	return account, character, nil
}

func (s *Server) listQuestDebugRecords(ctx context.Context, characterID string) ([]questDebugRecord, error) {
	items, err := s.Store.ItemsForCharacter(ctx, characterID)
	if err != nil {
		return nil, err
	}
	refs, err := s.Store.ListSelectedItemReferences(ctx, characterID)
	if err != nil {
		return nil, err
	}
	itemsByRuntime := map[string]db.Item{}
	for _, item := range items {
		itemsByRuntime[item.RuntimeKeyHex] = item
	}
	seen := map[string]bool{}
	records := []questDebugRecord{}
	for _, ref := range refs {
		if !questDebugIsQuestReference(ref) {
			continue
		}
		item, ok := itemsByRuntime[ref.RuntimeKeyHex]
		var itemPtr *db.Item
		if ok {
			itemCopy := item
			itemPtr = &itemCopy
		}
		refCopy := ref
		records = append(records, questDebugRecordFromItemAndRef(characterID, itemPtr, &refCopy))
		seen[ref.RuntimeKeyHex] = true
	}
	for _, item := range items {
		if seen[item.RuntimeKeyHex] || !questDebugIsQuestItem(item) {
			continue
		}
		itemCopy := item
		records = append(records, questDebugRecordFromItemAndRef(characterID, &itemCopy, nil))
	}
	return records, nil
}

func questDebugIsQuestReference(ref db.SelectedItemReference) bool {
	if ref.Slot >= 278 && ref.Slot <= 284 {
		return true
	}
	_, ok := bap.KnownQuestKindByRawKind(uint16(ref.RawBAPKind))
	return ok
}

func questDebugIsQuestItem(item db.Item) bool {
	if item.Bucket == "quest" {
		return true
	}
	_, ok := bap.KnownQuestKindByRawKind(uint16(item.RawBAPKind))
	return ok
}

func questDebugRecordFromItemAndRef(characterID string, item *db.Item, ref *db.SelectedItemReference) questDebugRecord {
	record := questDebugRecord{CharacterID: characterID}
	rawKind := 0
	if item != nil {
		record.RuntimeKeyHex = item.RuntimeKeyHex
		record.PublicHash = item.PublicHash
		record.Name = item.Name
		record.Bucket = item.Bucket
		record.Container = item.Container
		rawKind = item.RawBAPKind
	}
	if ref != nil {
		if record.RuntimeKeyHex == "" {
			record.RuntimeKeyHex = ref.RuntimeKeyHex
		}
		rawKind = ref.RawBAPKind
		slot := ref.Slot
		count := ref.SelectedCount
		refCopy := *ref
		record.SelectedSlot = &slot
		record.SelectedReferenceCount = &count
		record.SelectedReference = &refCopy
	}
	record.RawBAPKind = rawKind
	record.RawBAPKindHex = fmt.Sprintf("0x%04x", rawKind)
	if record.PublicHash != 0 {
		record.PublicHashHex = fmt.Sprintf("0x%08x", uint32(record.PublicHash))
	}
	if def, ok := bap.KnownQuestKindByRawKind(uint16(rawKind)); ok {
		definition := questDebugDefinitionFromBAP(def)
		record.Definition = &definition
		if record.PublicHash == 0 {
			record.PublicHash = int64(def.PublicHash)
			record.PublicHashHex = fmt.Sprintf("0x%08x", def.PublicHash)
		}
		if record.Name == "" {
			record.Name = def.Name
		}
	}
	return record
}

func questDebugResolveKind(req questDebugRequest) (uint16, uint32, bap.QuestKindDefinition, bool, error) {
	rawKind, rawSet, err := questDebugRequestedKind(req)
	if err != nil {
		return 0, 0, bap.QuestKindDefinition{}, false, err
	}
	def := bap.QuestKindDefinition{}
	hasDef := false
	if req.PublicHash.Set {
		if resolved, ok := bap.KnownQuestKindByPublicHash(req.PublicHash.Value); ok {
			if rawSet && rawKind != resolved.RawBAPKind {
				return 0, 0, bap.QuestKindDefinition{}, false, fmt.Errorf("public_hash 0x%08x resolves to wire_id 0x%04x, not 0x%04x", req.PublicHash.Value, resolved.RawBAPKind, rawKind)
			}
			rawKind = resolved.RawBAPKind
			rawSet = true
			def = resolved
			hasDef = true
		} else if !rawSet {
			return 0, 0, bap.QuestKindDefinition{}, false, fmt.Errorf("public_hash 0x%08x is not in the known active quest kind table; pass wire_id/raw_bap_kind explicitly", req.PublicHash.Value)
		}
	}
	for _, name := range []string{req.Quest, req.Name} {
		if resolved, ok := bap.KnownQuestKindByName(name); ok {
			if rawSet && rawKind != resolved.RawBAPKind {
				return 0, 0, bap.QuestKindDefinition{}, false, fmt.Errorf("quest/name %q resolves to wire_id 0x%04x, not 0x%04x", name, resolved.RawBAPKind, rawKind)
			}
			rawKind = resolved.RawBAPKind
			rawSet = true
			def = resolved
			hasDef = true
			break
		}
	}
	if !rawSet {
		return 0, 0, bap.QuestKindDefinition{}, false, fmt.Errorf("wire_id, compact_item_kind, raw_bap_kind, public_hash, or known quest/name is required")
	}
	if !hasDef {
		if resolved, ok := bap.KnownQuestKindByRawKind(rawKind); ok {
			def = resolved
			hasDef = true
		}
	}
	publicHash := uint32(0)
	if req.PublicHash.Set {
		publicHash = req.PublicHash.Value
	} else if hasDef {
		publicHash = def.PublicHash
	}
	return rawKind, publicHash, def, hasDef, nil
}

func questDebugRequestedKind(req questDebugRequest) (uint16, bool, error) {
	var rawKind uint16
	rawSet := false
	set := func(name string, value uint16) error {
		if rawSet && rawKind != value {
			return fmt.Errorf("%s 0x%04x does not match requested wire/raw kind 0x%04x", name, value, rawKind)
		}
		rawKind = value
		rawSet = true
		return nil
	}
	if req.WireID.Set {
		if err := set("wire_id", req.WireID.Value); err != nil {
			return 0, false, err
		}
	}
	if req.CompactItemKind.Set {
		if err := set("compact_item_kind", req.CompactItemKind.Value); err != nil {
			return 0, false, err
		}
	}
	if req.RawBAPKind.Set {
		if err := set("raw_bap_kind", req.RawBAPKind.Value); err != nil {
			return 0, false, err
		}
	}
	return rawKind, rawSet, nil
}

func questDebugGrantItemInput(account db.Account, character db.Character, req questDebugRequest, runtimeKeyHex string, rawKind uint16, publicHash uint32, def bap.QuestKindDefinition, hasDef bool) db.GrantItemInput {
	ownerAccountID := strings.TrimSpace(req.OwnerAccountID)
	if ownerAccountID == "" {
		ownerAccountID = character.AccountID
	}
	if ownerAccountID == "" {
		ownerAccountID = account.ID
	}
	name := strings.TrimSpace(req.Name)
	if name == "" && hasDef {
		name = def.Name
	}
	if name == "" {
		name = strings.TrimSpace(req.Quest)
	}
	if name == "" {
		name = fmt.Sprintf("debug-quest-0x%04x", rawKind)
	}
	return db.GrantItemInput{
		OwnerAccountID: ownerAccountID,
		CharacterID:    character.ID,
		RuntimeKeyHex:  runtimeKeyHex,
		PublicHash:     int64(publicHash),
		RawBAPKind:     int(rawKind),
		Name:           name,
		Bucket:         "quest",
		Container:      "inventory",
		StackCount:     1,
	}
}

func questDebugSelectedSlot(req questDebugRequest, def bap.QuestKindDefinition, hasDef bool, records []questDebugRecord) int {
	if req.SelectedSlot != nil {
		return *req.SelectedSlot
	}
	if hasDef && def.SelectedSlot >= 0 {
		return def.SelectedSlot
	}
	used := map[int]bool{}
	for _, record := range records {
		if record.SelectedSlot != nil {
			used[*record.SelectedSlot] = true
		}
	}
	for slot := 278; slot <= 284; slot++ {
		if !used[slot] {
			return slot
		}
	}
	return 278
}

func questDebugTailSelector(req questDebugRequest, def bap.QuestKindDefinition, hasDef bool) uint16 {
	if req.TailSelector.Set {
		return req.TailSelector.Value
	}
	if hasDef {
		return def.TailSelector
	}
	return 0
}

func questDebugExistingSlot(existing *questDebugRecord, req questDebugRequest, def bap.QuestKindDefinition, hasDef bool) int {
	if req.SelectedSlot != nil {
		return *req.SelectedSlot
	}
	if existing != nil && existing.SelectedSlot != nil {
		return *existing.SelectedSlot
	}
	if hasDef && def.SelectedSlot >= 0 {
		return def.SelectedSlot
	}
	return 278
}

func questDebugSelectedCount(req questDebugRequest, refs []db.SelectedItemReference) int {
	if req.SelectedReferenceCount.Set {
		return int(req.SelectedReferenceCount.Value)
	}
	maxCount := 0
	for _, ref := range refs {
		if ref.SelectedCount > maxCount {
			maxCount = ref.SelectedCount
		}
	}
	if maxCount == 0 {
		return 1
	}
	return maxCount + 1
}

func questDebugSelectedMeta(req questDebugRequest, action string, selectedCount int, existing *questDebugRecord) ([3]*int, [3]*int32, error) {
	meta := [3]*int{req.Meta0, req.Meta1, req.Meta2}
	if meta[0] == nil && action == "add" && existing == nil {
		value := 1
		meta[0] = &value
	}
	if meta[1] == nil {
		value := selectedCount - 1
		if value < 0 {
			value = 0
		}
		meta[1] = &value
	}
	if meta[2] == nil && action == "next_step" && existing != nil && existing.SelectedReference != nil && existing.SelectedReference.Meta2 != nil {
		value := *existing.SelectedReference.Meta2
		meta[2] = &value
	}
	meta32 := [3]*int32{}
	for i, value := range meta {
		if value == nil {
			continue
		}
		if *value < -0x80000000 || *value > 0x7fffffff {
			return [3]*int{}, [3]*int32{}, fmt.Errorf("meta%d value %d overflows i32", i, *value)
		}
		converted := int32(*value)
		meta32[i] = &converted
	}
	return meta, meta32, nil
}

func questDebugRecordBySlot(records []questDebugRecord, slot int) *questDebugRecord {
	for _, record := range records {
		if record.SelectedSlot != nil && *record.SelectedSlot == slot {
			copyRecord := record
			return &copyRecord
		}
	}
	return nil
}

func questDebugFindRecord(records []questDebugRecord, req questDebugRequest) (*questDebugRecord, error) {
	runtimeKeyHex, err := normalizeRuntimeKeyHex(req.RuntimeKeyHex)
	if err != nil {
		return nil, err
	}
	if runtimeKeyHex != "" {
		for _, record := range records {
			if record.RuntimeKeyHex == runtimeKeyHex {
				copyRecord := record
				return &copyRecord, nil
			}
		}
		return nil, fmt.Errorf("quest runtime_key_hex %s not found", runtimeKeyHex)
	}
	if req.SelectedSlot != nil {
		if record := questDebugRecordBySlot(records, *req.SelectedSlot); record != nil {
			return record, nil
		}
		return nil, fmt.Errorf("quest selected_slot %d not found", *req.SelectedSlot)
	}
	if rawKind, rawSet, err := questDebugRequestedKind(req); err != nil {
		return nil, err
	} else if rawSet {
		for _, record := range records {
			if record.RawBAPKind == int(rawKind) {
				copyRecord := record
				return &copyRecord, nil
			}
		}
		return nil, fmt.Errorf("quest wire/raw kind 0x%04x not found", rawKind)
	}
	if req.PublicHash.Set {
		for _, record := range records {
			if uint32(record.PublicHash) == req.PublicHash.Value {
				copyRecord := record
				return &copyRecord, nil
			}
		}
		if def, ok := bap.KnownQuestKindByPublicHash(req.PublicHash.Value); ok {
			for _, record := range records {
				if record.RawBAPKind == int(def.RawBAPKind) {
					copyRecord := record
					return &copyRecord, nil
				}
			}
		}
		return nil, fmt.Errorf("quest public_hash 0x%08x not found", req.PublicHash.Value)
	}
	for _, name := range []string{req.Quest, req.Name} {
		if strings.TrimSpace(name) == "" {
			continue
		}
		if def, ok := bap.KnownQuestKindByName(name); ok {
			for _, record := range records {
				if record.RawBAPKind == int(def.RawBAPKind) {
					copyRecord := record
					return &copyRecord, nil
				}
			}
		}
		needle := normalizeQuestDebugName(name)
		for _, record := range records {
			if strings.Contains(normalizeQuestDebugName(record.Name), needle) {
				copyRecord := record
				return &copyRecord, nil
			}
		}
		return nil, fmt.Errorf("quest/name %q not found", name)
	}
	if len(records) == 1 {
		copyRecord := records[0]
		return &copyRecord, nil
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("character has no persisted debug quests; add one first or specify a runtime row from known state")
	}
	return nil, fmt.Errorf("multiple quests exist; specify runtime_key_hex, selected_slot, wire_id/raw_bap_kind, public_hash, or quest/name")
}

func normalizeQuestDebugAction(action string) string {
	text := strings.ToLower(strings.TrimSpace(action))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	switch text {
	case "", "list", "ls":
		return "list"
	case "add", "create", "grant", "insert":
		return "add"
	case "delete", "del", "remove", "rm":
		return "delete"
	case "next", "next_step", "advance", "advance_step":
		return "next_step"
	default:
		return ""
	}
}

func normalizeQuestDebugName(name string) string {
	text := strings.ToLower(strings.TrimSpace(name))
	text = strings.ReplaceAll(text, "_", " ")
	text = strings.ReplaceAll(text, "-", " ")
	return strings.Join(strings.Fields(text), " ")
}

func questDebugDispatchRequested(dispatch *bool) bool {
	if dispatch == nil {
		return true
	}
	return *dispatch
}

func questDebugKnownDefinitions() []questDebugDefinition {
	defs := bap.KnownQuestKinds()
	out := make([]questDebugDefinition, 0, len(defs))
	for _, def := range defs {
		out = append(out, questDebugDefinitionFromBAP(def))
	}
	return out
}

func questDebugDefinitionFromBAP(def bap.QuestKindDefinition) questDebugDefinition {
	return questDebugDefinition{
		RawBAPKind:      int(def.RawBAPKind),
		RawBAPKindHex:   fmt.Sprintf("0x%04x", def.RawBAPKind),
		PublicHash:      def.PublicHash,
		PublicHashHex:   fmt.Sprintf("0x%08x", def.PublicHash),
		Name:            def.Name,
		TailSelector:    def.TailSelector,
		TailSelectorHex: fmt.Sprintf("0x%04x", def.TailSelector),
		SelectedSlot:    def.SelectedSlot,
	}
}

func questUpdatePacketPlan(input bap.QuestUpdateBundleInput) (map[string]any, error) {
	payload, list, err := bap.BuildQuestUpdateBundle(input)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(payload)
	parent := map[string]any{}
	children := []any{}
	childTokens := []string{}
	if len(list.Parents) > 0 {
		p := list.Parents[0]
		parent["type"] = p.Type
		parent["key"] = fmt.Sprintf("0x%016x", p.Key)
		parent["sequence"] = fmt.Sprintf("0x%x", p.Sequence)
		parent["flags"] = p.Flags
		parent["child_count"] = len(p.Children)
		for _, child := range p.Children {
			token := fmt.Sprintf("0x%08x", child.Token)
			childTokens = append(childTokens, token)
			childPlan := map[string]any{
				"token":    token,
				"key":      fmt.Sprintf("0x%016x", child.Key),
				"body_len": len(child.Body),
			}
			switch child.Token {
			case bap.BAP7BTokenRuntimeItem:
				if len(child.Body) == 0 {
					childPlan["meaning"] = "tombstone quest runtime row"
				} else {
					childPlan["raw_bap_kind"] = fmt.Sprintf("0x%04x", input.RawBAPKind)
					if input.TailSelector != 0 {
						childPlan["tail_selector"] = fmt.Sprintf("0x%04x", input.TailSelector)
					} else if def, ok := bap.KnownQuestKindByRawKind(input.RawBAPKind); ok {
						childPlan["tail_selector"] = fmt.Sprintf("0x%04x", def.TailSelector)
					}
				}
			case bap.BAP7BTokenSelectedActivity:
				childPlan["selected_slot"] = input.SelectedSlot
				childPlan["selected_count"] = input.SelectedReferenceCount
				childPlan["selected_metadata"] = formatQuestSelectedMeta(input.SelectedMeta)
				childPlan["raw_bap_kind"] = fmt.Sprintf("0x%04x", input.RawBAPKind)
				childPlan["runtime_key_hex"] = input.RuntimeKeyHex
			}
			children = append(children, childPlan)
		}
		parent["child_tokens"] = childTokens
		parent["children"] = children
	}
	captureBacked := questUpdatePacketPlanIsCaptured98B9To98BA(input, list, len(payload))
	source := "constructed from active quest compact-kind/public-hash table"
	if captureBacked {
		source = "embedded June 16 0x98b9 -> 0x98ba quest-step update template"
	}
	return map[string]any{
		"transport":                 "bap",
		"packet_id":                 "0x7b",
		"context":                   2,
		"sequence":                  fmt.Sprintf("0x%x", input.Sequence),
		"constructed":               !captureBacked,
		"uses_runtime_capture_file": false,
		"embedded_fixture":          captureBacked,
		"source":                    source,
		"payload_len":               len(payload),
		"payload_sha256":            hex.EncodeToString(sum[:]),
		"parent_count":              list.ParentCount(),
		"child_count":               list.ChildCount(),
		"parents":                   []any{parent},
	}, nil
}

func questUpdatePacketPlanIsCaptured98B9To98BA(input bap.QuestUpdateBundleInput, list bap.ResourceList, payloadLen int) bool {
	if input.RawBAPKind != 0x98ba || input.SelectedSlot != 278 || input.SelectedReferenceCount != 101 || payloadLen != 4596 {
		return false
	}
	if len(list.Parents) != 1 || len(list.Parents[0].Children) != 3 {
		return false
	}
	children := list.Parents[0].Children
	return children[0].Token == bap.BAP7BTokenRuntimeItem &&
		len(children[0].Body) == 0 &&
		children[1].Token == bap.BAP7BTokenRuntimeItem &&
		len(children[1].Body) == 155 &&
		children[2].Token == bap.BAP7BTokenSelectedActivity &&
		len(children[2].Body) == 4368
}

func markQuestUpdatePacketPlanLiveAllocated(packetPlan map[string]any, templateSequence uint32) {
	templatePayloadSHA, _ := packetPlan["payload_sha256"].(string)
	packetPlan["sequence"] = "live_next_resource_sequence"
	packetPlan["payload_sha256"] = "depends_on_live_resource_sequence"
	packetPlan["template_sequence"] = fmt.Sprintf("0x%x", templateSequence)
	packetPlan["template_payload_sha256"] = templatePayloadSHA
	if parents, ok := packetPlan["parents"].([]any); ok && len(parents) > 0 {
		if parent, ok := parents[0].(map[string]any); ok {
			parent["sequence"] = "live_next_resource_sequence"
			parent["template_sequence"] = fmt.Sprintf("0x%x", templateSequence)
		}
	}
}

func questUpdateEventPayload(input bap.QuestUpdateBundleInput, sequence uint32) map[string]any {
	payload := map[string]any{
		"parent_key_hex":              input.ParentKeyHex,
		"sequence":                    sequence,
		"old_runtime_key_hex":         input.OldRuntimeKeyHex,
		"runtime_key_hex":             input.RuntimeKeyHex,
		"raw_bap_kind":                input.RawBAPKind,
		"tail_selector":               input.TailSelector,
		"selected_reference_count":    input.SelectedReferenceCount,
		"selected_slot":               input.SelectedSlot,
		"include_selected_reference":  input.IncludeSelectedReference,
		"constructed_from_debug_http": true,
	}
	if input.SelectedMeta[0] != nil {
		payload["meta0"] = *input.SelectedMeta[0]
	}
	if input.SelectedMeta[1] != nil {
		payload["meta1"] = *input.SelectedMeta[1]
	}
	if input.SelectedMeta[2] != nil {
		payload["meta2"] = *input.SelectedMeta[2]
	}
	return payload
}

func formatQuestSelectedMeta(meta [3]*int32) string {
	parts := make([]string, len(meta))
	for i, value := range meta {
		if value == nil {
			parts[i] = "-"
		} else {
			parts[i] = fmt.Sprintf("%d", *value)
		}
	}
	return strings.Join(parts, ",")
}

func questUpdateKnownIncomplete() []string {
	return []string{
		"constructed quest runtime rows set key, compact kind, and known tail selector; objective/counter rows are not generated by this endpoint",
		"delete sends a runtime-row tombstone and removes persisted state; an explicit selected-slot clear body is still unproven",
		"public_hash lookup is limited to quest kinds observed in the active 0x80a5f241 table from the June 16 captures; pass wire_id/raw_bap_kind for new discoveries",
	}
}

func (s *Server) dispatchAndRecordDebugEvent(ctx context.Context, eventType, sessionID string, payload any) (map[string]any, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	eventID, err := s.Store.InsertDebugEvent(ctx, eventType, sessionID, string(raw))
	if err != nil {
		return nil, err
	}
	result := map[string]any{
		"requested": true,
		"sent":      false,
		"event_id":  eventID,
		"type":      eventType,
	}
	status := "sent"
	if s.Dispatcher == nil {
		result["sessions"] = 0
	} else {
		dispatchResult, err := s.Dispatcher.DispatchDebugEvent(ctx, bap.DebugEvent{
			ID:        eventID,
			Type:      eventType,
			SessionID: sessionID,
			Payload:   raw,
		})
		if err != nil {
			status = "failed"
			result["error"] = err.Error()
		} else {
			result["sent"] = true
			for key, value := range dispatchResult {
				result[key] = value
			}
		}
	}
	resultJSON, _ := json.Marshal(result)
	if markErr := s.Store.MarkDebugEvent(ctx, eventID, status, string(resultJSON)); markErr != nil {
		slog.Warn("failed to update debug event", "event_id", eventID, "err", markErr)
	}
	if errText, ok := result["error"].(string); ok && errText != "" {
		return result, fmt.Errorf("%s", errText)
	}
	return result, nil
}

func normalizeRuntimeKeyHex(value string) (string, error) {
	text := strings.TrimSpace(strings.ToLower(value))
	if text == "" {
		return "", nil
	}
	text = strings.TrimPrefix(text, "0x")
	parsed, err := strconv.ParseUint(text, 16, 64)
	if err != nil {
		return "", fmt.Errorf("runtime_key_hex: %w", err)
	}
	return fmt.Sprintf("%016x", parsed), nil
}

func parseFlexibleUint(value string, bitSize int) (uint64, error) {
	text := strings.TrimSpace(strings.ToLower(value))
	if text == "" {
		return 0, fmt.Errorf("empty integer")
	}
	if strings.HasPrefix(text, "0x") {
		return strconv.ParseUint(text, 0, bitSize)
	}
	base := 10
	if strings.ContainsAny(text, "abcdef") {
		base = 16
	}
	return strconv.ParseUint(text, base, bitSize)
}

func debugDispatchSequenceValue(explicit bool, sequence uint32) any {
	if explicit {
		return sequence
	}
	return "live_next_resource_sequence"
}

func debugDispatchContextValue(explicit bool, context uint32) any {
	if explicit {
		return context
	}
	return "live_next_app_context"
}

func (s *Server) handleLastDestination(w http.ResponseWriter, r *http.Request) {
	var req lastDestinationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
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
	return []string{
		"captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl frame_order=153: Moon-unlocked selected-character inventory fixture",
		"captures/ps3/traffic/20260626-112811/decrypted/decrypted_bap.jsonl frame_order=152: post-Dark-Beyond World's Grave selected-character inventory fixture",
		"captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl frame_order=10848: same-character snapshot later replayed as Reef-positive; do not use it as a negative control",
		"captures/ps3/traffic/20260731-002503/decrypted/decrypted_bap.jsonl frame_order=152: clean same-character Reef-unlocked login fixture",
		"notes/v2-debug-api-tower-items-spawns-deliverables.md: full Moon selected-inventory replacement is the positive control; Moon items-only and summary-only probes were negative",
		".d1/runlogs/v2-debug-live-20260620-lastdestination-moonprojection/: live v2 relog projected the Moon fixture and showed the Moon orbit backdrop",
		".d1/runlogs/worldsgrave-20260626-live2/: synthetic 0x98c3 replacement without full post-Dark-Beyond state left Moon absent on the Director",
		"captures/rpcs3/destinations/20260731-reef-unlock/: selected-character packed entry 57 is live-proven sufficient and necessary for the Venus/Reef Director gate on the Tower/20260731 layout",
		"captures/rpcs3/destinations/20260731-reef-unlock/: packed entry 65 is live-proven sufficient and necessary for Mars; the historical 0..667 prefix-at-7 test leaves the Dreadnaught absent",
		"captures/rpcs3/destinations/20260731-reef-unlock/corrected-source-slot-879-dreadnaught-negative.png: corrected source slot 879 at 7 leaves the Director at Earth+Tower",
		"captures/rpcs3/destinations/20260731-reef-unlock/corrected-taken-king-campaign-slots-dreadnaught-negative.png: corrected source slots 469,470,871..880 at 7 still leave the Director at Earth+Tower",
		"EBOOT.1.24.elf Ghidra analysis: Director rendering consumes a live top-level node list, simple requirements, and compound child expressions before hiding empty nodes with bit 0x8000",
	}
}

func lastDestinationRequiredState() []string {
	return []string{
		"coherent init-time selected-character inventory 0x7b snapshot",
		"destination-specific gate state: an exact quest runtime/reference pair is sufficient for proven Moon and Venus gates, but not for Reef",
		"for Venus/Reef, selected-character packed 3-bit entry 57: value 3 is locked and value 7 is exposed; on 20416-byte bodies it starts at body bit 0x1c18b",
		"for Mars, packed entry 65: value 3 is locked and value 7 is exposed; on 20416-byte bodies it starts at body bit 0x1c1a3",
		"the wire schema reserves 2048 three-bit source slots and active 1.24 map 0x80a5f249 consumes 1628; the old 668-entry test saturated only prefix 0..667",
		"Dreadnaught source slot 879 alone and all known Taken King campaign direct-requirement slots 469,470,871..880 together are insufficient; compound and/or other Director materialization state is still required",
		"separate live verification for Director availability and orbit-background presentation",
	}
}

func lastDestinationLiveVerified(destination string, modeValue any) bool {
	mode, _ := bap.NormalizeDestinationProjectionMode(modeValue)
	return (destination == "moon" && (mode == "" || mode == bap.DestinationProjectionModeMoonInventory)) ||
		(destination == "mars" && mode == bap.DestinationProjectionModeMarsExclusionZoneFullCompanions)
}

func lastDestinationUnlockVerified(destination string, modeValue any) bool {
	mode, _ := bap.NormalizeDestinationProjectionMode(modeValue)
	switch destination {
	case "moon":
		return mode == "" ||
			mode == bap.DestinationProjectionModeMoonInventory ||
			mode == bap.DestinationProjectionModeMoonSelected98C1
	case "reef":
		return mode == "" ||
			mode == bap.DestinationProjectionModeReefInventory ||
			mode == bap.DestinationProjectionModeReefPreUnlock ||
			mode == bap.DestinationProjectionModeReefWithoutLateQuest ||
			mode == bap.DestinationProjectionModeReefTowerAddRefsSelectedEntry57 ||
			mode == bap.DestinationProjectionModeReefTowerSelectedEntry57 ||
			mode == bap.DestinationProjectionModeReefRevertSelectedEntry65 ||
			mode == bap.DestinationProjectionModeReefTowerSelectedAllEntries7
	case "mars":
		return mode == bap.DestinationProjectionModeMarsExclusionZoneFullCompanions
	default:
		return false
	}
}

func lastDestinationProjection(destination string, modeValue any) map[string]any {
	mode, _ := bap.NormalizeDestinationProjectionMode(modeValue)
	if destination == "mars" {
		if mode == "" {
			mode = bap.DestinationProjectionModeMarsExclusionZoneFullCompanions
		}
		return map[string]any{
			"applies_on":                 "next character inventory projection",
			"mode":                       mode,
			"fixture":                    bap.DefaultCharacterInventoryFixtureName,
			"source":                     "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl",
			"frame_order":                152,
			"payload_len":                23905,
			"live_verified":              mode == bap.DestinationProjectionModeMarsExclusionZoneFullCompanions,
			"live_orbit_background":      false,
			"live_destination_unlock":    mode == bap.DestinationProjectionModeMarsExclusionZoneFullCompanions,
			"result":                     "Mars revealed and Meridian Bay selectable by projecting source slot 70 to 7; Exclusion Zone launch companions use the 20260730 capture",
			"evidence_path":              "captures/rpcs3/destinations/20260731-reef-unlock/tower-selected-entry-65-mars-selectable.png",
			"supported_projection_modes": bap.SupportedDestinationProjectionModes(),
		}
	}
	if destination == "reef" {
		if mode == "" {
			mode = bap.DestinationProjectionModeReefInventory
		}
		baseFixture := bap.ResourceFixtureReefUnlockedInventory
		sourceFixture := bap.ResourceFixtureReefUnlockedInventory
		source := "captures/ps3/traffic/20260731-002503/decrypted/decrypted_bap.jsonl"
		frameOrder := 152
		payloadLen := 30407
		result := "projection mode has not been individually live-verified"
		evidencePath := ""
		liveVerified := false
		switch mode {
		case bap.DestinationProjectionModeReefInventory:
			result = "Reef exposed and selectable"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/full-reef-snapshot-director.png"
			liveVerified = true
		case bap.DestinationProjectionModeReefPreUnlock:
			baseFixture = bap.ResourceFixtureReefPreUnlockInventory
			sourceFixture = bap.ResourceFixtureReefPreUnlockInventory
			source = "captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl"
			frameOrder = 10848
			payloadLen = 31868
			result = "Reef exposed and selectable; despite its historical name, this is not a negative pre-unlock control"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/replayed-20260730-snapshot-reef-selectable.png"
			liveVerified = true
		case bap.DestinationProjectionModeReefQuest98E6:
			baseFixture = bap.DefaultCharacterInventoryFixtureName
			payloadLen = 23905
			result = "Reef absent; exact captured 0x98e6 row is not sufficient"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/exact-98e6-only-director.png"
			liveVerified = true
		case bap.DestinationProjectionModeReefQuestBlock:
			baseFixture = bap.DefaultCharacterInventoryFixtureName
			payloadLen = 24760
			result = "Reef absent; captured post-unlock visible quest block is not sufficient"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/postunlock-quest-block-only-director.png"
			liveVerified = true
		case bap.DestinationProjectionModeReefWithoutLateQuest:
			sourceFixture = bap.ResourceFixtureReefPreUnlockInventory
			source = "captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl"
			frameOrder = 10848
			result = "Reef exposed and selectable after every visible quest slot 278..284 was reverted to pre-unlock state"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/reef-snapshot-preunlock-quest-block-director.png"
			liveVerified = true
		case bap.DestinationProjectionModeReefTowerAddRefsSelectedEntry57:
			baseFixture = bap.DefaultCharacterInventoryFixtureName
			payloadLen = 30407
			result = "Reef exposed and selectable after entry 57 alone is added to the all-reference negative control"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/tower-plus-reef-refs-selected-entry-57-reef-selectable.png"
			liveVerified = true
		case bap.DestinationProjectionModeReefTowerSelectedEntry57:
			baseFixture = bap.DefaultCharacterInventoryFixtureName
			payloadLen = 23905
			result = "Tower, Venus, and Reef exposed; only packed entry 57 differs from the Tower snapshot"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/tower-selected-entry-57-reef-selectable.png"
			liveVerified = true
		case bap.DestinationProjectionModeReefRevertSelectedEntry57:
			sourceFixture = bap.DefaultCharacterInventoryFixtureName
			result = "Reef and Venus absent after only packed entry 57 is reverted to the Tower value"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/reef-full-revert-selected-entry-57-negative.png"
			liveVerified = true
		case bap.DestinationProjectionModeReefTowerSelectedEntry65:
			baseFixture = bap.DefaultCharacterInventoryFixtureName
			payloadLen = 23905
			result = "Mars revealed and Meridian Bay selectable; only packed entry 65 differs from Tower"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/tower-selected-entry-65-mars-selectable.png"
			liveVerified = true
		case bap.DestinationProjectionModeReefRevertSelectedEntry65:
			sourceFixture = bap.DefaultCharacterInventoryFixtureName
			result = "Mars absent after only packed entry 65 is reverted to Tower; Venus, Reef, Moon, Earth, Tower, and Vanguard remain"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/reef-full-revert-selected-entry-65-mars-negative.png"
			liveVerified = true
		case bap.DestinationProjectionModeReefTowerSelectedAllEntries7:
			baseFixture = bap.DefaultCharacterInventoryFixtureName
			sourceFixture = bap.DefaultCharacterInventoryFixtureName
			source = "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
			frameOrder = 152
			payloadLen = 23905
			result = "Historical packed prefix 0..667 set to 7; Venus and Mars reveal, but the Dreadnaught remains absent"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/tower-all-668-entries-7-director-no-dreadnaught.png"
			liveVerified = true
		case bap.DestinationProjectionModeReefTowerSelectedAll2048Entries7:
			baseFixture = bap.DefaultCharacterInventoryFixtureName
			sourceFixture = bap.DefaultCharacterInventoryFixtureName
			source = "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
			frameOrder = 152
			payloadLen = 23905
			result = "Unsafe diagnostic: login accepted all 2,048 schema-capacity slots at 7, replayed the intro cinematic, then rejected the activity with Urchin; no usable Director verdict"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/tower-all-2048-entries-7-activity-rejected-urchin.png"
			liveVerified = true
		case bap.DestinationProjectionModeReefTowerSelectedDreadnaughtEntry879:
			baseFixture = bap.DefaultCharacterInventoryFixtureName
			sourceFixture = bap.DefaultCharacterInventoryFixtureName
			source = "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
			frameOrder = 152
			payloadLen = 23905
			result = "Dreadnaught absent; corrected source slot 879 at 7 (historical diagnostic entry 874, body bit 0x1cb1e) leaves the Director at Earth+Tower"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/corrected-source-slot-879-dreadnaught-negative.png"
			liveVerified = true
		case bap.DestinationProjectionModeReefTowerSelectedTakenKingCampaign7:
			baseFixture = bap.DefaultCharacterInventoryFixtureName
			sourceFixture = bap.DefaultCharacterInventoryFixtureName
			source = "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
			frameOrder = 152
			payloadLen = 23905
			result = "Dreadnaught absent; corrected Taken King campaign source slots 469,470,871..880 at 7 leave the Director at Earth+Tower"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/corrected-taken-king-campaign-slots-dreadnaught-negative.png"
			liveVerified = true
		case bap.DestinationProjectionModeReefTowerAddRefsSelectedEntries5859:
			baseFixture = bap.DefaultCharacterInventoryFixtureName
			result = "Reef absent when entries 58 and 59 are retained but entry 57 is withheld"
			evidencePath = "captures/rpcs3/destinations/20260731-reef-unlock/tower-plus-reef-refs-selected-entries-58-59-reef-negative.png"
			liveVerified = true
		}
		unlockVerified := lastDestinationUnlockVerified(destination, mode)
		return map[string]any{
			"applies_on":                 "next character inventory projection",
			"mode":                       mode,
			"fixture":                    bap.ResourceFixtureReefUnlockedInventory,
			"base_fixture":               baseFixture,
			"source_fixture":             sourceFixture,
			"source":                     source,
			"frame_order":                frameOrder,
			"payload_len":                payloadLen,
			"live_verified":              liveVerified,
			"live_orbit_background":      false,
			"live_destination_unlock":    unlockVerified,
			"result":                     result,
			"evidence_path":              evidencePath,
			"supported_projection_modes": bap.SupportedDestinationProjectionModes(),
		}
	}
	if destination != "moon" {
		return map[string]any{
			"applies_on":                 "next character inventory projection",
			"status":                     "unverified_destination",
			"supported_projection_modes": bap.SupportedDestinationProjectionModes(),
		}
	}
	if mode == "" {
		mode = bap.DestinationProjectionModeMoonInventory
	}
	fixture := bap.ResourceFixtureMoonUnlockedInventory
	source := "captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl"
	frameOrder := 153
	payloadLen := 28184
	runDir := ".d1/runlogs/v2-debug-live-20260620-lastdestination-moonprojection/"
	if mode == bap.DestinationProjectionModeMoonWorldsGrave {
		fixture = bap.ResourceFixtureMoonWorldsGraveInventory
		source = "captures/ps3/traffic/20260626-112811/decrypted/decrypted_bap.jsonl"
		frameOrder = 152
		payloadLen = 27329
		runDir = ""
	}
	return map[string]any{
		"applies_on":                 "next character inventory projection",
		"mode":                       mode,
		"fixture":                    fixture,
		"source":                     source,
		"frame_order":                frameOrder,
		"payload_len":                payloadLen,
		"live_verified":              lastDestinationLiveVerified(destination, mode) || lastDestinationUnlockVerified(destination, mode),
		"live_orbit_background":      lastDestinationLiveVerified(destination, mode),
		"live_destination_unlock":    lastDestinationUnlockVerified(destination, mode),
		"run_dir":                    runDir,
		"supported_projection_modes": bap.SupportedDestinationProjectionModes(),
	}
}

func lastDestinationReason(destination string) string {
	if destination == "moon" {
		return "the persisted Moon destination is consumed during the next selected-character inventory projection; " +
			"v2 sends the coherent Moon-unlocked selected-inventory 0x7b snapshot, which is live-verified to repaint orbit"
	}
	if destination == "reef" {
		return "Reef and Venus availability are controlled by selected-character packed 3-bit entry 57 (3=locked, 7=exposed on the tested snapshots); " +
			"Mars is independently controlled by entry 65 with the same values; corrected Dreadnaught source slot 879 alone and all known Taken King campaign direct-requirement slots together are insufficient"
	}
	if destination == "mars" {
		return "Mars availability is controlled by selected-character source slot 70 (3=locked, 7=exposed); the Exclusion Zone launch then uses its exact Director selector, capture-specific main-BAP companion resources, and a local-authority activity stream"
	}
	return "only Moon has a live-verified selected-inventory projection; this destination is persisted for future projection work"
}

func (s *Server) handleQuestProgression(w http.ResponseWriter, r *http.Request) {
	var req questProgressionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	character, marker, sequence, patch, err := s.prepareQuestProgression(r.Context(), req)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	includeCompanionState := !req.SkipCompanionState
	packetPlan, err := questProgressionPacketPlan(marker, sequence, includeCompanionState)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	if !req.DryRun && !req.Sequence.Set {
		templatePayloadSHA, _ := packetPlan["payload_sha256"].(string)
		packetPlan["sequence"] = "live_next_resource_sequence"
		packetPlan["payload_sha256"] = "depends_on_live_resource_sequence"
		packetPlan["template_sequence"] = fmt.Sprintf("0x%x", sequence)
		packetPlan["template_payload_sha256"] = templatePayloadSHA
		if debugState, ok := patch["quest_progression_debug"].(map[string]any); ok {
			debugState["p4_sequence"] = "live_next_resource_sequence"
		}
	}
	if req.DispatchGeneratedCompletion {
		completion := bap.NewGeneratedStatus(bap.GeneratedTokenQuestProgression, sequence<<4).Marshal()
		completionSum := sha256.Sum256(completion)
		packetPlan["generated_completion"] = map[string]any{
			"packet_id":      "0x0b",
			"token":          "0x0388",
			"sequence_ref":   fmt.Sprintf("0x%x", sequence<<4),
			"context":        debugDispatchContextValue(req.GeneratedContext.Set, req.GeneratedContext.Value),
			"payload_hex":    hex.EncodeToString(completion),
			"payload_len":    len(completion),
			"payload_sha256": hex.EncodeToString(completionSum[:]),
			"experimental":   true,
		}
	}
	dispatchSequenceValue := debugDispatchSequenceValue(req.Sequence.Set, sequence)
	result := map[string]any{
		"status":       "dry_run",
		"dry_run":      req.DryRun,
		"character_id": character.ID,
		"marker":       marker,
		"sequence":     debugQuestResponseSequenceValue(req.DryRun, req.Sequence.Set, sequence),
		"packet_plan":  packetPlan,
		"state_mutations": []any{map[string]any{
			"action":       "update_character_progression",
			"character_id": character.ID,
			"patch":        patch,
		}},
		"dispatch": map[string]any{
			"requested":                    !req.DryRun,
			"sent":                         false,
			"sequence":                     dispatchSequenceValue,
			"generated_completion":         req.DispatchGeneratedCompletion,
			"generated_context":            debugDispatchContextValue(req.GeneratedContext.Set, req.GeneratedContext.Value),
			"generated_completion_warning": "experimental out-of-band completion; live endpoint acceptance is not proven",
			"companion_state": map[string]any{
				"included": includeCompanionState,
				"warning":  "set skip_companion_state=true to reproduce the live-proven p4-only orbit push path",
			},
		},
	}
	if req.DryRun {
		slog.Info("debug quest_progression dry-run",
			"character_id", character.ID,
			"marker", marker,
			"sequence", sequence)
		s.writeJSON(w, http.StatusOK, result)
		return
	}
	updated, err := s.Store.UpdateCharacterProgression(r.Context(), character.ID, patch)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	dispatchSequence := uint32(0)
	if req.Sequence.Set {
		dispatchSequence = sequence
	}
	eventPayload := map[string]any{
		"marker":               marker,
		"sequence":             dispatchSequence,
		"skip_companion_state": req.SkipCompanionState,
		"generated_completion": req.DispatchGeneratedCompletion,
	}
	if req.GeneratedContext.Set {
		eventPayload["generated_context"] = req.GeneratedContext.Value
	}
	dispatch, err := s.dispatchAndRecordDebugEvent(r.Context(), "quest_progression_bundle", req.SessionID, eventPayload)
	dispatch["generated_completion"] = req.DispatchGeneratedCompletion
	dispatch["generated_context"] = debugDispatchContextValue(req.GeneratedContext.Set, req.GeneratedContext.Value)
	dispatch["sequence"] = dispatchSequenceValue
	dispatch["companion_state"] = map[string]any{"included": includeCompanionState}
	result["dispatch"] = dispatch
	if err != nil {
		result["status"] = "persisted_dispatch_failed"
		result["error"] = err.Error()
		result["character"] = updated
		s.writeJSON(w, http.StatusAccepted, result)
		return
	}
	result["status"] = "persisted_dispatched"
	result["character"] = updated
	slog.Info("debug quest_progression persisted",
		"character_id", character.ID,
		"marker", marker,
		"sequence", sequence,
		"packet_id", "0x7b",
		"payload_len", packetPlan["payload_len"],
		"payload_sha256", packetPlan["payload_sha256"])
	s.writeJSON(w, http.StatusAccepted, result)
}

func (s *Server) prepareQuestProgression(ctx context.Context, req questProgressionRequest) (db.Character, string, uint32, map[string]any, error) {
	var character db.Character
	var err error
	if strings.TrimSpace(req.CharacterID) == "" {
		_, character, err = s.Store.SelectedAccount(ctx)
	} else {
		character, err = s.Store.Character(ctx, strings.TrimSpace(req.CharacterID))
	}
	if err != nil {
		return db.Character{}, "", 0, nil, err
	}
	marker := normalizeQuestProgressionMarker(req.Marker)
	if marker == "" {
		marker = normalizeQuestProgressionMarker(req.Step)
	}
	if marker == "" {
		marker = "initial_975b_to_98b4"
	}
	if marker != "initial_975b_to_98b4" {
		return db.Character{}, "", 0, nil, fmt.Errorf("unsupported quest progression marker %q", marker)
	}
	sequence := uint32(0x107)
	if req.Sequence.Set {
		sequence = req.Sequence.Value
	}
	quest := strings.TrimSpace(req.Quest)
	if quest == "" {
		quest = "A Titan Rises"
	}
	patch := map[string]any{
		"quest_progression_debug": map[string]any{
			"quest":              quest,
			"marker":             marker,
			"from_kind":          "0x975b",
			"to_kind":            "0x98b4",
			"to_runtime_key":     "0x60000019d5b1808f",
			"selected_slot":      278,
			"selected_metadata":  "-,59,-",
			"objective_row_key":  "0x60000019d42416a9",
			"objective_tuple":    "4210/1000/1000",
			"ui_before":          "A Titan Rises / Retrieve Your Ship",
			"ui_after":           "Nothing Left but the Fall / Talk to Zavala",
			"source_capture":     "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl",
			"source_frame_order": 1280,
			"p4_sequence":        fmt.Sprintf("0x%x", sequence),
		},
	}
	return character, marker, sequence, patch, nil
}

func normalizeQuestProgressionMarker(value string) string {
	text := strings.ToLower(strings.TrimSpace(value))
	text = strings.ReplaceAll(text, " ", "_")
	text = strings.ReplaceAll(text, "-", "_")
	switch text {
	case "", "default", "a_titan_rises", "a_titan_rises_to_nothing_left", "975b_to_98b4", "initial_975b_to_98b4":
		return "initial_975b_to_98b4"
	default:
		return text
	}
}

func debugQuestResponseSequenceValue(dryRun bool, explicit bool, sequence uint32) any {
	if dryRun || explicit {
		return sequence
	}
	return "live_next_resource_sequence"
}

func questProgressionPacketPlan(marker string, sequence uint32, includeCompanionState bool) (map[string]any, error) {
	payload, list, err := bap.BuildQuestProgressionBundle(marker, sequence)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(payload)
	plan := map[string]any{
		"supported_for_dispatch":    true,
		"transport":                 "bap",
		"packet_id":                 "0x7b",
		"context":                   2,
		"sequence":                  fmt.Sprintf("0x%x", sequence),
		"uses_runtime_capture_file": false,
		"embedded_fixture":          true,
		"marker":                    marker,
		"source":                    "captures/ps3/traffic/20260616-161919 frame_order=1280",
		"live_verified_rewrite":     "parent p4 sequence 0x0f -> 0x107",
		"payload_len":               len(payload),
		"payload_sha256":            hex.EncodeToString(sum[:]),
		"parent_count":              list.ParentCount(),
		"child_count":               list.ChildCount(),
		"companion_state_included":  includeCompanionState,
		"companion_packets":         []any{},
		"required_children": []any{
			map[string]any{"token": "0x0eb6ac38", "key": "0x60000019d4579597", "body_len": 0, "meaning": "tombstone old active quest row"},
			map[string]any{"token": "0x0eb6ac38", "key": "0x60000019d45798ec", "body_len": 0, "meaning": "tombstone old 0x975b quest row"},
			map[string]any{"token": "0x0eb6ac38", "key": "0x60000019d42416a9", "body_len": 15, "meaning": "objective/counter row update"},
			map[string]any{"token": "0x0eb6ac38", "key": "0x60000019d5b18090", "body_len": 155, "raw_bap_kind": "0x8dbe"},
			map[string]any{"token": "0x0eb6ac38", "key": "0x60000019d5b1808f", "body_len": 155, "raw_bap_kind": "0x98b4", "tail_selector": "0x1b33"},
			map[string]any{"token": "0xeb4b8439", "key": "0x200000000ef35ec8", "body_len": 4844, "selected_slot": 278, "raw_bap_kind": "0x98b4", "metadata": "-,59,-"},
		},
		"known_missing": []string{
			"typed eb4b8439 body builder; the fixture embeds the full captured body for now",
			"live endpoint verification with screenshot taken immediately after POST",
			"Black Garden active runtime kind/body/selected-reference tuple",
		},
	}
	if includeCompanionState {
		p0Payload, p0List, err := bap.BuildQuestProgressionCharacterStateBundle(marker, 0x3)
		if err != nil {
			return nil, err
		}
		p0Sum := sha256.Sum256(p0Payload)
		plan["companion_packets"] = []any{
			map[string]any{
				"packet_id":      "0x7b",
				"context_order":  "before_p4",
				"parent_type":    "p0",
				"sequence":       "0x3",
				"source":         "captures/ps3/traffic/20260616-161919 frame_order=1279",
				"payload_len":    len(p0Payload),
				"payload_sha256": hex.EncodeToString(p0Sum[:]),
				"parent_count":   p0List.ParentCount(),
				"child_count":    p0List.ChildCount(),
				"children": []any{
					map[string]any{"token": "0x30d274d2", "key": "0x200000000ef35ec8", "body_len": 46},
				},
			},
		}
	}
	return plan, nil
}

type preparedRahoolDecrypt struct {
	Character           db.Character
	EngramRuntimeKeyHex string
	DecodedItem         db.GrantItemInput
	Marker              string
	Sequence            uint32
	ProgressionPatch    map[string]any
}

func (s *Server) handleRahoolDecrypt(w http.ResponseWriter, r *http.Request) {
	var req rahoolDecryptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	prepared, err := s.prepareRahoolDecrypt(r.Context(), req)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	packetPlan, err := rahoolDecryptPacketPlan(prepared.Marker, prepared.Sequence)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	dispatchSequenceValue := debugDispatchSequenceValue(req.Sequence.Set, prepared.Sequence)
	result := map[string]any{
		"status":       "dry_run",
		"dry_run":      req.DryRun,
		"character_id": prepared.Character.ID,
		"marker":       prepared.Marker,
		"sequence":     prepared.Sequence,
		"packet_plan":  packetPlan,
		"state_mutations": []any{
			map[string]any{
				"action":          "delete_item",
				"runtime_key_hex": prepared.EngramRuntimeKeyHex,
				"meaning":         "consume encrypted engram row",
			},
			itemReceivedStateMutation(prepared.DecodedItem),
			map[string]any{
				"action":       "update_character_progression",
				"character_id": prepared.Character.ID,
				"patch":        prepared.ProgressionPatch,
			},
		},
		"dispatch": map[string]any{
			"requested": !req.DryRun,
			"sent":      false,
			"sequence":  dispatchSequenceValue,
		},
	}
	if req.DryRun {
		slog.Info("debug rahool_decrypt dry-run",
			"character_id", prepared.Character.ID,
			"engram_runtime_key", prepared.EngramRuntimeKeyHex,
			"decoded_runtime_key", prepared.DecodedItem.RuntimeKeyHex,
			"raw_bap_kind", fmt.Sprintf("0x%04x", prepared.DecodedItem.RawBAPKind),
			"sequence", prepared.Sequence)
		s.writeJSON(w, http.StatusOK, result)
		return
	}
	removed, err := s.Store.DeleteItemByRuntimeKey(r.Context(), prepared.EngramRuntimeKeyHex)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	item, err := s.Store.GrantItem(r.Context(), prepared.DecodedItem)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	updated, err := s.Store.UpdateCharacterProgression(r.Context(), prepared.Character.ID, prepared.ProgressionPatch)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	result["engram_removed"] = removed
	result["decoded_item"] = item
	result["character"] = updated
	dispatchSequence := uint32(0)
	if req.Sequence.Set {
		dispatchSequence = prepared.Sequence
	}
	dispatch, err := s.dispatchAndRecordDebugEvent(r.Context(), "rahool_decryption_bundle", req.SessionID, map[string]any{
		"marker":   prepared.Marker,
		"sequence": dispatchSequence,
	})
	dispatch["sequence"] = dispatchSequenceValue
	result["dispatch"] = dispatch
	if err != nil {
		result["status"] = "persisted_dispatch_failed"
		result["error"] = err.Error()
		s.writeJSON(w, http.StatusAccepted, result)
		return
	}
	result["status"] = "persisted_dispatched"
	slog.Info("debug rahool_decrypt persisted",
		"character_id", prepared.Character.ID,
		"engram_runtime_key", prepared.EngramRuntimeKeyHex,
		"decoded_runtime_key", prepared.DecodedItem.RuntimeKeyHex,
		"raw_bap_kind", fmt.Sprintf("0x%04x", prepared.DecodedItem.RawBAPKind),
		"sequence", prepared.Sequence,
		"packet_id", "0x7b",
		"payload_len", packetPlan["payload_len"],
		"payload_sha256", packetPlan["payload_sha256"])
	s.writeJSON(w, http.StatusAccepted, result)
}

func (s *Server) prepareRahoolDecrypt(ctx context.Context, req rahoolDecryptRequest) (preparedRahoolDecrypt, error) {
	selectedAccount, selectedCharacter, err := s.Store.SelectedAccount(ctx)
	if err != nil {
		return preparedRahoolDecrypt{}, err
	}
	character := selectedCharacter
	if strings.TrimSpace(req.CharacterID) != "" {
		character, err = s.Store.Character(ctx, strings.TrimSpace(req.CharacterID))
		if err != nil {
			return preparedRahoolDecrypt{}, err
		}
	}
	engramKey, err := normalizeRuntimeKeyHex(req.EngramRuntimeKeyHex)
	if err != nil {
		return preparedRahoolDecrypt{}, err
	}
	if engramKey == "" {
		engramKey = "60000019d5b19ad0"
	}
	decodedKey, err := normalizeRuntimeKeyHex(req.DecryptedRuntimeKeyHex)
	if err != nil {
		return preparedRahoolDecrypt{}, err
	}
	if decodedKey == "" {
		decodedKey = "60000019d5b179f9"
	}
	rawKind, err := rahoolDecodedRawKind(req)
	if err != nil {
		return preparedRahoolDecrypt{}, err
	}
	ownerAccountID := character.AccountID
	if ownerAccountID == "" {
		ownerAccountID = selectedAccount.ID
	}
	bucket := strings.TrimSpace(req.Bucket)
	if bucket == "" {
		bucket = "decoded"
	}
	container := strings.TrimSpace(req.Container)
	if container == "" {
		container = "backpack"
	}
	stackCount := req.StackCount
	if stackCount == 0 {
		stackCount = 1
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = fmt.Sprintf("Rahool decrypted item 0x%04x", rawKind)
	}
	marker := bap.RahoolDecryptionEngramTo8149
	if strings.TrimSpace(req.Marker) != "" {
		marker = strings.TrimSpace(req.Marker)
	}
	sequence := uint32(0x15f)
	if req.Sequence.Set {
		sequence = req.Sequence.Value
	}
	decoded := db.GrantItemInput{
		OwnerAccountID: ownerAccountID,
		CharacterID:    character.ID,
		RuntimeKeyHex:  decodedKey,
		PublicHash:     req.PublicHash,
		RawBAPKind:     int(rawKind),
		Name:           name,
		Bucket:         bucket,
		Container:      container,
		StackCount:     stackCount,
	}
	patch := map[string]any{
		"rahool_decryption_debug": map[string]any{
			"marker":                      bap.NormalizeRahoolDecryptionMarker(marker),
			"generated_token":             "0x0385",
			"source_capture":              "captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl",
			"source_request_frame_order":  78638,
			"source_response_frame_order": 78639,
			"engram_runtime_key":          "0x" + engramKey,
			"decoded_runtime_key":         "0x" + decodedKey,
			"decoded_raw_bap_kind":        fmt.Sprintf("0x%04x", rawKind),
			"p4_sequence":                 fmt.Sprintf("0x%x", sequence),
			"selected_ref_metadata":       "-,91,-",
		},
	}
	return preparedRahoolDecrypt{
		Character:           character,
		EngramRuntimeKeyHex: engramKey,
		DecodedItem:         decoded,
		Marker:              bap.NormalizeRahoolDecryptionMarker(marker),
		Sequence:            sequence,
		ProgressionPatch:    patch,
	}, nil
}

func rahoolDecodedRawKind(req rahoolDecryptRequest) (uint16, error) {
	if req.RawBAPKind.Set && req.DecryptedRawBAPKind.Set && req.RawBAPKind.Value != req.DecryptedRawBAPKind.Value {
		return 0, fmt.Errorf("raw_bap_kind 0x%04x does not match decrypted_raw_bap_kind 0x%04x", req.RawBAPKind.Value, req.DecryptedRawBAPKind.Value)
	}
	if req.DecryptedRawBAPKind.Set {
		return req.DecryptedRawBAPKind.Value, nil
	}
	if req.RawBAPKind.Set {
		return req.RawBAPKind.Value, nil
	}
	return 0x8149, nil
}

func rahoolDecryptPacketPlan(marker string, sequence uint32) (map[string]any, error) {
	payload, list, err := bap.BuildRahoolDecryptionBundle(marker, sequence)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(payload)
	return map[string]any{
		"supported_for_dispatch":    true,
		"transport":                 "bap",
		"packet_id":                 "0x7b",
		"context":                   2,
		"sequence":                  fmt.Sprintf("0x%x", sequence),
		"uses_runtime_capture_file": false,
		"embedded_fixture":          true,
		"marker":                    bap.NormalizeRahoolDecryptionMarker(marker),
		"source":                    "captures/ps3/traffic/20260616-161919 frame_order=78639",
		"captured_context":          690,
		"captured_generated_token":  "0x0385",
		"payload_len":               len(payload),
		"payload_sha256":            hex.EncodeToString(sum[:]),
		"parent_count":              list.ParentCount(),
		"child_count":               list.ChildCount(),
		"required_children": []any{
			map[string]any{"token": "0x0eb6ac38", "key": "0x60000019d5b19ad0", "body_len": 0, "meaning": "tombstone encrypted engram runtime row"},
			map[string]any{"token": "0x0eb6ac38", "key": "0x60000019d5b179f9", "body_len": 155, "raw_bap_kind": "0x8149", "meaning": "created decrypted item row"},
			map[string]any{"token": "0xb5df2907", "key": "0x4000000007bad13f", "body_len": 24, "meaning": "account/container delta"},
			map[string]any{"token": "0xeb4b8439", "key": "0x200000000ef35ec8", "body_len": 4389, "raw_bap_kind": "0x8149", "metadata": "-,91,-"},
		},
		"known_missing": []string{
			"typed eb4b8439 body builder; the fixture embeds the full captured body for now",
			"typed b5df2907 container delta builder",
			"in-flow generated 0x0385 handler integration; this debug endpoint pushes the resource mutation out of band",
			"live endpoint verification inside Rahool UI",
		},
	}, nil
}

func (s *Server) applyEvent(ctx context.Context, eventID int64, req eventRequest) (map[string]any, error) {
	result := map[string]any{"event_id": eventID, "type": req.Type}
	switch req.Type {
	case "grant_item":
		item, err := s.applyGrantItem(ctx, req.Payload)
		if err != nil {
			return result, err
		}
		result["item"] = item
	case "equip_item":
		item, err := s.applyEquipItem(ctx, req.Payload)
		if err != nil {
			return result, err
		}
		result["item"] = item
	case "move_item":
		item, err := s.applyMoveItem(ctx, req.Payload)
		if err != nil {
			return result, err
		}
		result["item"] = item
	}
	if s.Dispatcher == nil {
		result["sessions"] = 0
		return result, nil
	}
	dispatchResult, err := s.Dispatcher.DispatchDebugEvent(ctx, bap.DebugEvent{
		ID:        eventID,
		Type:      req.Type,
		SessionID: req.SessionID,
		Payload:   req.Payload,
	})
	if err != nil {
		return result, err
	}
	for key, value := range dispatchResult {
		result[key] = value
	}
	return result, nil
}

func (s *Server) applyGrantItem(ctx context.Context, payload json.RawMessage) (db.Item, error) {
	var input db.GrantItemInput
	if err := json.Unmarshal(payload, &input); err != nil {
		return db.Item{}, err
	}
	account, character, err := s.Store.SelectedAccount(ctx)
	if err != nil {
		return db.Item{}, err
	}
	if input.OwnerAccountID == "" {
		input.OwnerAccountID = account.ID
	}
	if input.CharacterID == "" {
		input.CharacterID = character.ID
	}
	if input.Container == "" {
		input.Container = "backpack"
	}
	if input.Bucket == "" {
		input.Bucket = "primary"
	}
	return s.Store.GrantItem(ctx, input)
}

func (s *Server) applyEquipItem(ctx context.Context, payload json.RawMessage) (db.Item, error) {
	var input struct {
		CharacterID   string `json:"character_id"`
		RuntimeKeyHex string `json:"runtime_key_hex"`
		Bucket        string `json:"bucket"`
	}
	if err := json.Unmarshal(payload, &input); err != nil {
		return db.Item{}, err
	}
	if input.RuntimeKeyHex == "" {
		return db.Item{}, fmt.Errorf("payload.runtime_key_hex is required")
	}
	item, err := s.Store.ItemByRuntimeKey(ctx, input.RuntimeKeyHex)
	if err != nil {
		return db.Item{}, err
	}
	if input.CharacterID == "" {
		_, character, err := s.Store.SelectedAccount(ctx)
		if err != nil {
			return db.Item{}, err
		}
		input.CharacterID = character.ID
	}
	if input.Bucket == "" {
		input.Bucket = item.Bucket
	}
	if err := s.Store.EquipItem(ctx, input.CharacterID, input.RuntimeKeyHex, input.Bucket); err != nil {
		return db.Item{}, err
	}
	return s.Store.ItemByRuntimeKey(ctx, input.RuntimeKeyHex)
}

func (s *Server) applyMoveItem(ctx context.Context, payload json.RawMessage) (db.Item, error) {
	var input struct {
		RuntimeKeyHex string `json:"runtime_key_hex"`
		Container     string `json:"container"`
	}
	if err := json.Unmarshal(payload, &input); err != nil {
		return db.Item{}, err
	}
	if input.RuntimeKeyHex == "" {
		return db.Item{}, fmt.Errorf("payload.runtime_key_hex is required")
	}
	if input.Container == "" {
		return db.Item{}, fmt.Errorf("payload.container is required")
	}
	if err := s.Store.MoveItem(ctx, input.RuntimeKeyHex, input.Container); err != nil {
		return db.Item{}, err
	}
	return s.Store.ItemByRuntimeKey(ctx, input.RuntimeKeyHex)
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Server) writeError(w http.ResponseWriter, status int, err error) {
	s.writeJSON(w, status, map[string]any{"error": err.Error()})
}
