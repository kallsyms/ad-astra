package destinyapi

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func charView(a db.Account, c db.Character) map[string]any {
	class, _ := investment.ParseClass(c.Class)
	race, _ := investment.ParseRace(c.Race)
	gender, _ := investment.ParseGender(c.Gender)
	view := map[string]any{"characterBase": map[string]any{"membershipId": id(a.ParentKeyHex),
		"membershipType":           investment.MembershipPlayStation,
		"characterId":              id(c.RuntimeKeyHex),
		"classType":                int(class),
		"classHash":                class.Hash(),
		"raceType":                 int(race),
		"raceHash":                 race.Hash(),
		"genderType":               int(gender),
		"genderHash":               gender.Hash(),
		"powerLevel":               c.Light,
		"dateLastPlayed":           c.UpdatedAt,
		"minutesPlayedThisSession": "0",
		"minutesPlayedTotal":       "0",
		"currentActivityHash":      0,
		"lastCompletedStoryHash":   0,
		"stats": map[string]any{"STAT_LIGHT": map[string]any{"statHash": investment.StatLight,
			"value":        c.Light,
			"maximumValue": 0}},
		"customization": db.CharacterCustomization(c),
		"grimoireScore": db.CharacterGrimoireScore(c),
		"peerView":      map[string]any{"equipment": []any{}}},
		"characterLevel":     c.Level,
		"baseCharacterLevel": c.Level,
		"isPrestigeLevel":    false,
		"percentToNextLevel": 0,
		"emblemPath":         "",
		"backgroundPath":     "",
		"emblemHash":         0}
	var profile map[string]json.RawMessage
	if json.Unmarshal([]byte(c.ProgressionJSON), &profile) == nil {
		var source map[string]any
		if json.Unmarshal(profile["bungie_character"], &source) == nil && source != nil {
			base, ok := source["characterBase"].(map[string]any)
			if ok {
				current := view["characterBase"].(map[string]any)
				for _, k := range []string{"membershipId",
					"membershipType",
					"characterId",
					"powerLevel",
					"dateLastPlayed",
					"classType", "classHash", "raceType", "raceHash", "genderHash", "customization",
					"currentActivityHash", "grimoireScore",
					"genderType"} {
					base[k] = current[k]
				}
				source["characterLevel"] = c.Level
				source["baseCharacterLevel"] = c.Level
				return source
			}
		}
	}
	return view

}

