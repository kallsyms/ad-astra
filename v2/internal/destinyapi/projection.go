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
	classes := map[string]int{"titan": 0,
		"hunter":  1,
		"warlock": 2}
	classHashes := map[string]uint32{"titan": 3655393761,
		"hunter":  671679327,
		"warlock": 2271682572}
	raceHashes := map[string]uint32{"human": 3887404748,
		"awoken": 2803282938,
		"exo":    898834093}
	gender := 0
	if c.Gender == "female" || c.Gender == "feminine" {
		gender = 1
	}
	genderHashes := []uint32{3111576190, 2204441813}
	view := map[string]any{"characterBase": map[string]any{"membershipId": id(a.ParentKeyHex),
		"membershipType":           2,
		"characterId":              id(c.RuntimeKeyHex),
		"classType":                classes[c.Class],
		"classHash":                classHashes[c.Class],
		"raceHash":                 raceHashes[c.Race],
		"genderType":               gender,
		"genderHash":               genderHashes[gender],
		"powerLevel":               c.Light,
		"dateLastPlayed":           c.UpdatedAt,
		"minutesPlayedThisSession": "0",
		"minutesPlayedTotal":       "0",
		"currentActivityHash":      0,
		"lastCompletedStoryHash":   0,
		"stats": map[string]any{"STAT_LIGHT": map[string]any{"statHash": uint32(2391494160),
			"value":        c.Light,
			"maximumValue": 0}},
		"customization": map[string]any{},
		"grimoireScore": 0,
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
					"classType",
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
func itemView(ctx context.Context, store *db.Store, i db.Item) map[string]any {
	tracked, _ := store.APIItemTracked(ctx, i.ID)
	state := 0
	if i.Locked {
		state |= 1
	}
	if tracked {
		state |= 2
	}
	def, _ := investment.APIItemByHash(uint32(i.PublicHash))
	if i.PublicHash == 0 {
		if d, ok := investment.APIItemByRawKind(uint16(i.RawBAPKind)); ok {
			def = d
			i.PublicHash = int64(d.Hash)
		}
	}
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

	location := 1
	if i.Container == "vault" {
		location = 2
	} else if i.Container == "postmaster" || i.Container == "lost_items" {
		location = 4
	}
	view := map[string]any{"itemHash": uint32(i.PublicHash),
		"itemInstanceId":     id(i.RuntimeKeyHex),
		"bindStatus":         0,
		"isEquipped":         i.Container == "equipped",
		"itemLevel":          0,
		"stackSize":          i.StackCount,
		"qualityLevel":       0,
		"stats":              []any{},
		"canEquip":           def.Equippable,
		"equipRequiredLevel": 0,
		"cannotEquipReason":  0,
		"damageType":         0,
		"talentGridHash":     def.TalentGridHash,
		"nodes":              []any{},
		"useCustomDyes":      false,
		"dyes":               []any{},
		"locked":             i.Locked,
		"isLocked":           i.Locked,
		"state":              state,
		"location":           location,
		"bucketHash":         investment.BucketHashes[i.Bucket],
		"transferStatus":     0,
		"primaryStat": map[string]any{"statHash": uint32(3897883278),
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
			return source
		}
	}
	return view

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
	for _, c := range chars {
		out = append(out, charView(a, c))
	}
	data(w, map[string]any{"membershipId": id(a.ParentKeyHex),
		"membershipType": 2,
		"characters":     out,
		"inventory": map[string]any{"items": []any{},
			"currencies": currencies},
		"grimoireScore":  0,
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
	if summary {
		out := []any{}
		for _, i := range items {
			if (vault && i.Container == "vault") || (!vault && i.CharacterID == c.ID && i.Container != "vault") {
				out = append(out, itemView(r.Context(), store, i))
			}
		}
		data(w, map[string]any{"items": out, "currencies": currencies})
		return
	}
	type bucket struct {
		Items []any  `json:"items"`
		Hash  uint32 `json:"bucketHash"`
	}
	byHash := map[uint32]*bucket{}
	for _, i := range items {
		if vault {
			if i.Container != "vault" {
				continue
			}
		} else if i.CharacterID != c.ID || i.Container == "vault" {
			continue
		}
		hash := investment.BucketHashes[i.Bucket]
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
		data(w, map[string]any{"buckets": out,
			"currencies": currencies})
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
	data(w, map[string]any{"buckets": out,
		"currencies": currencies})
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
	for _, p := range progressions {
		if p["progressionHash"] == float64(1716568313) {
			result["levelProgression"] = p
		}
	}
	data(w, result)
}
