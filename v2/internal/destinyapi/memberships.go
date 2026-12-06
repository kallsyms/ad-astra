package destinyapi

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

type membershipDTO struct {
	MembershipType int    `json:"membershipType"`
	MembershipID   string `json:"membershipId"`
	DisplayName    string `json:"displayName"`
	IconPath       string `json:"iconPath"`
}

type currentMembershipsResponseDTO struct {
	DestinyMemberships []membershipDTO `json:"destinyMemberships"`
}

// GetMembershipsForCurrentUser resolves authenticated identities, never public
// display names. Reading memberships must not provision game accounts.
func (s *Server) currentMemberships(w http.ResponseWriter, r *http.Request, p identity.Principal) {
	memberships := make([]membershipDTO, 0, len(p.ShadNet))
	for _, link := range p.ShadNet {
		a, err := s.Store.FindShadNetAccount(r.Context(), link.Issuer, link.UserID)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			fail(w, http.StatusInternalServerError, "Account unavailable")
			return
		}
		memberships = append(memberships, membershipDTO{
			MembershipID:   id(a.ParentKeyHex),
			MembershipType: investment.MembershipPlayStation,
			DisplayName:    a.DisplayName,
			IconPath:       "",
		})
	}
	reply(w, currentMembershipsResponseDTO{DestinyMemberships: memberships})
}
