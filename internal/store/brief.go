package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// BriefHistory is a single optional citation, never a second feed, a generated
// summary, an event resolver rationale or a private memory projection.
type BriefHistory struct {
	EvidenceKey  string         `json:"evidenceKey"`
	EventID      string         `json:"eventId"`
	Relation     string         `json:"relation"`
	Corrected    bool           `json:"corrected"`
	CorrectionID string         `json:"correctionId,omitempty"`
	Kind         string         `json:"kind,omitempty"`
	Prior        *BriefCitation `json:"prior,omitempty"`
	ValidForMS   int64          `json:"validForMs,omitempty"`
}

type BriefCitation struct {
	Source      domain.Source `json:"source"`
	Author      string        `json:"author"`
	Text        string        `json:"text"`
	PublishedAt *string       `json:"publishedAt,omitempty"`
	CreatedAt   string        `json:"createdAt"`
}

type briefPost struct {
	BriefHistory
	BriefCitation
	confidence float64
	partial    bool
}

// The same evidence order as Timeline. Limit the expensive observation lookup
// to one visible post by primary key. All reads for one citation share a snapshot.
func readBriefPost(ctx context.Context, tx *sql.Tx, id, cutoff string) (briefPost, error) {
	var p briefPost
	var raw string
	err := tx.QueryRowContext(ctx, `
    SELECT source,evidence_key,created_at,COALESCE(
      (SELECT evidence_json FROM timeline_evidence_overrides WHERE timeline_id=timeline_items.id),
      (SELECT b.value FROM observations o,
         json_each(CASE WHEN json_valid(o.observation_json) THEN o.observation_json END,'$.snapshots') sn,
         json_each(sn.value,'$.blocks') b
       WHERE o.run_id=timeline_items.run_id AND json_extract(b.value,'$.evidenceKey')=timeline_items.evidence_key
       ORDER BY o.created_at,o.rowid,sn.key,b.key LIMIT 1),
      evidence_snapshot_json,'')
    FROM timeline_items WHERE id=? AND created_at>=? AND `+visibleTimelineSQL, id, cutoff).
		Scan(&p.Source, &p.EvidenceKey, &p.CreatedAt, &raw)
	if err != nil {
		return p, err
	}
	var block domain.Block
	if json.Unmarshal([]byte(raw), &block) != nil || block.EvidenceKey != p.EvidenceKey ||
		p.EvidenceKey == "" || domain.TimelineAd(p.Source, block) {
		return p, sql.ErrNoRows
	}
	p.Author, p.Text, p.PublishedAt = strings.TrimSpace(block.Author), strings.TrimSpace(block.Text), block.PublishedAt
	for _, meta := range []map[string]any{block.Presentation, block.CaptureQuality} {
		status, _ := meta["textCompleteness"].(string)
		switch status {
		case "", "expanded", "no_collapse_observed", "complete":
		default:
			p.partial = true
		}
	}
	verdict, _ := block.CaptureQuality["verdict"].(string)
	expansion, _ := block.Presentation["contentExpansion"].(string)
	p.partial = p.partial || incompleteBrief.MatchString(verdict+" "+expansion) ||
		strings.HasSuffix(p.Text, "…") || strings.HasSuffix(p.Text, "...")
	return p, nil
}

func (p *briefPost) readEvent(ctx context.Context, tx *sql.Tx, id string) error {
	return tx.QueryRowContext(ctx, `
        SELECT r.event_id,r.relation,r.confidence,r.corrected,
          COALESCE((SELECT c.id FROM semantic_event_corrections c WHERE c.report_id=r.id
                    AND c.undone_at IS NULL ORDER BY c.created_at DESC LIMIT 1),'')
        FROM semantic_event_reports r JOIN semantic_events e ON e.id=r.event_id
        JOIN timeline_items t ON t.id=r.timeline_id AND t.run_id=r.run_id
        WHERE r.timeline_id=? AND r.source=? AND r.evidence_key=?`, id, p.Source, p.EvidenceKey).
		Scan(&p.EventID, &p.Relation, &p.confidence, &p.Corrected, &p.CorrectionID)
}

