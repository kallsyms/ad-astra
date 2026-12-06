package destinyapi

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type statDTO struct {
	StatHash     uint32 `json:"statHash"`
	Value        int    `json:"value"`
	MaximumValue int    `json:"maximumValue"`
}

type peerEquipmentDTO struct {
	ItemHash uint32   `json:"itemHash"`
	Dyes     []dyeDTO `json:"dyes"`
}

type peerViewDTO struct {
	Equipment []peerEquipmentDTO `json:"equipment"`
}

type objectiveDTO struct {
	ObjectiveHash uint32 `json:"objectiveHash"`
	Progress      int32  `json:"progress"`
	IsComplete    bool   `json:"isComplete"`
}

type characterBaseDTO struct {
	MembershipID             string             `json:"membershipId"`
	MembershipType           int                `json:"membershipType"`
	CharacterID              string             `json:"characterId"`
	ClassType                int                `json:"classType"`
	ClassHash                uint32             `json:"classHash"`
	RaceType                 int                `json:"raceType"`
	RaceHash                 uint32             `json:"raceHash"`
	GenderType               int                `json:"genderType"`
	GenderHash               uint32             `json:"genderHash"`
	PowerLevel               int                `json:"powerLevel"`
	DateLastPlayed           string             `json:"dateLastPlayed"`
	MinutesPlayedThisSession string             `json:"minutesPlayedThisSession"`
	MinutesPlayedTotal       string             `json:"minutesPlayedTotal"`
	CurrentActivityHash      uint32             `json:"currentActivityHash"`
	LastCompletedStoryHash   uint32             `json:"lastCompletedStoryHash"`
	Stats                    map[string]statDTO `json:"stats"`
	Customization            map[string]any     `json:"customization"`
	GrimoireScore            int                `json:"grimoireScore"`
	PeerView                 peerViewDTO        `json:"peerView"`
	extra                    map[string]json.RawMessage
}

func (c characterBaseDTO) MarshalJSON() ([]byte, error) {
	type plain characterBaseDTO
	return marshalWithExtra(plain(c), c.extra)
}

type characterViewDTO struct {
	CharacterBase      characterBaseDTO `json:"characterBase"`
	CharacterLevel     int              `json:"characterLevel"`
	BaseCharacterLevel int              `json:"baseCharacterLevel"`
	IsPrestigeLevel    bool             `json:"isPrestigeLevel"`
	PercentToNextLevel float64          `json:"percentToNextLevel"`
	EmblemPath         string           `json:"emblemPath"`
	BackgroundPath     string           `json:"backgroundPath"`
	EmblemHash         uint32           `json:"emblemHash"`
	extra              map[string]json.RawMessage
}

func (c characterViewDTO) MarshalJSON() ([]byte, error) {
	type plain characterViewDTO
	return marshalWithExtra(plain(c), c.extra)
}

type itemViewDTO struct {
	ItemHash           uint32              `json:"itemHash"`
	ItemInstanceID     string              `json:"itemInstanceId"`
	BindStatus         int                 `json:"bindStatus"`
	IsEquipped         bool                `json:"isEquipped"`
	ItemLevel          int                 `json:"itemLevel"`
	StackSize          int                 `json:"stackSize"`
	QualityLevel       int                 `json:"qualityLevel"`
	Stats              []any               `json:"stats"`
	EquipRequiredLevel int                 `json:"equipRequiredLevel"`
	DamageType         int                 `json:"damageType"`
	TalentGridHash     uint32              `json:"talentGridHash"`
	Nodes              []talentNodeDTO     `json:"nodes"`
	UseCustomDyes      bool                `json:"useCustomDyes"`
	Dyes               []dyeDTO            `json:"dyes"`
	Locked             bool                `json:"locked"`
	IsLocked           bool                `json:"isLocked"`
	State              int                 `json:"state"`
	Location           int                 `json:"location"`
	BucketHash         uint32              `json:"bucketHash"`
	TransferStatus     int                 `json:"transferStatus"`
	PrimaryStat        *statDTO            `json:"primaryStat"`
	Objectives         []objectiveDTO      `json:"objectives"`
	CanEquip           bool                `json:"canEquip"`
	CannotEquipReason  int                 `json:"cannotEquipReason"`
	Progression        *itemProgressionDTO `json:"progression"`
	extra              map[string]json.RawMessage
}

