package store

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

// Evidence keys and native IDs are source-specific. Never infer a connection
// from the same author, an interaction counter or similar wording.
type contextIdentities map[string]bool

func identityKeys(source domain.Source, key, id, url string) []string {
	var keys []string
	if key != "" {
		keys = append(keys, string(source)+":e:"+key)
	}
	if native := domain.ReplyPostIdentity(source, id, url); native != "" {
		keys = append(keys, string(source)+":n:"+native)
	}
	if canonical, ok := domain.CanonicalSourceURL(source, url); ok {
		keys = append(keys, string(source)+":u:"+canonical)
	}
	return keys
}

func (set contextIdentities) add(source domain.Source, key, id, url string) {
	for _, k := range identityKeys(source, key, id, url) {
		set[k] = true
	}
}

func (set contextIdentities) contains(source domain.Source, key, id, url string) bool {
	for _, k := range identityKeys(source, key, id, url) {
		if set[k] {
			return true
		}
	}
	return false
}

func newContextIdentities(t domain.TimelineItem, direct []domain.DirectContext) contextIdentities {
	seen := contextIdentities{}
	seen.add(t.Source, t.EvidenceKey, "", t.Item.SourceURL)
	if b := t.Evidence; b != nil {
		seen.add(t.Source, b.EvidenceKey, b.PlatformID, b.Permalink)
		for _, r := range b.DirectContext {
			if r.Kind == "quotes" {
				seen.add(t.Source, "", r.Target.ID, r.Target.Permalink)
			}
		}
	}
	for _, r := range direct {
		if r.Target.Kind == "post" {
			seen.add(t.Source, "", r.Target.ID, r.Target.Permalink)
		}
	}
	return seen
}

func contextMemoryAllowed(m domain.MemoryItem, s domain.ContextSources) bool {
	if m.Saved || m.PermanentKeep {
		return m.Saved && s.Saved || m.PermanentKeep && s.Library
	}
	return s.History
}

func contextPostAllowed(ctx context.Context, tx *sql.Tx, key []byte, item domain.TimelineItem) (bool, error) {
	if item.Evidence == nil || (item.Evidence.EvidenceKey != "" && item.Evidence.EvidenceKey != item.EvidenceKey) || domain.TimelineAd(item.Source, *item.Evidence) {
		return false, nil
	}
	if len(key) == 0 {
		return true, nil
	}
	id := routineMoreMemoryInput(item).Identity
	forgotten, err := tombstonedMemoryID(ctx, tx, key, id)
	return forgotten == "" && err == nil, err
}

// Prefer publication order. Observation timestamps are explicitly labelled
// when publication dates are missing.
func contextDate(t domain.TimelineItem) (time.Time, bool) {
	if t.Evidence != nil && t.Evidence.PublishedAt != nil {
		if at, err := time.Parse(time.RFC3339Nano, *t.Evidence.PublishedAt); err == nil {
			return at, true
		}
	}
	at, _ := time.Parse(time.RFC3339Nano, t.CreatedAt)
	return at, false
}

func contextRelation(root, other domain.TimelineItem, eventRelation string) string {
	if root.Source == other.Source && other.Evidence != nil && other.Evidence.Presentation["directContextStatus"] != "ambiguous" {
		owner := timelineItemPostIdentity(root)
		var parent timelineReplyParent
		parent.observe(other.Source, timelineItemPostIdentity(other), other.Evidence.DirectContext)
		if owner != "" && !parent.ambiguous && parent.id == owner {
			return "reply"
		}
		for _, r := range other.Evidence.DirectContext {
			if owner != "" && r.Kind == "quotes" && domain.ValidateDirectContext(other.Source, []domain.DirectContext{r}) == nil &&
				domain.ReplyPostIdentity(other.Source, r.Target.ID, r.Target.Permalink) == owner {
				return "quote"
			}
		}
	}
	switch eventRelation {
	case "material_update", "new_consequence", "contradiction", "new_event":
		return eventRelation
	}
	return ""
}

