package destinyapi

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const (
	importTimestampHeader = "X-Ad-Astra-Import-Timestamp"
	importSignatureHeader = "X-Ad-Astra-Import-Signature"
	importSignatureSkew   = 5 * time.Minute
)

type importCharacterRequest struct {
	Token          string             `json:"token,omitempty"`
	MembershipType int                `json:"membershipType"`
	MembershipID   string             `json:"membershipId"`
	CharacterID    string             `json:"characterId"`
	ShadNetIssuer  string             `json:"shadnetIssuer"`
	ShadNetUserID  string             `json:"shadnetUserId"`
	Snapshot       *identity.Snapshot `json:"snapshot,omitempty"`
}

type internalImportRequest struct {
	Token          string `json:"token,omitempty"`
	MembershipType int    `json:"membershipType"`
	MembershipID   string `json:"membershipId"`
	CharacterID    string `json:"characterId"`
	ShadNetIssuer  string `json:"shadnetIssuer"`
	ShadNetUserID  string `json:"shadnetUserId"`
}

func (s *Server) verifyImportSignature(subject, timestamp, signature string, rawBody []byte, now time.Time) bool {
	if s.Identity.Secret == "" || s.Identity.ID == "" || subject == "" || timestamp == "" || signature == "" {
		return false
	}
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	skew := now.Sub(time.Unix(ts, 0))
	if skew < -importSignatureSkew || skew > importSignatureSkew {
		return false
	}
	provided, err := hex.DecodeString(signature)
	if err != nil || len(provided) != sha256.Size {
		return false
	}
	expected := identity.ImportSignature(s.Identity.Secret, s.Identity.ID, subject, timestamp, rawBody)
	return hmac.Equal(provided, expected)
}

func (s *Server) importCharacter(w http.ResponseWriter, r *http.Request, p identity.Principal) {
	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			fail(w, http.StatusRequestEntityTooLarge, "Import snapshot too large")
		} else {
			fail(w, http.StatusBadRequest, "Unreadable import request")
		}
		return
	}
	var in importCharacterRequest
	if err := decodeReader(bytes.NewReader(rawBody), &in); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if !investment.IsBungieImportMembershipType(in.MembershipType) {
		fail(w, http.StatusBadRequest, "Select a PlayStation or Xbox Destiny membership")
		return
	}
	if _, err := key(in.MembershipID); err != nil {
		fail(w, http.StatusBadRequest, "Invalid Bungie membership ID")
		return
	}
	if _, err := key(in.CharacterID); err != nil {
		fail(w, http.StatusBadRequest, "Invalid Bungie character ID")
		return
	}
	var link *identity.ShadNetLink
	for i := range p.ShadNet {
		if p.ShadNet[i].Issuer == in.ShadNetIssuer && p.ShadNet[i].UserID == in.ShadNetUserID {
			link = &p.ShadNet[i]
			break
		}
	}
	if link == nil {
		fail(w, http.StatusForbidden, "ShadNet account is not linked to this user")
		return
	}

	var snapshot identity.Snapshot
	if in.Snapshot != nil {
		// Pre-fetched snapshots pushed by accountservice must carry a valid
		// HMAC-SHA256 signature tied to this client, user subject, timestamp,
		// and exact request body. External OAuth clients cannot forge snapshots.
		tsHeader := r.Header.Get(importTimestampHeader)
		sigHeader := r.Header.Get(importSignatureHeader)
		if !s.verifyImportSignature(p.Subject, tsHeader, sigHeader, rawBody, time.Now()) {
			fail(w, http.StatusForbidden, "Invalid import snapshot signature")
			return
		}
		snapshot = *in.Snapshot
	} else {
		// Fallback for external OAuth API callers that do not push a signed snapshot.
		internalReq := internalImportRequest{
			Token:          identity.Bearer(r),
			MembershipType: in.MembershipType,
			MembershipID:   in.MembershipID,
			CharacterID:    in.CharacterID,
			ShadNetIssuer:  in.ShadNetIssuer,
			ShadNetUserID:  in.ShadNetUserID,
		}
		if err := s.Identity.Call(r.Context(), "/internal/import", internalReq, &snapshot); err != nil {
			slog.Warn("import snapshot fetch failed", "error", err)
			if strings.HasPrefix(err.Error(), "identity service rejected request (") {
				fail(w, http.StatusBadRequest, err.Error())
				return
			}
			fail(w, http.StatusBadGateway, "Identity service unavailable")
			return
		}
	}

	if snapshot.Character.Base.CharacterID != in.CharacterID || snapshot.Character.Base.MembershipID != in.MembershipID ||
		snapshot.MembershipID != in.MembershipID ||
		snapshot.MembershipType != in.MembershipType {
		fail(w, http.StatusBadGateway, "Upstream snapshot identity mismatch")
		return
	}
	a, err := s.Store.ResolveShadNetAccount(r.Context(), link.Issuer, link.UserID, link.OnlineID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "Account unavailable")
		return
	}
	scoped, err := s.Store.WithAccount(r.Context(), a.ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "Account unavailable")
		return
	}
	result, err := scoped.ImportBungieCharacter(r.Context(), snapshot)
	if err != nil {
		fail(w, http.StatusConflict, err.Error())
		return
	}
	reply(w, result)
}
