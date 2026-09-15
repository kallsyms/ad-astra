package accountservice

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
)

type choice struct{ Label, Value string }

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	uid := s.uid(r)
	data := map[string]any{"SignedIn": uid != "", "CSRF": s.Sessions.GetString(r.Context(), "csrf"), "Notice": s.Sessions.PopString(r.Context(), "notice"), "Consumers": s.Config.Consumers}
	if uid != "" {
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
				data["BungieLinked"] = true
			}
		} else {
			data["BungieError"] = e.Error()
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	homeTemplate.Execute(w, data)
}

var homeTemplate = template.Must(template.New("home").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Ad Astra · Your Guardians</title><style>
:root{color-scheme:dark;font:16px/1.6 system-ui;background:#101923;color:#e8edf2}body{max-width:840px;margin:64px auto;padding:0 24px}h1{font-weight:500;font-size:48px;letter-spacing:-2px;margin:8px 0}h2{font-size:22px;font-weight:500}.eyebrow{color:#c7ad7f;letter-spacing:4px;font-size:12px}p{color:#b8c5d2}.card{background:#182532;border:1px solid #304254;border-radius:12px;padding:26px;margin:24px 0}input,textarea,select{box-sizing:border-box;width:100%;font:inherit;background:#111c27;color:inherit;border:1px solid #456076;border-radius:6px;padding:10px;margin:6px 0 14px}button{background:#d9bd89;color:#18212c;border:0;padding:12px 20px;border-radius:6px;font:inherit;cursor:pointer}.secondary{background:#334758;color:#fff}label{display:block}.notice{padding:18px;border-left:3px solid #d9bd89;white-space:pre-wrap;overflow-wrap:anywhere}small{color:#9bb0c1}footer{color:#8399ab;margin:36px 0}</style>
<div class="eyebrow">AD ASTRA</div><h1>Your Guardians. A new frontier.</h1><p>One account for the live world and the sandbox.</p>{{if .Notice}}<div role="status" class="notice">{{.Notice}}</div>{{end}}
{{if not .SignedIn}}<section class="card"><h2>Sign in or create an account</h2><form method="post" action="/login"><input type="hidden" name="csrf" value="{{.CSRF}}"><label>Username<input name="username" autocomplete="username" minlength="3" maxlength="32" required></label><label>Password<input type="password" name="password" autocomplete="current-password" minlength="12" maxlength="72" required></label><button>Sign in</button> <button class="secondary" formaction="/register">Create account</button></form><p><small>Use at least 12 characters for your password. No email address is required.</small></p></section>
{{else}}<p>Signed in as <strong>{{.Username}}</strong></p><section class="card"><h2>1. Link RPCN</h2>{{range .RPCN}}<p>✓ {{.Label}}</p>{{end}}<p>Link the RPCN account you use in RPCS3 with a fresh, signed Destiny ticket.</p><form method="post" action="/links/rpcn"><input type="hidden" name="csrf" value="{{.CSRF}}"><label>RPCN ticket (base64)<textarea name="ticket" rows="3" required autocomplete="off" spellcheck="false"></textarea></label><button>Verify and link</button></form></section>
<section class="card"><h2>2. Link Bungie</h2>{{if .BungieLinked}}<p>✓ Bungie connected</p>{{else}}<p>{{.BungieError}}</p>{{end}}<p>Authorize access to your Destiny characters. Bungie credentials stay with Bungie.</p><form method="post" action="/links/bungie"><input type="hidden" name="csrf" value="{{.CSRF}}"><button>Connect Bungie.net</button></form><p><small>Public Bungie authorization expires after about an hour. Connect again when needed.</small></p></section>
<section class="card"><h2>3. Bring a Guardian with you</h2><p>Import creates a new character once per environment. Existing characters are preserved. Items unavailable in this game build are reported in the result.</p>{{if and .Characters .RPCN}}<form method="post" action="/imports"><input type="hidden" name="csrf" value="{{.CSRF}}"><label>Character<select name="character">{{range .Characters}}<option value="{{.Value}}">{{.Label}}</option>{{end}}</select></label><label>RPCN account<select name="rpcn">{{range .RPCN}}<option value="{{.Value}}">{{.Label}}</option>{{end}}</select></label><label>Environment<select name="environment">{{range .Consumers}}<option value="{{.ID}}">{{.Name}}</option>{{end}}</select></label><button>Import character</button></form>{{else}}<p><small>Connect both accounts to choose a character.</small></p>{{end}}</section><section class="card"><h2>API access</h2><p>Create a short-lived OAuth bearer token for your own accounts.</p><form method="post" action="/tokens"><input type="hidden" name="csrf" value="{{.CSRF}}"><label>Environment<select name="environment">{{range .Consumers}}<option value="{{.ID}}">{{.Name}}</option>{{end}}</select></label><button>Create access token</button></form><form method="post" action="/tokens/revoke"><input type="hidden" name="csrf" value="{{.CSRF}}"><p><button class="secondary">Revoke all API tokens</button></p></form></section><form method="post" action="/logout"><input type="hidden" name="csrf" value="{{.CSRF}}"><button class="secondary">Sign out</button></form>{{end}}<footer>Ad Astra · Destiny preservation</footer></html>`))
