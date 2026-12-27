package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// InstagramVideoStream rebinds a byte request to the current Timeline evidence.
// The caller never supplies a media URL. Release the read transaction before I/O.
func (s *Store) InstagramVideoStream(ctx context.Context, id string, target domain.VideoTarget) (string, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	item, err := timelineItemForRetentionTx(ctx, tx, id, false)
	if err != nil {
		return "", err
	}
	if item.Source != domain.SourceInstagram || item.Evidence == nil || target.CandidateRef == "" {
		return "", sql.ErrNoRows
	}
	b := *item.Evidence
	owner := videoOwner(item.Source, b)
	if item.EvidenceKey == "" || item.EvidenceKey != b.EvidenceKey || b.PlatformID == "" ||
		!(strings.HasPrefix(owner, "instagram:p:") || strings.HasPrefix(owner, "instagram:reel:")) ||
		directPostIdentity(item.Source, item.Item.SourceURL) != owner {
		return "", sql.ErrNoRows
	}
	slot, ok := storedVideoSlot(id, item.Source, b, target)
	if !ok || slot.strength != "native" || slot.role != "primary" || len(slot.variants) != 1 {
		return "", sql.ErrNoRows
	}
	m := slot.owner.Media[slot.index]
	raw := videoStream(item.Source, m)
	if raw == "" || raw != stringValue(m, "playbackUrl") || m["videoConflict"] == true ||
		expiredVideo(item.Source, raw) || siblingStream(b, slot.index, raw) {
		return "", errors.New("Instagram video unavailable")
	}
	return raw, nil
}