func (i itemViewDTO) MarshalJSON() ([]byte, error) {
	type plain itemViewDTO
	return marshalWithExtra(plain(i), i.extra)
}

func marshalWithExtra(primary any, extra map[string]json.RawMessage) ([]byte, error) {
	encoded, err := json.Marshal(primary)
	if err != nil || len(extra) == 0 {
		return encoded, err
	}
	merged := make(map[string]json.RawMessage, len(extra)+16)
	for k, v := range extra {
		merged[k] = v
	}
	var owned map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &owned); err != nil {
		return nil, err
	}
	for k, v := range owned {
		merged[k] = v
	}
	return json.Marshal(merged)
}

var characterViewOwnedKeys = []string{
	"characterBase",
	"characterLevel",
	"baseCharacterLevel",
	"isPrestigeLevel",
	"percentToNextLevel",
	"emblemPath",
	"backgroundPath",
	"emblemHash",
}

var characterBaseOwnedKeys = []string{
	"membershipId",
	"membershipType",
	"characterId",
	"classType",
	"classHash",
	"raceType",
	"raceHash",
	"genderType",
	"genderHash",
	"powerLevel",
	"dateLastPlayed",
	"minutesPlayedThisSession",
	"minutesPlayedTotal",
	"currentActivityHash",
	"lastCompletedStoryHash",
	"stats",
	"customization",
	"grimoireScore",
	"peerView",
}

var itemViewOwnedKeys = []string{
	"itemHash",
	"itemInstanceId",
	"bindStatus",
	"isEquipped",
	"itemLevel",
	"stackSize",
	"qualityLevel",
	"stats",
	"equipRequiredLevel",
	"damageType",
	"talentGridHash",
	"nodes",
	"useCustomDyes",
	"dyes",
	"locked",
	"isLocked",
	"state",
	"location",
	"bucketHash",
	"transferStatus",
	"primaryStat",
	"objectives",
	"canEquip",
	"cannotEquipReason",
	"progression",
}

func applyCharacterSourceJSON(view *characterViewDTO, raw []byte) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) == 0 {
		return
	}
	baseRaw, ok := fields["characterBase"]
	if !ok {
		return
	}
	var baseFields map[string]json.RawMessage
	if json.Unmarshal(baseRaw, &baseFields) != nil || baseFields == nil {
		return
	}
	if v, ok := fields["isPrestigeLevel"]; ok {
		_ = json.Unmarshal(v, &view.IsPrestigeLevel)
	}
	if v, ok := fields["percentToNextLevel"]; ok {
		_ = json.Unmarshal(v, &view.PercentToNextLevel)
	}
	if v, ok := fields["emblemPath"]; ok {
		_ = json.Unmarshal(v, &view.EmblemPath)
	}
	if v, ok := fields["backgroundPath"]; ok {
		_ = json.Unmarshal(v, &view.BackgroundPath)
	}
	if v, ok := fields["emblemHash"]; ok {
		_ = json.Unmarshal(v, &view.EmblemHash)
	}
	if v, ok := baseFields["minutesPlayedThisSession"]; ok {
		_ = json.Unmarshal(v, &view.CharacterBase.MinutesPlayedThisSession)
	}
	if v, ok := baseFields["minutesPlayedTotal"]; ok {
		_ = json.Unmarshal(v, &view.CharacterBase.MinutesPlayedTotal)
	}
	if v, ok := baseFields["lastCompletedStoryHash"]; ok {
		_ = json.Unmarshal(v, &view.CharacterBase.LastCompletedStoryHash)
	}
	for _, owned := range characterViewOwnedKeys {
		delete(fields, owned)
	}
	if len(fields) > 0 {
		view.extra = fields
	}
	for _, owned := range characterBaseOwnedKeys {
		delete(baseFields, owned)
	}
	if len(baseFields) > 0 {
		view.CharacterBase.extra = baseFields
	}
}

