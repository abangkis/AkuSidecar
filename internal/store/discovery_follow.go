package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

var ErrDiscoveryConflict = errors.New("review the current topic again")

// Store an opaque request checksum and destination, never the original conversation.
func followDigest(req domain.TopicInvestigation) string {
	data, _ := json.Marshal(req)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func followReceipt(ctx context.Context, q memoryRowQueryer, req domain.TopicInvestigation) (string, error) {
	key := req.Follow.RequestID
	if len(key) != 36 || strings.ContainsAny(key, " \t\r\n") {
		return "", ErrTopicSelection
	}
	var value string
	err := q.QueryRowContext(ctx, "SELECT value FROM meta WHERE key=?", "topic.follow."+key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	digest, id, ok := strings.Cut(value, ":")
	if !ok || id == "" || digest != followDigest(req) {
		return "", ErrDiscoveryConflict
	}
	return id, nil
}

func (s *Store) followDestination(ctx context.Context, tx *sql.Tx, req domain.TopicInvestigation) (string, error) {
	f := req.Follow
	id, name := strings.TrimSpace(req.TopicID), req.Name
	if id != "" {
		err := tx.QueryRowContext(ctx, "SELECT name FROM living_topics WHERE id=? AND criteria_revision=? AND updated_at=?", id, f.ExpectedRevision, f.ExpectedUpdatedAt).Scan(&name)
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrDiscoveryConflict
		}
		if err != nil {
			return "", err
		}
	} else if f.ExpectedRevision != 0 || f.ExpectedUpdatedAt != "" {
		return "", ErrDiscoveryConflict
	}
	criteria, err := normalizeLivingTopicCriteria(domain.LivingTopicCriteriaInput{Name: name, Description: f.Description, IncludeCriteria: f.IncludeCriteria, ExcludeCriteria: f.ExcludeCriteria})
	if err != nil {
		return "", err
	}
	now := memoryNow(s)
	if id == "" {
		id = domain.NewID("topic")
		res, err := tx.ExecContext(ctx, `INSERT INTO living_topics(id,name,description,aliases_json,include_criteria,exclude_criteria,created_at,updated_at)
 SELECT ?,?,?,'[]',?,?,?,? WHERE NOT EXISTS(SELECT 1 FROM living_topics WHERE name=? COLLATE NOCASE)`, id, criteria.Name, criteria.Description, criteria.IncludeCriteria, criteria.ExcludeCriteria, now, now, criteria.Name)
		if err != nil {
			return "", err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return "", ErrDiscoveryConflict
		}
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE living_topics SET description=?,include_criteria=?,exclude_criteria=?,criteria_revision=criteria_revision+1,routing_status='pending',routing_last_error='',updated_at=? WHERE id=?`, criteria.Description, criteria.IncludeCriteria, criteria.ExcludeCriteria, now, id)
		if err != nil {
			return "", err
		}
	}
	if f.Notify {
		_, err = tx.ExecContext(ctx, "DELETE FROM meta WHERE key=?", "topic.mute."+id)
	} else {
		_, err = tx.ExecContext(ctx, "INSERT OR IGNORE INTO meta(key,value) VALUES(?,'1')", "topic.mute."+id)
	}
	if err != nil {
		return "", err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO meta(key,value) VALUES(?,?)", "topic.follow."+f.RequestID, followDigest(req)+":"+id)
	return id, err
}
