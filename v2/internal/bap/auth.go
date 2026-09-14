package bap

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/kallsyms/d1-server/v2/internal/db"
	"github.com/kallsyms/d1-server/v2/internal/wire"
)

// Authenticate before allocating account state or registering a public peer.
// Retail C19 is a protobuf whose field 1 echoes SignOn's opaque session blob.
func (s *Server) authenticateConnection(ctx context.Context, conn net.Conn) (Frame, string, error) {
	if s.Store == nil {
		return Frame{}, "", fmt.Errorf("authentication database unavailable")
	}
	if err := conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return Frame{}, "", err
	}
	defer conn.SetDeadline(time.Time{})
	for i := 0; i < 2; i++ {
		frame, err := ReadFrame(conn, s.MaxFrameBody)
		if err != nil {
			return Frame{}, "", err
		}
		if frame.Kind != FrameKindClear {
			return Frame{}, "", fmt.Errorf("expected login")
		}
		p, err := ParsePlaintext(frame.Body)
		if err != nil {
			return Frame{}, "", err
		}
		if i == 0 && p.ID == MsgRetailPrefaceReq {
			payload := NewRetailPrefaceResponse(nil).Marshal()
			if fixture, ok, err := LoadRetailPrefaceFixture(""); err != nil {
				return Frame{}, "", err
			} else if ok {
				payload = fixture.Payload
			}
			if _, err = conn.Write(BuildClearBAPMessage(MsgRetailPrefaceResp, p.Context, payload)); err != nil {
				return Frame{}, "", err
			}
			continue
		}
		if p.ID != MsgSessionLoginReq {
			return Frame{}, "", fmt.Errorf("expected login credential")
		}
		fs, err := wire.Parse(p.Payload)
		if err != nil {
			return Frame{}, "", err
		}
		var token []byte
		for _, f := range fs {
			if f.Number == 1 {
				if token != nil || f.Type != wire.TypeBytes {
					return Frame{}, "", fmt.Errorf("invalid login credential field")
				}
				token = f.Bytes
			}
		}
		account, err := s.Store.AuthenticateLogin(ctx, token)
		return frame, account, err
	}
	return Frame{}, "", fmt.Errorf("missing login")
}

// A newly authenticated account has no character yet. Account/roster bootstrap
// must still succeed; gameplay methods continue to require a selected character.
func (s *Session) accountProjectionState(ctx context.Context) (db.Account, db.Character, error) {
	a, c, err := s.server.Store.SelectedAccount(ctx)
	if errors.Is(err, sql.ErrNoRows) && a.ID != "" && a.SelectedCharacterID == "" {
		err = nil
	}
	return a, c, err
}
