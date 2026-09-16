package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func (s *Store) AnnouncementRevision(ctx context.Context) (string, error) {
	if s.accountID == "" {
		return "", fmt.Errorf("announcement requires an account view")
	}
	var revision string
	err := s.db.QueryRowContext(ctx, `SELECT revision FROM account_announcements WHERE account_id=?`, s.accountID).Scan(&revision)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return revision, err
}

// AcknowledgeAnnouncement uses compare-and-swap so a delayed acknowledgement
// from an old server/session cannot overwrite a newer acknowledged revision.
func (s *Store) AcknowledgeAnnouncement(ctx context.Context, previous, revision string) error {
	if s.accountID == "" || revision == "" {
		return fmt.Errorf("announcement requires account and revision")
	}
	if previous == "" {
		_, err := s.db.ExecContext(ctx, `INSERT INTO account_announcements(account_id,revision) VALUES(?,?) ON CONFLICT(account_id) DO NOTHING`, s.accountID, revision)
		return err
	}
	_, err := s.db.ExecContext(ctx, `UPDATE account_announcements SET revision=? WHERE account_id=? AND revision=?`, revision, s.accountID, previous)
	return err
}
