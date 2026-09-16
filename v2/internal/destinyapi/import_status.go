package destinyapi

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func (s *Server) importStatus(w http.ResponseWriter, r *http.Request) {
	p, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	accounts := []any{}
	imports := []db.BungieImportSource{}
	for _, link := range p.RPCN {
		count := 0
		a, err := s.Store.FindRPCNAccount(r.Context(), link.Issuer, link.UserID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			fail(w, 500, "Account unavailable")
			return
		}
		if err == nil {
			scoped, err := s.Store.WithAccount(r.Context(), a.ID)
			if err != nil {
				fail(w, 500, "Account unavailable")
				return
			}
			characters, err := scoped.ListCharacters(r.Context())
			if err != nil {
				fail(w, 500, "Characters unavailable")
				return
			}
			count = len(characters)
			sources, err := scoped.BungieImportSources(r.Context())
			if err != nil {
				fail(w, 500, "Import history unavailable")
				return
			}
			imports = append(imports, sources...)
		}
		accounts = append(accounts, map[string]any{"rpcnIssuer": link.Issuer, "rpcnUserId": link.UserID, "characterCount": count, "characterLimit": db.MaxCharactersPerAccount})
	}
	reply(w, map[string]any{"accounts": accounts, "imports": imports})
}
