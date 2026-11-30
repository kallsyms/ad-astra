package destinyapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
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
	RPCNIssuer     string             `json:"rpcnIssuer"`
	RPCNUserID     string             `json:"rpcnUserId"`
	Snapshot       *identity.Snapshot `json:"snapshot,omitempty"`
}

type internalImportRequest struct {
	Token          string `json:"token,omitempty"`
	MembershipType int    `json:"membershipType"`
	MembershipID   string `json:"membershipId"`
	CharacterID    string `json:"characterId"`
	RPCNIssuer     string `json:"rpcnIssuer"`
	RPCNUserID     string `json:"rpcnUserId"`
}

func computeImportSignature(secret, clientID, subject, timestamp string, rawBody []byte) []byte {
	bodyDigest := sha256.Sum256(rawBody)
	mac := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(mac, "ad-astra-import-v1\n%s\n%s\n%s\n%x", clientID, subject, timestamp, bodyDigest)
	return mac.Sum(nil)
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
	expected := computeImportSignature(s.Identity.Secret, s.Identity.ID, subject, timestamp, rawBody)
	return hmac.Equal(provided, expected)
}

func (s *Server) importCharacter(w http.ResponseWriter, r *http.Request, p identity.Principal) {
	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	var in importCharacterRequest
	if err := decodeBytes(rawBody, &in); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	var link *identity.RPCNLink
	for i := range p.RPCN {
		if p.RPCN[i].Issuer == in.RPCNIssuer && p.RPCN[i].UserID == in.RPCNUserID {
			link = &p.RPCN[i]
			break
		}
	}
	if link == nil {
		fail(w, http.StatusForbidden, "RPCN account is not linked to this user")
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
			RPCNIssuer:     in.RPCNIssuer,
			RPCNUserID:     in.RPCNUserID,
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

	if snapshot.Character.Base.CharacterID != in.CharacterID ||
		snapshot.MembershipID != in.MembershipID ||
		snapshot.MembershipType != in.MembershipType {
		fail(w, http.StatusBadGateway, "Upstream snapshot identity mismatch")
		return
	}
	a, err := s.Store.ResolveRPCNAccount(r.Context(), link.Issuer, link.UserID, link.OnlineID)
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