func applyItemSourceJSON(view *itemViewDTO, raw []byte) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) == 0 {
		return
	}
	if v, ok := fields["dyes"]; ok {
		_ = json.Unmarshal(v, &view.Dyes)
		view.UseCustomDyes = len(view.Dyes) != 0
	}
	if v, ok := fields["useCustomDyes"]; ok {
		_ = json.Unmarshal(v, &view.UseCustomDyes)
	}
	if v, ok := fields["bindStatus"]; ok {
		_ = json.Unmarshal(v, &view.BindStatus)
	}
	if v, ok := fields["damageType"]; ok {
		_ = json.Unmarshal(v, &view.DamageType)
	}
	if v, ok := fields["transferStatus"]; ok {
		_ = json.Unmarshal(v, &view.TransferStatus)
	}
	if len(view.Objectives) == 0 {
		if v, ok := fields["objectives"]; ok {
			var objs []objectiveDTO
			if json.Unmarshal(v, &objs) == nil && objs != nil {
				view.Objectives = objs
			}
		}
	}
	for _, owned := range itemViewOwnedKeys {
		delete(fields, owned)
	}
	if len(fields) > 0 {
		view.extra = fields
	}
}

type accountInventoryDTO struct {
	Items      []any               `json:"items"`
	Currencies []identity.Currency `json:"currencies"`
}

type accountViewDTO struct {
	MembershipID   string              `json:"membershipId"`
	MembershipType int                 `json:"membershipType"`
	Characters     []characterViewDTO  `json:"characters"`
	Inventory      accountInventoryDTO `json:"inventory"`
	GrimoireScore  int                 `json:"grimoireScore"`
	VendorReceipts []any               `json:"vendorReceipts"`
	DateLastPlayed string              `json:"dateLastPlayed"`
	Versions       int                 `json:"versions"`
}

type accountItemsDTO struct {
	Items      []itemViewDTO      `json:"items"`
	Characters []characterViewDTO `json:"characters"`
}

type singleItemResponseDTO struct {
	Item itemViewDTO `json:"item"`
}

type activitiesResponseDTO struct {
	Available any `json:"available"`
}

type inventoryBucketDTO struct {
	Items      []itemViewDTO `json:"items"`
	BucketHash uint32        `json:"bucketHash"`
}

type inventorySummaryDTO struct {
	Items      []itemViewDTO       `json:"items"`
	Currencies []identity.Currency `json:"currencies"`
}

type vaultInventoryDTO struct {
	Buckets    []*inventoryBucketDTO `json:"buckets"`
	Currencies []identity.Currency   `json:"currencies"`
}

type characterInventoryBucketsDTO struct {
	Equippable []*inventoryBucketDTO `json:"Equippable"`
	Item       []*inventoryBucketDTO `json:"Item"`
	Invisible  []*inventoryBucketDTO `json:"Invisible"`
}

type characterInventoryDTO struct {
	Buckets    characterInventoryBucketsDTO `json:"buckets"`
	Currencies []identity.Currency          `json:"currencies"`
}

type progressionResponseDTO struct {
	Progressions           []map[string]any `json:"progressions"`
	BaseCharacterLevel     int              `json:"baseCharacterLevel"`
	IsPrestigeLevel        bool             `json:"isPrestigeLevel"`
	PercentToNextLevel     float64          `json:"percentToNextLevel"`
	FactionProgressionHash uint32           `json:"factionProgressionHash"`
	LevelProgression       any              `json:"levelProgression,omitempty"`
}

// questProgressCache hoists ListQuestProgress calls to at most one query per
// character per request instead of querying per quest/bounty item.
type questProgressCache struct {
	byCharacter map[string]map[string][]objectiveDTO
}

func newQuestProgressCache() *questProgressCache {
	return &questProgressCache{byCharacter: map[string]map[string][]objectiveDTO{}}
}

func (c *questProgressCache) objectivesForItem(ctx context.Context, store *db.Store, item db.Item) []objectiveDTO {
	if item.Bucket != "quest" && item.Bucket != "bounty" {
		return []objectiveDTO{}
	}
	byKey, loaded := c.byCharacter[item.CharacterID]
	if !loaded {
		byKey = map[string][]objectiveDTO{}
		if states, err := store.ListQuestProgress(ctx, item.CharacterID); err == nil {
			for _, state := range states {
				objs := make([]objectiveDTO, 0, len(state.Definition.Objectives))
				for n, o := range state.Definition.Objectives {
					objs = append(objs, objectiveDTO{
						ObjectiveHash: o.Hash,
						Progress:      state.Values[n],
						IsComplete:    state.Values[n] >= o.Target,
					})
				}
				byKey[state.RuntimeKeyHex] = append(byKey[state.RuntimeKeyHex], objs...)
			}
		}
		c.byCharacter[item.CharacterID] = byKey
	}
	if objs := byKey[item.RuntimeKeyHex]; len(objs) > 0 {
		return objs
	}
	return []objectiveDTO{}
}

