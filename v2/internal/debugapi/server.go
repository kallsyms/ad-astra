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
	Store         *db.Store
	Dispatcher    Dispatcher
	AccountAccess *AccountAccess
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
	if !strings.HasPrefix(path, "/debug/") {
		http.NotFound(w, r)
		return
	}
	s.ServeOperation(w, r, strings.TrimPrefix(path, "/debug/"))
}

// ServeOperation shares handler behavior without changing the request URL.
func (s *Server) ServeOperation(w http.ResponseWriter, r *http.Request, operation string) {
	if s.AccountAccess != nil {
		if !IsSandboxOperation(operation) {
			http.NotFound(w, r)
			return
		}
		if err := s.validateQuery(r); err != nil {
			s.writeError(w, http.StatusForbidden, err)
			return
		}
	}
	switch {
	case r.Method == http.MethodGet && operation == "health":
		s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	case r.Method == http.MethodGet && operation == "sessions":
		s.handleSessions(w, r)
	case r.Method == http.MethodGet && operation == "accounts":
		s.handleAccounts(w, r)
	case r.Method == http.MethodGet && operation == "characters":
		s.handleCharacters(w, r)
	case r.Method == http.MethodGet && operation == "items":
		s.handleItems(w, r)
	case (r.Method == http.MethodGet || r.Method == http.MethodPost) && operation == "bounties":
		s.handleBounties(w, r)
	case (r.Method == http.MethodGet || r.Method == http.MethodPost) && (operation == "quests/progress" || operation == "bounties/progress"):
		s.handleQuestProgress(w, r, operation == "bounties/progress")
	case (r.Method == http.MethodGet || r.Method == http.MethodPost) && operation == "quests":
		s.handleQuests(w, r)
	case r.Method == http.MethodGet && operation == "unlock_flags":
		s.handleUnlockFlags(w, r)
	case (r.Method == http.MethodGet || r.Method == http.MethodPost) && operation == "character_unlock_flags":
		s.handleCharacterUnlockFlags(w, r)
	case r.Method == http.MethodPost && operation == "events":
		s.handleEvent(w, r)
	case r.Method == http.MethodPost && operation == "cutscene_play":
		s.handleCutscenePlay(w, r)
	case r.Method == http.MethodPost && operation == "item_received":
		s.handleItemReceived(w, r)
	case r.Method == http.MethodPost && operation == "last_destination":
		s.handleLastDestination(w, r)
	case r.Method == http.MethodPost && operation == "quest_progression":
		s.handleQuestProgression(w, r)
	case r.Method == http.MethodPost && operation == "rahool_decrypt":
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
	if err := s.decodeRequest(r, &req, true); err != nil {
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
			"packet_update_path": "server-to-client BAP 0x7b p4 under the character owner account resource key",
		})
		return
	}

	var req questDebugRequest
	if err := s.decodeRequest(r, &req, false); err != nil {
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
		markResourcePacketPlanLiveAllocated(packetPlan, prepared.Sequence)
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

	item, err := s.Store.ReplaceDebugItem(r.Context(), prepared.Character.ID, prepared.OldRuntimeKeyHex, prepared.ItemInput)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	if prepared.ItemInput != nil {
		result["item"] = item
	}
	if prepared.OldRuntimeKeyHex != "" {
		result["old_runtime_removed"] = true
	}

	if prepared.Dispatch {
		dispatchSequence := uint32(0)
		if req.Sequence.Set {
			dispatchSequence = prepared.Sequence
		}
		eventPayload := questUpdateEventPayload(prepared.BundleInput, dispatchSequence)
		eventPayload["character_id"] = prepared.Character.ID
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
	if err := s.decodeRequest(r, &req, false); err != nil {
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
	if err := s.decodeRequest(r, &req, false); err != nil {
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
	if err := s.decodeRequest(r, &req, false); err != nil {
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
	sequence := uint32(0)
	if req.Sequence.Set {
		sequence = req.Sequence.Value
	}
	dispatchSequenceValue := debugDispatchSequenceValue(req.Sequence.Set, sequence)
	if req.SelectedSlot != nil && (*req.SelectedSlot < 0 || *req.SelectedSlot >= 320) {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("selected_slot must be in 0..319"))
		return
	}
	if req.SelectedReferenceCount.Set && req.SelectedReferenceCount.Value != 320 {
		s.writeError(w, http.StatusBadRequest, fmt.Errorf("selected_reference_count must be 320 for current owned state"))
		return
	}
	selectedReferenceInput := itemReceivedSelectedReferenceInput(itemInput, marker, req)
	if req.SelectedSlot != nil {
		itemInput.SelectedRef = &selectedReferenceInput
	}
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
		markResourcePacketPlanLiveAllocated(packetPlan, sequence)
	}
	result := map[string]any{
		"status":           "dry_run",
		"dry_run":          req.DryRun,
		"marker":           marker,
		"sequence":         debugItemReceivedResponseSequenceValue(req.DryRun, req.Sequence.Set, sequence),
		"packet_plan":      packetPlan,
		"state_mutations":  []any{itemReceivedStateMutation(itemInput)},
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
			"character_id":             itemInput.CharacterID,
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
	account, character, err := s.debugCharacterAccount(ctx, req.CharacterID)
	if err != nil {
		return db.GrantItemInput{}, "", err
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
		ownerAccountID = account.ID
	}
	if ownerAccountID != character.AccountID {
		return db.GrantItemInput{}, "", fmt.Errorf("owner_account_id does not own character")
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
	return db.GrantItemInput{
		RuntimeKeyIsPreview: strings.TrimSpace(req.RuntimeKeyHex) == "",
		OwnerAccountID:      ownerAccountID,
		CharacterID:         character.ID,
		RuntimeKeyHex:       runtimeKeyHex,
		PublicHash:          req.PublicHash,
		RawBAPKind:          int(rawKind),
		Name:                name,
		Bucket:              bucket,
		Container:           container,
		PowerLevel:          req.PowerLevel,
		StackCount:          stackCount,
		Locked:              req.Locked,
		Plugs:               req.Plugs,
	}, account.ParentKeyHex, nil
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
	selectedSlot := -1
	if req.SelectedSlot != nil {
		selectedSlot = *req.SelectedSlot
	}
	selectedCount := 320
	if req.SelectedReferenceCount.Set {
		selectedCount = int(req.SelectedReferenceCount.Value)
	}
	meta0 := 1
	meta1 := 0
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
		"out-of-band inventory publication is not proof of a vendor UI notification",
		"optional generated completion is a diagnostic operation requiring a corresponding live request",
	}
}

func markResourcePacketPlanLiveAllocated(packetPlan map[string]any, _ uint32) {
	packetPlan["sequence"] = "live_next_resource_sequence"
	delete(packetPlan, "payload_sha256")
	delete(packetPlan, "payload_len")
}

func debugItemReceivedResponseSequenceValue(dryRun bool, explicit bool, sequence uint32) any {
	if dryRun || explicit {
		return sequence
	}
	return "live_next_resource_sequence"
}

func (s *Server) prepareQuestDebugMutation(ctx context.Context, req questDebugRequest, action string) (preparedQuestDebugMutation, error) {
	if req.TailSelector.Set {
		return preparedQuestDebugMutation{}, fmt.Errorf("tail_selector overrides are retired; item state comes from the owned item and content definition")
	}
	account, character, err := s.debugCharacterAccount(ctx, req.CharacterID)
	if err != nil {
		return preparedQuestDebugMutation{}, err
	}
	if req.OwnerAccountID != "" && req.OwnerAccountID != account.ID {
		return preparedQuestDebugMutation{}, fmt.Errorf("owner_account_id must match the character owner")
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
		itemInput.RuntimeKeyIsPreview = strings.TrimSpace(req.RuntimeKeyHex) == ""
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
		itemInput.RuntimeKeyIsPreview = strings.TrimSpace(req.NewRuntimeKeyHex) == ""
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
	_, character, err := s.debugCharacterAccount(ctx, characterID)
	if err != nil {
		return db.Character{}, nil, err
	}
	records, err := s.listQuestDebugRecords(ctx, character.ID)
	return character, records, err
}

func (s *Server) debugCharacterAccount(ctx context.Context, characterID string) (db.Account, db.Character, error) {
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
		account, err = s.Store.Account(ctx, character.AccountID)
		if err != nil {
			return db.Account{}, db.Character{}, fmt.Errorf("character account: %w", err)
		}
	}
	if strings.TrimSpace(account.ParentKeyHex) == "" {
		return db.Account{}, db.Character{}, fmt.Errorf("character account %q has no parent key", account.ID)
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
		needle := bap.NormalizeQuestKindName(name)
		for _, record := range records {
			if strings.Contains(bap.NormalizeQuestKindName(record.Name), needle) {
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
	return inventoryMutationPacketPlan(input.ParentKeyHex, input.Sequence, input.OldRuntimeKeyHex, input.RuntimeKeyHex), nil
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
	if err := s.decodeRequest(r, &req, false); err != nil {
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
	return map[string]any{"applies_on": "next owned inventory projection", "mode": mode,
		"source": "current account and character database state", "live_verified": false,
		"live_orbit_background": false, "live_destination_unlock": false,
		"result":                     "destination selection does not replace inventory, quests or unlock history",
		"supported_projection_modes": bap.SupportedDestinationProjectionModes()}
}

func lastDestinationReason(destination string) string {
	return "The destination selects an activity adapter; availability depends on the character's stored history and native values. Changing this preference does not grant quests, inventory or unlocks."
}

func (s *Server) handleQuestProgression(w http.ResponseWriter, r *http.Request) {
	var req questProgressionRequest
	if err := s.decodeRequest(r, &req, false); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	character, marker, sequence, patch, err := s.prepareQuestProgression(r.Context(), req)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	includeCompanionState := !req.SkipCompanionState
	packetPlan, err := questProgressionPacketPlan(r.Context(), s.Store, character.ID, marker, sequence, includeCompanionState)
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
				"warning":  "world state is projected from the same persisted character",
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
	patch := map[string]any{"quest_progression_debug": map[string]any{
		"quest": quest, "marker": marker, "p4_sequence": fmt.Sprintf("0x%x", sequence),
		"action": "refresh_persisted_state",
	}}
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

func questProgressionPacketPlan(ctx context.Context, store *db.Store, characterID, marker string, sequence uint32, includeWorld bool) (map[string]any, error) {
	payload, list, err := bap.BuildQuestProgressionResources(ctx, store, characterID, sequence, includeWorld)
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

type preparedRahoolDecrypt struct {
	ParentKeyHex        string
	Character           db.Character
	EngramRuntimeKeyHex string
	DecodedItem         db.GrantItemInput
	Marker              string
	Sequence            uint32
	ProgressionPatch    map[string]any
}

func (s *Server) handleRahoolDecrypt(w http.ResponseWriter, r *http.Request) {
	var req rahoolDecryptRequest
	if err := s.decodeRequest(r, &req, false); err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	prepared, err := s.prepareRahoolDecrypt(r.Context(), req)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	packetPlan := inventoryMutationPacketPlan(prepared.ParentKeyHex, prepared.Sequence, prepared.EngramRuntimeKeyHex, prepared.DecodedItem.RuntimeKeyHex)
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
	item, err := s.Store.ReplaceDebugItem(r.Context(), prepared.Character.ID, prepared.EngramRuntimeKeyHex, &prepared.DecodedItem)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err)
		return
	}
	updated, err := s.Store.UpdateCharacterProgression(r.Context(), prepared.Character.ID, prepared.ProgressionPatch)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, err)
		return
	}
	result["engram_removed"] = true
	result["decoded_item"] = item
	result["character"] = updated
	dispatchSequence := uint32(0)
	if req.Sequence.Set {
		dispatchSequence = prepared.Sequence
	}
	dispatch, err := s.dispatchAndRecordDebugEvent(r.Context(), "rahool_decryption_bundle", req.SessionID, map[string]any{
		"character_id":        prepared.Character.ID,
		"old_runtime_key_hex": prepared.EngramRuntimeKeyHex,
		"runtime_key_hex":     prepared.DecodedItem.RuntimeKeyHex,
		"raw_bap_kind":        prepared.DecodedItem.RawBAPKind,
		"marker":              prepared.Marker,
		"sequence":            dispatchSequence,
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
	account, character, err := s.debugCharacterAccount(ctx, req.CharacterID)
	if err != nil {
		return preparedRahoolDecrypt{}, err
	}
	engramKey, err := normalizeRuntimeKeyHex(req.EngramRuntimeKeyHex)
	if err != nil {
		return preparedRahoolDecrypt{}, err
	}
	if engramKey == "" {
		return preparedRahoolDecrypt{}, fmt.Errorf("engram_runtime_key_hex is required")
	}
	decodedKey, err := normalizeRuntimeKeyHex(req.DecryptedRuntimeKeyHex)
	if err != nil {
		return preparedRahoolDecrypt{}, err
	}
	if decodedKey == "" {
		decodedKey, err = s.Store.NextItemRuntimeKey(ctx)
		if err != nil {
			return preparedRahoolDecrypt{}, err
		}
	}

	engram, err := s.Store.ItemByRuntimeKey(ctx, engramKey)
	if err != nil || engram.CharacterID != character.ID || engram.OwnerAccountID != character.AccountID {
		return preparedRahoolDecrypt{}, fmt.Errorf("engram is not owned by the target character")
	}
	if _, err := s.Store.ItemByRuntimeKey(ctx, decodedKey); err == nil {
		return preparedRahoolDecrypt{}, fmt.Errorf("decoded runtime key is already owned")
	}
	rawKind, err := rahoolDecodedRawKind(req)
	if err != nil {
		return preparedRahoolDecrypt{}, err
	}
	ownerAccountID := character.AccountID
	if ownerAccountID == "" {
		ownerAccountID = account.ID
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
	sequence := uint32(0)
	if req.Sequence.Set {
		sequence = req.Sequence.Value
	}
	decoded := db.GrantItemInput{
		RuntimeKeyIsPreview: strings.TrimSpace(req.DecryptedRuntimeKeyHex) == "",
		OwnerAccountID:      ownerAccountID,
		CharacterID:         character.ID,
		RuntimeKeyHex:       decodedKey,
		PublicHash:          req.PublicHash,
		RawBAPKind:          int(rawKind),
		Name:                name,
		Bucket:              bucket,
		Container:           container,
		StackCount:          stackCount,
	}
	patch := map[string]any{
		"rahool_decryption_debug": map[string]any{
			"marker":               bap.NormalizeRahoolDecryptionMarker(marker),
			"generated_token":      "0x0385",
			"source":               "explicit debug mutation of current owned inventory",
			"engram_runtime_key":   "0x" + engramKey,
			"decoded_runtime_key":  "0x" + decodedKey,
			"decoded_raw_bap_kind": fmt.Sprintf("0x%04x", rawKind),
			"p4_sequence":          fmt.Sprintf("0x%x", sequence),
		},
	}
	return preparedRahoolDecrypt{
		ParentKeyHex:        account.ParentKeyHex,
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
	var input equipItemRequest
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
	var input moveItemRequest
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
	if boundary, ok := err.(*requestError); ok && s.AccountAccess != nil {
		s.AccountAccess.WriteError(w, boundary.status, boundary.message)
		return
	}
	s.writeJSON(w, status, map[string]any{"error": err.Error()})
}
