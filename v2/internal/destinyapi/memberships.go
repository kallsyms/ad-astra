package destinyapi

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// GetMembershipsForCurrentUser resolves authenticated identities, never public
// display names. Reading memberships must not provision game accounts.
func (s *Server) currentMemberships(w http.ResponseWriter, r *http.Request) {
	p, ok := s.authenticate(w, r)
	if !ok {
		return
	}
	memberships := []any{}
	for _, link := range p.RPCN {
		a, err := s.Store.FindRPCNAccount(r.Context(), link.Issuer, link.UserID)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			fail(w, 500, "Account unavailable")
			return
		}
		memberships = append(memberships, map[string]any{"membershipId": id(a.ParentKeyHex), "membershipType": investment.MembershipPlayStation, "displayName": a.DisplayName, "iconPath": ""})
	}
	reply(w, map[string]any{"destinyMemberships": memberships})
}
