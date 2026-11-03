package bap

import (
	"context"
	"log/slog"
	"sync"

	"github.com/kallsyms/ad-astra/internal/wire"
)

const (
	MsgAnnouncementRequest  uint16 = 0x20
	MsgAnnouncementResponse uint16 = 0x21
	// Packaged flame/fist/wrench notice; this is the dialog record ID.
	announcementTemplateFlameFistWrench uint64 = 0xbdd0284e
)

type announcementState struct {
	sync.Mutex
	previous, pending string
}

type AnnouncementStatus struct {
	Body, Title string
	Template    uint64
}

func (s AnnouncementStatus) Marshal() []byte {
	enc := wire.NewEncoder()
	if s.Body != "" {
		enc.Bytes(1, []byte(s.Body))
	}
	if s.Title != "" {
		enc.Bytes(2, []byte(s.Title))
	}
	enc.Varint(4, s.Template)
	return statusProtobuf(StatusOK, enc.BytesValue())
}

// announcementPayload is called for each native request, including the request
// at character login and the one issued after the current dialog is dismissed.
// DB/history failures never turn an informational notice into a login failure.
func (s *Session) announcementPayload(ctx context.Context) []byte {
	empty := (AnnouncementStatus{}).Marshal()
	if s.server == nil || s.server.Changelog == nil || s.server.Store == nil || s.role == "activity" {
		return empty
	}
	s.announcement.Lock()
	defer s.announcement.Unlock()
	accountID := s.registryAccountID()
	if accountID == "" {
		account, _, _ := s.server.Store.SelectedAccount(ctx)
		accountID = account.ID
	}
	store, err := s.server.Store.WithAccount(ctx, accountID)
	if err != nil {
		slog.Warn("changelog account unavailable", "err", err)
		return empty
	}
	if s.announcement.pending != "" {
		if err := store.AcknowledgeAnnouncement(ctx, s.announcement.previous, s.announcement.pending); err != nil {
			slog.Warn("changelog acknowledgement failed", "err", err)
			return empty
		}
		slog.Info("changelog acknowledged", "session_id", s.id, "revision", s.announcement.pending)
		s.announcement.pending = ""
		return empty
	}
	previous, err := store.AnnouncementRevision(ctx)
	if err != nil {
		slog.Warn("changelog revision unavailable", "err", err)
		return empty
	}
	body := s.server.Changelog.Body(previous, s.server.Sandbox)
	if body == "" {
		return empty
	}
	s.announcement.previous = previous
	s.announcement.pending = s.server.Changelog.Revision()
	slog.Info("changelog offered", "session_id", s.id, "revision", s.announcement.pending, "previous", previous)
	return (AnnouncementStatus{Body: body, Title: "Welcome to Ad Astra", Template: announcementTemplateFlameFistWrench}).Marshal()
}