var founderInvite = regexp.MustCompile(`(?i)\b(?:looking to meet|inviting|seeking|looking for)\b.{0,75}\bfounders?\b`)
var incompleteBrief = regexp.MustCompile(`(?i)partial|truncated|incomplete|failed|unavailable|timeout`)
var mentionsGrant = regexp.MustCompile(`(?i)\b(?:grants?|hibah)\b`)
var compactActor = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.-]{2,47}$`)
var grantLine = regexp.MustCompile(`(?im)^[~•*\- \t]*(?:up to |a )?[$€£][0-9][0-9,.]*[km]? (?:non-dilutive )?grant[.! \t]*\r?$`)

func (p briefPost) comparisonKind() string {
	if p.Text == "" || p.partial || (!p.Corrected && p.confidence <= 0) {
		return ""
	}
	switch p.Relation {
	case "contradiction", "new_consequence", "material_update":
		return "same_event"
	case "new_event":
		// Distinct offers require an explicit organizer in the invitation
		// and a literal application target in the other author's grant post.
		if !p.Corrected && compactActor.MatchString(p.Author) && founderInvite.MatchString(p.Text) &&
			!mentionsGrant.MatchString(p.Text) && regexp.MustCompile(`(?i)(^|[^\pL\pN_.-])`+regexp.QuoteMeta(p.Author)+`($|[^\pL\pN_.-])`).MatchString(p.Text) {
			return "separate_offer"
		}
	}
	return ""
}

func (p briefPost) priorIDs(ctx context.Context, tx *sql.Tx, kind, cutoff string) ([]string, error) {
	// First bound the index walk, then inspect aliases. A common topic or
	// author alone cannot establish either a shared event or a separate offer.
	const related = `SELECT r.timeline_id FROM semantic_event_reports r
        WHERE r.event_id=? AND r.created_at>=? AND r.created_at<? AND r.corrected=0
        AND r.confidence>0 AND r.relation IN ('new_event','material_update','new_consequence','contradiction')
        ORDER BY r.created_at DESC LIMIT 3`
	const offers = `WITH recent AS MATERIALIZED (
        SELECT id,aliases_json FROM semantic_events WHERE last_seen_at>=? AND last_seen_at<?
        ORDER BY last_seen_at DESC LIMIT 256
    )
    SELECT r.timeline_id FROM recent e JOIN semantic_event_reports r ON r.event_id=e.id
    WHERE e.id<>? AND r.corrected=0 AND r.confidence>0 AND r.relation='new_event'
      AND EXISTS(SELECT 1 FROM json_each(e.aliases_json) WHERE value=? COLLATE NOCASE)
    ORDER BY r.created_at DESC LIMIT 3`
	var rows *sql.Rows
	var err error
	if kind == "same_event" {
		rows, err = tx.QueryContext(ctx, related, p.EventID, cutoff, p.CreatedAt)
	} else {
		rows, err = tx.QueryContext(ctx, offers, cutoff, p.CreatedAt, p.EventID, p.Author)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (p briefPost) cite(prior briefPost, kind string) *BriefCitation {
	if prior.Corrected || prior.partial || prior.Author == "" || prior.Text == "" || prior.EvidenceKey == p.EvidenceKey ||
		prior.CreatedAt >= p.CreatedAt || prior.confidence <= 0 {
		return nil
	}
	if p.PublishedAt != nil && prior.PublishedAt != nil {
		current, err1 := time.Parse(time.RFC3339Nano, *p.PublishedAt)
		older, err2 := time.Parse(time.RFC3339Nano, *prior.PublishedAt)
		if err1 != nil || err2 != nil || !older.Before(current) {
			return nil
		}
	}
	citation := prior.BriefCitation
	if kind == "separate_offer" {
		if prior.EventID == p.EventID || strings.EqualFold(prior.Author, p.Author) {
			return nil
		}
		target := regexp.MustCompile(`(?i)^apply to ` + regexp.QuoteMeta(p.Author) + `(?:\s+and get)?[:.!]?\s*$`)
		intro, _, _ := strings.Cut(prior.Text, "\n")
		match := grantLine.FindStringIndex(prior.Text)
		if !target.MatchString(intro) || match == nil || match[0] < len(intro) || strings.TrimSpace(prior.Text[len(intro):match[0]]) != "" {
			return nil
		}
		citation.Text = strings.TrimSpace(prior.Text[:match[1]])
	} else {
		if prior.EventID != p.EventID {
			return nil
		}
		citation.Text, _, _ = strings.Cut(prior.Text, "\n\n")
	}
	// Refuse a fragment instead of clipping a condition or qualification.
	if len([]rune(citation.Text)) > 320 || strings.HasSuffix(citation.Text, "…") ||
		strings.HasSuffix(citation.Text, "...") || strings.HasSuffix(citation.Text, ":") {
		return nil
	}
	return &citation
}

func (s *Store) BriefHistory(ctx context.Context, id string) (BriefHistory, error) {
	settings, err := s.GetSettings(ctx)
	if err != nil {
		return BriefHistory{}, err
	}
	if settings.SemanticEventMode == "show_all" {
		return BriefHistory{}, sql.ErrNoRows
	}
	cutoff := s.Now().UTC().AddDate(0, 0, -settings.KnowledgeRetentionDays).Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return BriefHistory{}, err
	}
	defer tx.Rollback()
	p, err := readBriefPost(ctx, tx, id, cutoff)
	if err != nil {
		return BriefHistory{}, err
	}
	if err = p.readEvent(ctx, tx, id); err != nil {
		return BriefHistory{}, err
	}
	kind := p.comparisonKind()
	if kind == "" {
		return p.BriefHistory, nil
	}
	ids, err := p.priorIDs(ctx, tx, kind, cutoff)
	if err != nil {
		return BriefHistory{}, err
	}
	for _, earlier := range ids {
		prior, err := readBriefPost(ctx, tx, earlier, cutoff)
		if err == nil {
			err = prior.readEvent(ctx, tx, earlier)
		}
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return BriefHistory{}, err
		}
		if citation := p.cite(prior, kind); citation != nil {
			created, parseErr := time.Parse(time.RFC3339Nano, prior.CreatedAt)
			if parseErr != nil {
				continue
			}
			ttl := min(5*time.Minute, created.AddDate(0, 0, settings.KnowledgeRetentionDays).Sub(s.Now()))
			if ttl < time.Millisecond {
				continue
			}
			p.ValidForMS = ttl.Milliseconds()
			p.Kind, p.Prior = kind, citation
			break
		}
	}
	return p.BriefHistory, nil
}

// BriefTopicNames is a one-post display projection. Only exact, active
// membership qualifies. No tag search, suggestions, saved text or learning.
func (s *Store) BriefTopicNames(ctx context.Context, id string) ([]string, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	p, err := readBriefPost(ctx, tx, id, "")
	if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT t.name FROM memory_identity_aliases a
      JOIN memory_items m ON m.id=a.memory_item_id AND m.lifecycle_state='active' AND m.source=a.source
      JOIN living_topic_memberships link ON link.memory_item_id=m.id
      JOIN living_topics t ON t.id=link.topic_id
      WHERE a.source=? AND a.alias_kind='canonical_evidence_key' AND a.alias_value=?
      ORDER BY link.added_at DESC,t.id LIMIT 3`, p.Source, p.EvidenceKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}
