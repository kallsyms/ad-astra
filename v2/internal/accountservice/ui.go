package accountservice

import (
	_ "embed"
	"html/template"
	"net/http"
)

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	uid := s.uid(r)
	data := map[string]any{"SignedIn": uid != "", "Page": "account", "CSRF": s.ensureCSRF(r.Context()), "Notice": s.Sessions.PopString(r.Context(), "notice"), "Consumers": s.Config.Consumers}
	if uid != "" {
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
		data["CanLink"] = s.Config.ShadNet != nil
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	homeTemplate.Execute(w, data)
}

//go:embed home.html
var homeHTML string

var homeTemplate = template.Must(template.New("home").Parse(navHTML + homeHTML))
