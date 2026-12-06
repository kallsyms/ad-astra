package accountservice

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type choice struct{ Label, Value string }

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	uid := s.uid(r)
	data := map[string]any{"SignedIn": uid != "", "Page": "account", "CSRF": s.ensureCSRF(r.Context()), "Notice": s.Sessions.PopString(r.Context(), "notice"), "Consumers": s.Config.Consumers}
	if uid != "" {
		data["CanLink"] = s.Config.ShadNet != nil
		data["CanImport"] = s.Config.BungieAPIKey != ""
		var warnings []string
		if json.Unmarshal([]byte(s.Sessions.PopString(r.Context(), "import_warnings")), &warnings) == nil {
			data["ImportWarnings"] = warnings
		}
		var name string
		if err := s.Store.row(r.Context(), `SELECT username FROM aa_users WHERE id=?`, uid).Scan(&name); err != nil {
			http.Error(w, "account unavailable", http.StatusInternalServerError)
			return
		}
		data["Username"] = name
		links, e := s.links(r.Context(), uid)
		if e != nil {
			http.Error(w, "account unavailable", http.StatusInternalServerError)
			return
		}
		data["Links"] = links
		if s.Config.BungieAPIKey != "" {
			if err := s.loadImportChoices(r.Context(), uid, links, data); err != nil {
				http.Error(w, "account unavailable", http.StatusInternalServerError)
				return
			}
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	homeTemplate.Execute(w, data)
}

func (s *Server) loadImportChoices(ctx context.Context, uid string, links []identity.ShadNetLink, data map[string]any) error {
	targets := make([]choice, 0, len(links))
	for _, link := range links {
		body, err := json.Marshal(link)
		if err != nil {
			return err
		}
		targets = append(targets, choice{Label: link.OnlineID, Value: string(body)})
	}
	data["ShadNet"] = targets
	var linked bool
	if err := s.Store.row(ctx, `SELECT EXISTS(SELECT 1 FROM aa_bungie_links WHERE user_id=?)`, uid).Scan(&linked); err != nil {
		return err
	}
	data["BungieLinked"] = linked
	if !linked {
		return nil
	}
	token, err := s.bungieToken(ctx, uid)
	if err != nil {
		data["BungieNeedsAuthorization"] = true
		return nil
	}
	members, err := s.memberships(ctx, token.AccessToken)
	if err != nil {
		data["BungieError"] = "Could not load Bungie memberships."
		return nil
	}
	var choices []choice
	for _, member := range members {
		if !investment.IsBungieImportMembershipType(member.Type) {
			continue
		}
		var account struct {
			Data struct {
				Characters []identity.Character `json:"characters"`
			} `json:"data"`
		}
		path := fmt.Sprintf("/D1/Platform/Destiny/%d/Account/%s/", member.Type, url.PathEscape(member.ID))
		if err := s.bungieGet(ctx, token.AccessToken, path, &account); err != nil {
			data["BungieError"] = "Could not load all Bungie characters."
			continue
		}
		platform := "PlayStation 4"
		if member.Type == investment.MembershipXbox {
			platform = "Xbox One"
		}
		for _, character := range account.Data.Characters {
			source := importRequest{MembershipType: member.Type, MembershipID: member.ID, CharacterID: character.Base.CharacterID}
			body, err := json.Marshal(source)
			if err != nil {
				return err
			}
			classes := [...]string{"Titan", "Hunter", "Warlock"}
			class := "Guardian"
			if index := character.Base.ClassType; index >= 0 && index < len(classes) {
				class = classes[index]
			}
			choices = append(choices, choice{Label: fmt.Sprintf("%s · %s · %s · level %d · light %d", platform, member.Name, class, character.Level, character.Base.PowerLevel), Value: string(body)})
		}
	}
	data["Characters"] = choices
	return nil
}

//go:embed home.html
var homeHTML string

var homeTemplate = template.Must(template.New("home").Parse(navHTML + homeHTML))
