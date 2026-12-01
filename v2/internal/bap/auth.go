package bap

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
)

const maxLoginFrameBody = 64 << 10

// Authenticate before allocating account state or registering a public peer.
// Retail C19 is a protobuf whose field 1 echoes SignOn's opaque session blob.
func (s *Server) authenticateConnection(ctx context.Context, conn net.Conn) (Frame, db.LoginIdentity, error) {
	if s.Store == nil {
		return Frame{}, db.LoginIdentity{}, fmt.Errorf("authentication database unavailable")
	}
	if err := conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return Frame{}, db.LoginIdentity{}, err
	}
	defer conn.SetDeadline(time.Time{})
	limit := maxLoginFrameBody
	if s.MaxFrameBody > 0 && s.MaxFrameBody < limit {
		limit = s.MaxFrameBody
	}
	for i := 0; i < 2; i++ {
		frame, err := ReadFrame(conn, limit)
		if err != nil {
			return Frame{}, db.LoginIdentity{}, err
		}
		if frame.Kind != FrameKindClear {
			return Frame{}, db.LoginIdentity{}, fmt.Errorf("expected login")
		}
		p, err := ParsePlaintext(frame.Body)
		if err != nil {
			return Frame{}, db.LoginIdentity{}, err
		}
		if i == 0 && p.ID == MsgRetailPrefaceReq {
			payload, err := generateRetailPrefaceResponse(p.Payload)
			if err != nil {
				return Frame{}, db.LoginIdentity{}, err
			}
			if _, err = conn.Write(BuildClearBAPMessage(MsgRetailPrefaceResp, p.Context, payload)); err != nil {
				return Frame{}, db.LoginIdentity{}, err
			}
			continue
		}
		if p.ID != MsgSessionLoginReq {
			return Frame{}, db.LoginIdentity{}, fmt.Errorf("expected login credential")
		}
		token, err := loginCredential(p.Payload)
		if err != nil {
			return Frame{}, db.LoginIdentity{}, err
		}
		account, err := s.Store.AuthenticatedLogin(ctx, token)
		return frame, account, err
	}
	return Frame{}, db.LoginIdentity{}, fmt.Errorf("missing login")
}

// A newly authenticated account has no character yet. Account/roster bootstrap
// must still succeed; gameplay methods continue to require a selected character.
func (s *Session) accountProjectionState(ctx context.Context) (db.Account, db.Character, error) {
	a, c, err := s.server.Store.SelectedAccount(ctx)
	if errors.Is(err, sql.ErrNoRows) && a.ID != "" && a.SelectedCharacterID == "" {
		err = nil
	}
	if err == nil {
		s.cacheAccountProjection(a, c)
	}
	return a, c, err
}

func (s *Session) cacheAccountProjection(a db.Account, c db.Character) {
	if s == nil {
		return
	}
	accountKey, _ := parseHexUint64(a.ParentKeyHex)
	characterKey, _ := parseHexUint64(c.RuntimeKeyHex)
	s.mu.Lock()
	oldKey := s.identityCache.accountKey
	s.identityCache = cachedSessionIdentity{
		populated:    true,
		accountID:    a.ID,
		accountKey:   accountKey,
		characterID:  c.ID,
		characterKey: characterKey,
	}
	s.mu.Unlock()
	if s.role == "main" && s.server != nil && s.server.Registry != nil && (oldKey != accountKey || accountKey != 0) {
		s.server.Registry.indexMainAccountKey(s, accountKey)
	}
}

func (s *Session) invalidateCachedCharacter() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.identityCache.characterID = ""
	s.identityCache.characterKey = 0
	s.mu.Unlock()
	s.notePeerDetailsChanged()
}

func (s *Session) notePeerDetailsChanged() {
	if s == nil {
		return
	}
	s.peerDetailsVersion.Add(1)
}

func loginCredential(payload []byte) ([]byte, error) {
	fields, err := wire.Parse(payload)
	if err != nil {
		return nil, err
	}
	var token []byte
	found := false
	for _, field := range fields {
		if field.Number != 1 {
			continue
		}
		if found || field.Type != wire.TypeBytes {
			return nil, fmt.Errorf("invalid login credential field")
		}
		found = true
		token = field.Bytes
	}
	return token, nil
}
