package accountservice

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
)

type choice struct{ Label, Value string }

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	uid := s.uid(r)
	data := map[string]any{"SignedIn": uid != "", "Page": "account", "CSRF": s.ensureCSRF(r.Context()), "Notice": s.Sessions.PopString(r.Context(), "notice"), "Consumers": s.Config.Consumers}
	if uid != "" {
		data["RPCNChallenge"] = s.ensureRPCNLinkChallenge(r.Context())
		var warnings []string
		if json.Unmarshal([]byte(s.Sessions.PopString(r.Context(), "import_warnings")), &warnings) == nil {
			data["ImportWarnings"] = warnings
		}
		var name string
		s.Store.row(r.Context(), `SELECT username FROM aa_users WHERE id=?`, uid).Scan(&name)
		data["Username"] = name
		links, e := s.links(r.Context(), uid)
		if e != nil {
			http.Error(w, "account unavailable", http.StatusInternalServerError)
			return
		}
		choices := []choice{}
		for _, l := range links {
			b, _ := json.Marshal(l)
			choices = append(choices, choice{l.OnlineID, string(b)})
		}
		data["RPCN"] = choices
		var linked int
		if e := s.Store.row(r.Context(), `SELECT COUNT(*) FROM aa_links WHERE user_id=? AND provider='bungie'`, uid).Scan(&linked); e != nil {
			http.Error(w, "account unavailable", http.StatusInternalServerError)
			return
		}
		data["BungieLinked"] = linked > 0
		if linked > 0 {
			if t, e := s.bungieToken(r.Context(), uid); e == nil {
				members, e := s.memberships(r.Context(), t.AccessToken)
				if e != nil {
					data["BungieError"] = "Could not load Bungie memberships."
				} else {
					chars := []choice{}
					for _, m := range members {
						if m.Type != 1 && m.Type != 2 {
							continue
						}
						var account struct {
							Data struct {
								Characters []identity.Character `json:"characters"`
							} `json:"data"`
						}
						if e = s.bungieGet(r.Context(), t.AccessToken, fmt.Sprintf("/D1/Platform/Destiny/%d/Account/%s/", m.Type, m.ID), &account); e != nil {
							data["BungieError"] = "Could not load Bungie characters."
							continue
						}
						for _, c := range account.Data.Characters {
							in := importRequest{MembershipType: m.Type, MembershipID: m.ID, CharacterID: c.Base.CharacterID}
							b, _ := json.Marshal(in)
							classes := []string{"Titan", "Hunter", "Warlock"}
							class := "Guardian"
							if c.Base.ClassType >= 0 && c.Base.ClassType < 3 {
								class = classes[c.Base.ClassType]
							}
							chars = append(chars, choice{fmt.Sprintf("%s · %s · level %d · light %d", m.Name, class, c.Level, c.Base.PowerLevel), string(b)})
						}
					}
					data["Characters"] = chars
				}
			} else {
				data["BungieNeedsAuthorization"] = true
			}
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	homeTemplate.Execute(w, data)
}

//go:embed home.html
var homeHTML string

var homeTemplate = template.Must(template.New("home").Parse(navHTML + homeHTML))

//go:embed downloads/rpcn_link_ticket.py
var rpcnTicketHelper []byte

func (s *Server) downloadRPCNTicketHelper(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/x-python; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="rpcn_link_ticket.py"`)
	w.Write(rpcnTicketHelper)
}