// Account exports preserve historical provider fields while current equipment,
// identity and progression are always projected from the local store.
func storedCharView(ctx context.Context, store *db.Store, a db.Account, c db.Character) (map[string]any, error) {
	view := charView(a, c)
	items, err := store.ItemsForCharacter(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	// Imported image paths are metadata for one emblem, not future choices.
	var previousEmblem uint32
	encodedEmblem, _ := json.Marshal(view["emblemHash"])
	_ = json.Unmarshal(encodedEmblem, &previousEmblem)
	view["emblemHash"] = uint32(0)
	equipment := []any{}
	powers := map[string]int{}
	for _, item := range items {
		if item.CharacterID != c.ID || item.Container != "equipped" {
			continue
		}
		hash, _, _ := investment.ResolveAPIItem(uint32(item.PublicHash), uint16(item.RawBAPKind))
		equipment = append(equipment, map[string]any{"itemHash": hash, "dyes": publicDyes(item.Dyes)})
		powers[item.Bucket] = item.PowerLevel
		if item.Bucket == "emblem" {
			view["emblemHash"] = hash
		}
	}
	if previousEmblem == 0 || previousEmblem != view["emblemHash"] {
		view["emblemPath"], view["backgroundPath"] = "", ""
	}
	base := view["characterBase"].(map[string]any)
	light := investment.EquippedLight(powers)
	base["powerLevel"] = light
	base["peerView"] = map[string]any{"equipment": equipment}
	// Full attribute aggregation is not implemented; provider-time totals
	// become stale when equipment or talents change. Emit only owned totals.
	stats := map[string]any{}
	stats["STAT_LIGHT"] = map[string]any{"statHash": investment.StatLight, "value": light, "maximumValue": 0}
	base["stats"] = stats
	progresses, err := store.ProgressionView(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	_, view["percentToNextLevel"] = characterLevelProgression(progresses)
	return view, nil
}

func itemView(ctx context.Context, store *db.Store, i db.Item) map[string]any {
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
	objectives := []any{}
	if i.Bucket == "quest" || i.Bucket == "bounty" {
		states, _ := store.ListQuestProgress(ctx, i.CharacterID)
		for _, state := range states {
			if state.RuntimeKeyHex != i.RuntimeKeyHex {
				continue
			}
			for n, o := range state.Definition.Objectives {
				objectives = append(objectives, map[string]any{"objectiveHash": o.Hash,
					"progress":   state.Values[n],
					"isComplete": state.Values[n] >= o.Target})
			}
		}
	}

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
	view := map[string]any{"itemHash": uint32(i.PublicHash),
		"itemInstanceId":     id(i.RuntimeKeyHex),
		"bindStatus":         0,
		"isEquipped":         i.Container == "equipped",
		"itemLevel":          0,
		"stackSize":          i.StackCount,
		"qualityLevel":       0,
		"stats":              []any{},
		"equipRequiredLevel": 0,
		"damageType":         0,
		"talentGridHash":     def.TalentGridHash,
		"nodes":              []any{},
		"useCustomDyes":      false,
		"dyes":               []any{},
		"locked":             i.Locked,
		"isLocked":           i.Locked,
		"state":              state,
		"location":           location,
		"bucketHash":         investment.BucketHash(i.Bucket),
		"transferStatus":     0,
		"primaryStat": map[string]any{"statHash": primaryStat,
			"value":        i.PowerLevel,
			"maximumValue": 0},
		"objectives": objectives}
	if raw, e := store.APIItemSource(ctx, i.ID); e == nil && raw != "" {
		var source map[string]any
		if json.Unmarshal([]byte(raw), &source) == nil {
			for _, k := range []string{"itemHash",
				"itemInstanceId",
				"isEquipped",
				"stackSize",
				"locked",
				"isLocked",
				"state",
				"location",
				"bucketHash"} {
				source[k] = view[k]
			}
			if len(objectives) > 0 {
				source["objectives"] = objectives
			}
			return storedItemView(ctx, store, i, def, source)
		}
	}
	return storedItemView(ctx, store, i, def, view)

}
func (s *Server) accountView(w http.ResponseWriter, r *http.Request, store *db.Store, a db.Account) {
	currencies, e := store.AccountCurrencies(r.Context())
	if e != nil {
		fail(w, 500, "Currencies unavailable")
		return
	}
	chars, e := store.ListCharacters(r.Context())
	if e != nil {
		fail(w, 500,
			"Roster unavailable")
		return
	}
	out := []any{}
	score := 0
	for _, c := range chars {
		score = max(score, db.CharacterGrimoireScore(c))
		view, err := storedCharView(r.Context(), store, a, c)
		if err != nil {
			fail(w, 500, "Character unavailable")
			return
		}
		out = append(out, view)
	}
	data(w, map[string]any{"membershipId": id(a.ParentKeyHex),
		"membershipType": investment.MembershipPlayStation,
		"characters":     out,
		"inventory": map[string]any{"items": []any{},
			"currencies": currencies},
		"grimoireScore":  score,
		"vendorReceipts": []any{},
		"dateLastPlayed": a.UpdatedAt,
		"versions":       0})
}
func (s *Server) inventory(w http.ResponseWriter, r *http.Request, store *db.Store, c db.Character, vault, summary bool) {
	currencies, e := store.AccountCurrencies(r.Context())
	if e != nil {
		fail(w, 500, "Currencies unavailable")
		return
	}
	items, e := store.ListItems(r.Context())
	if e != nil {
		fail(w, 500,
			"Inventory unavailable")
		return
	}
	selected := []db.Item{}
	for _, i := range items {
		if (vault && i.Container == "vault") || (!vault && i.CharacterID == c.ID && i.Container != "vault") {
			selected = append(selected, i)
		}
	}
	if summary {
		out := []any{}
		for _, i := range selected {
			out = append(out, itemView(r.Context(), store, i))
		}
		inventoryData(w, r, map[string]any{"items": out, "currencies": currencies}, selected, currencies)
		return
	}
	type bucket struct {
		Items []any  `json:"items"`
		Hash  uint32 `json:"bucketHash"`
	}
	byHash := map[uint32]*bucket{}
	if vault {
		for _, group := range investment.VaultBuckets {
			byHash[group.Hash] = &bucket{Items: []any{}, Hash: group.Hash}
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
			byHash[hash] = &bucket{Items: []any{}, Hash: hash}
		}
		byHash[hash].Items = append(byHash[hash].Items, itemView(r.Context(), store, i))
	}
	hashes := []uint32{}
	for h := range byHash {
		hashes = append(hashes, h)
	}
	sort.Slice(hashes, func(i, j int) bool { return hashes[i] < hashes[j] })
	if vault {
		out := []any{}
		for _, h := range hashes {
			out = append(out, byHash[h])
		}
		inventoryData(w, r, map[string]any{"buckets": out,
			"currencies": currencies}, selected, currencies)
		return
	}
	out := map[string][]any{"Equippable": {},
		"Item":      {},
		"Invisible": {}}
	for _, h := range hashes {
		category := "Equippable"
		switch investment.BucketName(h) {
		case "material",
			"consumable",
			"bounty",
			"mission":
			category = "Item"
		case "quest",
			"":
			category = "Invisible"
		}
		out[category] = append(out[category], byHash[h])
	}
	inventoryData(w, r, map[string]any{"buckets": out,
		"currencies": currencies}, selected, currencies)
}
func (s *Server) progression(w http.ResponseWriter, r *http.Request, store *db.Store, c db.Character) {
	var saved map[string]any
	json.Unmarshal([]byte(c.ProgressionJSON), &saved)
	progressions, err := store.ProgressionView(r.Context(), c.ID)
	if err != nil {
		fail(w, 500, "Progression unavailable")
		return
	}
	var imported map[string]any
	if p, ok := saved["bungie_progression"].(map[string]any); ok {
		imported = p
	}
	result := map[string]any{"progressions": progressions, "baseCharacterLevel": c.Level, "isPrestigeLevel": false, "percentToNextLevel": 0, "factionProgressionHash": 0}
	for _, key := range []string{"isPrestigeLevel", "percentToNextLevel", "factionProgressionHash", "levelProgression"} {
		if value, ok := imported[key]; ok {
			result[key] = value
		}
	}
	if level, percent := characterLevelProgression(progressions); level != nil {
		result["levelProgression"] = level
		result["percentToNextLevel"] = percent
	}

	data(w, result)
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
		if progression["progressionHash"] != float64(investment.ProgressionCharacterLevel) {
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