// Use only already visible Timeline evidence. Bound the identity scan before
// inspecting relations and hydrate only the shortlisted rows.
func (s *Store) contextHistory(ctx context.Context, root domain.TimelineItem, limit int, seen contextIdentities, out *domain.ContentContextResult) error {
	settings, err := s.GetSettings(ctx)
	if err != nil {
		return err
	}
	cutoff := s.Now().UTC().AddDate(0, 0, -settings.KnowledgeRetentionDays)
	rootAt, rootPublished := contextDate(root)
	if rootAt.IsZero() {
		return nil
	}
	key, err := s.existingMemoryTombstoneKey(ctx)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var event briefPost
	event.Source, event.EvidenceKey = root.Source, root.EvidenceKey
	if settings.SemanticEventMode != "show_all" {
		if err = event.readEvent(ctx, tx, root.ID); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if event.Corrected || event.confidence <= 0 || event.CorrectionID != "" ||
			event.Relation == "duplicate_report" || event.Relation == "context_only" {
			event.EventID = ""
		}
	}
	native := timelineItemPostIdentity(root)
	if event.EventID == "" && native == "" {
		return nil
	}
	rows, err := tx.QueryContext(ctx, `WITH recent AS MATERIALIZED (
    SELECT id,source,evidence_key,run_id,created_at FROM timeline_items
    WHERE id<>? AND created_at>=? AND `+visibleTimelineSQL+`
    ORDER BY created_at DESC,id DESC LIMIT 300
 )
 SELECT t.id,COALESCE(r.relation,'') FROM recent t
 LEFT JOIN semantic_event_reports r ON r.timeline_id=t.id AND r.run_id=t.run_id
   AND r.source=t.source AND r.evidence_key=t.evidence_key AND r.event_id=? AND r.event_id<>''
   AND r.corrected=0 AND r.confidence>0
   AND NOT EXISTS (SELECT 1 FROM semantic_event_corrections c WHERE c.report_id=r.id AND c.undone_at IS NULL)
   AND r.relation IN ('new_event','material_update','new_consequence','contradiction')
 WHERE r.timeline_id IS NOT NULL OR (t.source=? AND ?<>'' AND EXISTS (
    SELECT 1 FROM timeline_items i
    LEFT JOIN timeline_evidence_overrides o ON o.timeline_id=i.id,
    json_each(COALESCE(o.evidence_json,NULLIF(i.evidence_snapshot_json,''),'{}'),'$.directContext') d
    WHERE i.id=t.id AND json_extract(d.value,'$.kind') IN ('quotes','replies_to')
    AND (instr(json_extract(d.value,'$.target.id'),?)>0 OR instr(json_extract(d.value,'$.target.permalink'),?)>0)
 ))
 ORDER BY t.created_at DESC,t.id LIMIT 24`, root.ID, cutoff.Format(time.RFC3339Nano), event.EventID, root.Source, native, native, native)
	if err != nil {
		return err
	}
	defer rows.Close()
	type hit struct{ id, relation string }
	var hits []hit
	for rows.Next() {
		var h hit
		if err := rows.Scan(&h.id, &h.relation); err != nil {
			return err
		}
		hits = append(hits, h)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	texts := map[string]bool{}
	normalize := func(t string) string { return strings.ToLower(strings.Join(strings.Fields(t), " ")) }
	if root.Evidence != nil {
		texts[normalize(root.Evidence.Text)] = true
	}
	for _, h := range hits {
		item, err := timelineItemForRetentionTx(ctx, tx, h.id, false)
		if errors.Is(err, ErrTimelineMemoryNotEligible) || errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		ok, err := contextPostAllowed(ctx, tx, key, item)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		b := item.Evidence
		if seen.contains(item.Source, item.EvidenceKey, b.PlatformID, b.Permalink) {
			continue
		}
		relation := contextRelation(root, item, h.relation)
		text := normalize(b.Text)
		if relation == "" || text == "" || texts[text] {
			continue
		}
		at, published := contextDate(item)
		if at.IsZero() || at.Equal(rootAt) {
			continue
		}
		later := at.After(rootAt)
		if (later && relation == "new_event") || (!later && (relation == "reply" || relation == "quote")) {
			continue
		}
		// A late capture of an undated event is not proof of a newer development.
		if later && (!published || !rootPublished) && relation != "reply" && relation != "quote" {
			continue
		}
		url, _ := domain.CanonicalSourceURL(item.Source, b.Permalink)
		c := domain.ContextCitation{Source: item.Source, Author: boundedDirectAuthor(b.Author), Text: boundedDirectText(b.Text), URL: url,
			At: at.UTC().Format(time.RFC3339Nano), Published: published, Relation: relation}
		if later {
			out.FollowUp = append(out.FollowUp, c)
		} else {
			out.Earlier = append(out.Earlier, c)
		}
		seen.add(item.Source, item.EvidenceKey, b.PlatformID, b.Permalink)
		texts[text] = true
	}
	order := func(items []domain.ContextCitation, recentFirst bool) []domain.ContextCitation {
		sort.SliceStable(items, func(i, j int) bool {
			a, _ := time.Parse(time.RFC3339Nano, items[i].At)
			b, _ := time.Parse(time.RFC3339Nano, items[j].At)
			if recentFirst {
				return a.After(b)
			}
			return a.Before(b)
		})
		return items[:min(limit, len(items))]
	}
	out.FollowUp = order(out.FollowUp, false)
	out.Earlier = order(out.Earlier, true)
	return nil
}