func charView(a db.Account, c db.Character) characterViewDTO {
	class, _ := investment.ParseClass(c.Class)
	race, _ := investment.ParseRace(c.Race)
	gender, _ := investment.ParseGender(c.Gender)
	view := characterViewDTO{
		CharacterBase: characterBaseDTO{
			MinutesPlayedThisSession: "0",
			MinutesPlayedTotal:       "0",
		},
	}
	var profile struct {
		BungieCharacter json.RawMessage `json:"bungie_character"`
	}
	if json.Unmarshal([]byte(c.ProgressionJSON), &profile) == nil && len(profile.BungieCharacter) > 0 {
		applyCharacterSourceJSON(&view, profile.BungieCharacter)
	}
	view.CharacterBase.MembershipID = id(a.ParentKeyHex)
	view.CharacterBase.MembershipType = investment.MembershipPlayStation
	view.CharacterBase.CharacterID = id(c.RuntimeKeyHex)
	view.CharacterBase.ClassType = int(class)
	view.CharacterBase.ClassHash = class.Hash()
	view.CharacterBase.RaceType = int(race)
	view.CharacterBase.RaceHash = race.Hash()
	view.CharacterBase.GenderType = int(gender)
	view.CharacterBase.GenderHash = gender.Hash()
	view.CharacterBase.PowerLevel = c.Light
	view.CharacterBase.DateLastPlayed = c.UpdatedAt
	view.CharacterBase.CurrentActivityHash = 0
	view.CharacterBase.Stats = map[string]statDTO{
		"STAT_LIGHT": {StatHash: investment.StatLight, Value: c.Light, MaximumValue: 0},
	}
	view.CharacterBase.Customization = db.CharacterCustomization(c)
	view.CharacterBase.GrimoireScore = db.CharacterGrimoireScore(c)
	view.CharacterBase.PeerView = peerViewDTO{Equipment: []peerEquipmentDTO{}}
	view.CharacterLevel = c.Level
	view.BaseCharacterLevel = c.Level
	return view
}

// Account exports preserve historical provider fields while current equipment,
// identity and progression are always projected from the local store.
func storedCharView(ctx context.Context, store *db.Store, a db.Account, c db.Character) (characterViewDTO, error) {
	view := charView(a, c)
	items, err := store.ItemsForCharacter(ctx, c.ID)
	if err != nil {
		return characterViewDTO{}, err
	}
	// Imported image paths are metadata for one emblem, not future choices.
	sources, err := store.APIEquippedItemSources(ctx, c.ID)
	if err != nil {
		return characterViewDTO{}, err
	}
	previousEmblem := view.EmblemHash
	view.EmblemHash = 0
	equipment := []peerEquipmentDTO{}
	powers := map[string]int{}
	for _, item := range items {
		if item.CharacterID != c.ID || item.Container != "equipped" {
			continue
		}
		hash, _, _ := investment.ResolveAPIItem(uint32(item.PublicHash), uint16(item.RawBAPKind))
		dyes := publicDyes(item.Dyes)
		if source := sources[item.ID]; item.Dyes == nil && source != "" {
			var appearance struct {
				Dyes []dyeDTO `json:"dyes"`
			}
			if json.Unmarshal([]byte(source), &appearance) == nil && appearance.Dyes != nil {
				dyes = appearance.Dyes
			}
		}
		equipment = append(equipment, peerEquipmentDTO{ItemHash: hash, Dyes: dyes})
		powers[item.Bucket] = item.PowerLevel
		if item.Bucket == "emblem" {
			view.EmblemHash = hash
		}
	}
	if previousEmblem == 0 || previousEmblem != view.EmblemHash {
		view.EmblemPath, view.BackgroundPath = "", ""
	}
	light := investment.EquippedLight(powers)
	view.CharacterBase.PowerLevel = light
	view.CharacterBase.PeerView = peerViewDTO{Equipment: equipment}
	// Full attribute aggregation is not implemented; provider-time totals
	// become stale when equipment or talents change. Emit only owned totals.
	view.CharacterBase.Stats = map[string]statDTO{
		"STAT_LIGHT": {StatHash: investment.StatLight, Value: light, MaximumValue: 0},
	}
	progresses, err := store.ProgressionView(ctx, c.ID)
	if err != nil {
		return characterViewDTO{}, err
	}
	_, view.PercentToNextLevel = characterLevelProgression(progresses)
	return view, nil
}

