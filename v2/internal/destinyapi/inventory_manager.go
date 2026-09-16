package destinyapi

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// The account website consumes this authenticated projection rather than
// guessing membership ownership from a public display-name search.
func (s *Server) inventoryManager(w http.ResponseWriter, r *http.Request) {
	p, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	if r.Method == http.MethodPost {
		var in struct {
			ItemID      string `json:"itemId"`
			CharacterID string `json:"characterId"`
			ToVault     bool   `json:"toVault"`
			Equip       bool   `json:"equip"`
		}
		if err := decode(r, &in); err != nil {
			fail(w, 400, err.Error())
			return
		}
		k, err := key(in.ItemID)
		if err != nil {
			fail(w, 400, "Invalid item ID")
			return
		}
		item, err := s.Store.ItemByRuntimeKey(r.Context(), k)
		if err != nil || !s.owned(r.Context(), p, item.OwnerAccountID) {
			fail(w, 403, "Item is not owned by the authenticated account")
			return
		}
		scoped, err := s.Store.WithAccount(r.Context(), item.OwnerAccountID)
		if err != nil {
			fail(w, 500, "Account unavailable")
			return
		}
		var target db.Character
		if !in.ToVault {
			target, err = character(r.Context(), scoped, in.CharacterID)
			if err != nil {
				fail(w, 403, "Destination character is not owned")
				return
			}
		}
		if err := scoped.MoveInventoryItem(r.Context(), k, target.ID, in.ToVault, in.Equip); err != nil {
			fail(w, 400, err.Error())
			return
		}
		if err := s.sync(r.Context(), item.OwnerAccountID); err != nil {
			w.Header().Set("X-Ad-Astra-Delivery", "deferred")
		}
		reply(w, 0)
		return
	}
	accounts := []map[string]string{}
	var selected db.Account
	requested := r.URL.Query().Get("membershipId")
	for _, link := range p.RPCN {
		a, err := s.Store.FindRPCNAccount(r.Context(), link.Issuer, link.UserID)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			fail(w, 500, "Account unavailable")
			return
		}
		publicID := id(a.ParentKeyHex)
		accounts = append(accounts, map[string]string{"membershipId": publicID, "name": a.DisplayName})
		if (requested == "" && selected.ID == "") || requested == publicID {
			selected = a
		}
	}
	if requested != "" && selected.ID == "" {
		fail(w, 403, "Account not owned")
		return
	}
	result := map[string]any{"accounts": accounts, "membershipId": "", "characters": []any{}, "items": []any{}, "currencies": []any{}}
	if selected.ID == "" {
		data(w, result)
		return
	}
	scoped, err := s.Store.WithAccount(r.Context(), selected.ID)
	if err != nil {
		fail(w, 500, "Account unavailable")
		return
	}
	chars, err := scoped.ListCharacters(r.Context())
	if err != nil {
		fail(w, 500, "Characters unavailable")
		return
	}
	publicIDs := map[string]string{}
	characters := []any{}
	for _, c := range chars {
		view, err := storedCharView(r.Context(), scoped, selected, c)
		if err != nil {
			fail(w, 500, "Character unavailable")
			return
		}
		publicIDs[c.ID] = id(c.RuntimeKeyHex)
		// Preserve the canonical character response, including current level,
		// Light and XP. Unsupported attributes are absent rather than stale.
		view["raceName"] = c.Race
		characters = append(characters, view)
	}
	items, err := scoped.ListItems(r.Context())
	if err != nil {
		fail(w, 500, "Items unavailable")
		return
	}
	views := []any{}
	for _, i := range items {
		def, known := investment.APIItemByHash(uint32(i.PublicHash))
		if i.PublicHash == 0 {
			def, known = investment.APIItemByRawKind(uint16(i.RawBAPKind))
		}
		view := itemView(r.Context(), scoped, i)
		name := def.Name
		if name == "" {
			name = i.Name
		}
		view["name"], view["typeName"], view["icon"] = name, def.TypeName, bungieImagePath(def.Icon)
		view["tierType"], view["classType"] = def.TierType, def.ClassType
		view["characterId"], view["container"] = publicIDs[i.CharacterID], i.Container
		view["bucket"] = investment.BucketName(investment.BucketHash(i.Bucket))
		view["canTransfer"] = known && !def.NonTransferable && i.Bucket != "quest" && i.Bucket != "bounty" && (i.Container == "equipped" || i.Container == "backpack" || i.Container == "inventory" || i.Container == "vault")
		views = append(views, view)
	}
	currencies, err := scoped.AccountCurrencies(r.Context())
	if err != nil {
		fail(w, 500, "Currencies unavailable")
		return
	}
	capacities := map[string]int{}
	for _, group := range []string{"primary", "helmet", "material"} {
		if layout, ok := investment.InventoryLayout(investment.VaultBucketHash(group)); ok {
			capacities[group] = layout.Capacity
		}
	}
	currencyViews := []any{}
	for _, currency := range currencies {
		def, _ := investment.APIItemByHash(currency.Hash)
		currencyViews = append(currencyViews, map[string]any{"itemHash": currency.Hash, "value": currency.Value, "name": def.Name})
	}
	result["membershipId"], result["characters"], result["items"], result["currencies"], result["vaultCapacities"] = id(selected.ParentKeyHex), characters, views, currencyViews, capacities
	data(w, result)
}

func bungieImagePath(path string) string {
	if strings.HasPrefix(path, "/common/") && !strings.ContainsAny(path, "\\\r\n") {
		return path
	}
	return ""
}
