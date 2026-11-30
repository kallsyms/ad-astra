package destinyapi

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
)

type importAccountStatusDTO struct {
	RPCNIssuer     string `json:"rpcnIssuer"`
	RPCNUserID     string `json:"rpcnUserId"`
	CharacterCount int    `json:"characterCount"`
	CharacterLimit int    `json:"characterLimit"`
}

type importStatusResponseDTO struct {
	Accounts []importAccountStatusDTO `json:"accounts"`
	Imports  []db.BungieImportSource  `json:"imports"`
}

func (s *Server) importStatus(w http.ResponseWriter, r *http.Request, p identity.Principal) {
	accounts := make([]importAccountStatusDTO, 0, len(p.RPCN))
	imports := []db.BungieImportSource{}
	for _, link := range p.RPCN {
		count := 0
		a, err := s.Store.FindRPCNAccount(r.Context(), link.Issuer, link.UserID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			fail(w, http.StatusInternalServerError, "Account unavailable")
			return
		}
		if err == nil {
			scoped, err := s.Store.WithAccount(r.Context(), a.ID)
			if err != nil {
				fail(w, http.StatusInternalServerError, "Account unavailable")
				return
			}
			characters, err := scoped.ListCharacters(r.Context())
			if err != nil {
				fail(w, http.StatusInternalServerError, "Characters unavailable")
				return
			}
			count = len(characters)
			sources, err := scoped.BungieImportSources(r.Context())
			if err != nil {
				fail(w, http.StatusInternalServerError, "Import history unavailable")
				return
			}
			imports = append(imports, sources...)
		}
		accounts = append(accounts, importAccountStatusDTO{
			RPCNIssuer:     link.Issuer,
			RPCNUserID:     link.UserID,
			CharacterCount: count,
			CharacterLimit: db.MaxCharactersPerAccount,
		})
	}
	reply(w, importStatusResponseDTO{Accounts: accounts, Imports: imports})
}