func itemView(ctx context.Context, store *db.Store, i db.Item) itemViewDTO {
	return itemViewWithQuests(ctx, store, i, newQuestProgressCache())
}

func itemViewWithQuests(ctx context.Context, store *db.Store, i db.Item, quests *questProgressCache) itemViewDTO {
	tracked, _ := store.APIItemTracked(ctx, i.ID)
	state := 0
	if i.Locked {
		state |= investment.ItemStateLocked
	}
	if tracked {
		state |= investment.ItemStateTracked
	}
	hash, def, _ := investment.ResolveAPIItem(uint32(i.PublicHash), uint16(i.RawBAPKind))
	i.PublicHash = int64(hash)
	objectives := quests.objectivesForItem(ctx, store, i)

	location := investment.ItemLocationInventory
	if i.Container == "vault" {
		location = investment.ItemLocationVault
	} else if i.Container == "postmaster" || i.Container == "lost_items" {
		location = investment.ItemLocationPostmaster
	}
	primaryStat := investment.StatDefense
	if def.ItemType == investment.ItemTypeWeapon {
		primaryStat = investment.StatAttack
	}
	view := itemViewDTO{
		ItemHash:       uint32(i.PublicHash),
		ItemInstanceID: id(i.RuntimeKeyHex),
		IsEquipped:     i.Container == "equipped",
		StackSize:      i.StackCount,
		Stats:          []any{},
		TalentGridHash: def.TalentGridHash,
		Nodes:          []talentNodeDTO{},
		Dyes:           []dyeDTO{},
		Locked:         i.Locked,
		IsLocked:       i.Locked,
		State:          state,
		Location:       location,
		BucketHash:     investment.BucketHash(i.Bucket),
		PrimaryStat:    &statDTO{StatHash: primaryStat, Value: i.PowerLevel, MaximumValue: 0},
		Objectives:     objectives,
	}
	if raw, err := store.APIItemSource(ctx, i.ID); err == nil && raw != "" {
		applyItemSourceJSON(&view, []byte(raw))
	}
	return storedItemView(ctx, store, i, def, view)
}

func (s *Server) accountView(w http.ResponseWriter, r *http.Request, store *db.Store, a db.Account) {
	currencies, err := store.AccountCurrencies(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, "Currencies unavailable")
		return
	}
	chars, err := store.ListCharacters(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, "Roster unavailable")
		return
	}
	out := make([]characterViewDTO, 0, len(chars))
	score := 0
	for _, c := range chars {
		score = max(score, db.CharacterGrimoireScore(c))
		view, err := storedCharView(r.Context(), store, a, c)
		if err != nil {
			fail(w, http.StatusInternalServerError, "Character unavailable")
			return
		}
		out = append(out, view)
	}
	data(w, accountViewDTO{
		MembershipID:   id(a.ParentKeyHex),
		MembershipType: investment.MembershipPlayStation,
		Characters:     out,
		Inventory: accountInventoryDTO{
			Items:      []any{},
			Currencies: currencies,
		},
		GrimoireScore:  score,
		VendorReceipts: []any{},
		DateLastPlayed: a.UpdatedAt,
		Versions:       0,
	})
}

func (s *Server) inventory(w http.ResponseWriter, r *http.Request, store *db.Store, c db.Character, vault, summary bool) {
	currencies, err := store.AccountCurrencies(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, "Currencies unavailable")
		return
	}
	items, err := store.ListItems(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, "Inventory unavailable")
		return
	}
	selected := make([]db.Item, 0, len(items))
	for _, i := range items {
		if (vault && i.Container == "vault") || (!vault && i.CharacterID == c.ID && i.Container != "vault") {
			selected = append(selected, i)
		}
	}
	quests := newQuestProgressCache()
	if summary {
		out := make([]itemViewDTO, 0, len(selected))
		for _, i := range selected {
			out = append(out, itemViewWithQuests(r.Context(), store, i, quests))
		}
		inventoryData(w, r, inventorySummaryDTO{Items: out, Currencies: currencies}, selected, currencies)
		return
	}
	byHash := map[uint32]*inventoryBucketDTO{}
	if vault {
		for _, group := range investment.VaultBuckets {
			byHash[group.Hash] = &inventoryBucketDTO{Items: []itemViewDTO{}, BucketHash: group.Hash}
		}
	}
	for _, i := range selected {
		hash := investment.BucketHash(i.Bucket)
		if vault {
			hash = investment.VaultBucketHash(i.Bucket)
		}
		if i.Container == "postmaster" || i.Container == "lost_items" {
			hash = 215593132
		}
		if byHash[hash] == nil {
			byHash[hash] = &inventoryBucketDTO{Items: []itemViewDTO{}, BucketHash: hash}
		}
		byHash[hash].Items = append(byHash[hash].Items, itemViewWithQuests(r.Context(), store, i, quests))
	}
	hashes := make([]uint32, 0, len(byHash))
	for h := range byHash {
		hashes = append(hashes, h)
	}
	sort.Slice(hashes, func(i, j int) bool { return hashes[i] < hashes[j] })
	if vault {
		out := make([]*inventoryBucketDTO, 0, len(hashes))
		for _, h := range hashes {
			out = append(out, byHash[h])
		}
		inventoryData(w, r, vaultInventoryDTO{Buckets: out, Currencies: currencies}, selected, currencies)
		return
	}
	out := characterInventoryBucketsDTO{
		Equippable: []*inventoryBucketDTO{},
		Item:       []*inventoryBucketDTO{},
		Invisible:  []*inventoryBucketDTO{},
	}
	for _, h := range hashes {
		switch investment.BucketName(h) {
		case "material", "consumable", "bounty", "mission":
			out.Item = append(out.Item, byHash[h])
		case "quest", "":
			out.Invisible = append(out.Invisible, byHash[h])
		default:
			out.Equippable = append(out.Equippable, byHash[h])
		}
	}
	inventoryData(w, r, characterInventoryDTO{Buckets: out, Currencies: currencies}, selected, currencies)
}

func (s *Server) progression(w http.ResponseWriter, r *http.Request, store *db.Store, c db.Character) {
	var saved struct {
		BungieProgression *struct {
			IsPrestigeLevel        *bool           `json:"isPrestigeLevel"`
			PercentToNextLevel     *float64        `json:"percentToNextLevel"`
			FactionProgressionHash *uint32         `json:"factionProgressionHash"`
			LevelProgression       json.RawMessage `json:"levelProgression"`
		} `json:"bungie_progression"`
	}
	_ = json.Unmarshal([]byte(c.ProgressionJSON), &saved)
	progressions, err := store.ProgressionView(r.Context(), c.ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "Progression unavailable")
		return
	}
	result := progressionResponseDTO{
		Progressions:       progressions,
		BaseCharacterLevel: c.Level,
	}
	if imported := saved.BungieProgression; imported != nil {
		if imported.IsPrestigeLevel != nil {
			result.IsPrestigeLevel = *imported.IsPrestigeLevel
		}
		if imported.PercentToNextLevel != nil {
			result.PercentToNextLevel = *imported.PercentToNextLevel
		}
		if imported.FactionProgressionHash != nil {
			result.FactionProgressionHash = *imported.FactionProgressionHash
		}
		if len(imported.LevelProgression) > 0 {
			result.LevelProgression = imported.LevelProgression
		}
	}
	if level, percent := characterLevelProgression(progressions); level != nil {
		result.LevelProgression = level
		result.PercentToNextLevel = percent
	}
	data(w, result)
}

func progressionHashValue(v any) (uint32, bool) {
	switch n := v.(type) {
	case uint32:
		return n, true
	case int:
		if n >= 0 {
			return uint32(n), true
		}
	case int64:
		if n >= 0 {
			return uint32(n), true
		}
	case float64:
		if n >= 0 && n == float64(uint32(n)) {
			return uint32(n), true
		}
	}
	return 0, false
}

// ProgressionView replaces known progression counters with typed int32 values
// from live storage. Both character views derive their percentage from those
// counters, without JSON round trips or trusting provider-time percentages.
func characterLevelProgression(progressions []map[string]any) (map[string]any, float64) {
	definition, ok := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	if !ok {
		return nil, 0
	}
	for _, progression := range progressions {
		hash, ok := progressionHashValue(progression["progressionHash"])
		if !ok || hash != investment.ProgressionCharacterLevel {
			continue
		}
		total, ok := progression["currentProgress"].(int32)
		if !ok {
			return progression, 0
		}
		_, current, next := definition.Rank(int64(total))
		if next > 0 {
			return progression, float64(current) * 100 / float64(next)
		}
		return progression, 0
	}
	return nil, 0
}
