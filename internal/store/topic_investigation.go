package store

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/abangkis/AkuSidecar/internal/domain"
	"github.com/abangkis/AkuSidecar/internal/personalmemory"
)

var ErrTopicSelection = errors.New("select available evidence and one destination topic")

type investigationItem struct {
	hit        domain.TopicHit
	normalized *personalmemory.NormalizedInput
}

// Search summaries, never raw observations or full copies. Each source has
// its own limit so a busy feed cannot crowd out explicit Memory results.
func (s *Store) SearchTopicEvidence(ctx context.Context, query string) ([]domain.TopicHit, error) {
	return s.Discover(ctx, domain.DiscoveryQuery{Queries: []string{query}, Sources: []string{"timeline", "memory", "candidate"}})
}

var startupContext = regexp.MustCompile(`(?i)\b(start-?ups?|founders?|builders?|entrepreneurs?|entrepreneurship|accelerators?|incubators?|pre-seed|perusahaan rintisan|pendiri|akselerator|inkubator|wirausaha)\b`)
var fundingContext = regexp.MustCompile(`(?i)\b(funding|grants?|equity-free|pendanaan|hibah)\b`)
var opportunityContext = regexp.MustCompile(`(?i)\b(apply|applications?|offers? (startup )?funding|offering|funding opportunit(?:y|ies)|equity-free|accelerators?|no.strings.attached|eligible founders?|investing up to|mendaftar|pendaftaran|menawarkan|peluang pendanaan)\b`)

// Discover merges searches before limiting each source. Explicit seeds are
// rehydrated from the store, never accepted as client-provided post text.
func (s *Store) Discover(ctx context.Context, q domain.DiscoveryQuery) ([]domain.TopicHit, error) {
	if len(q.Queries) > 3 || len(q.Sources) > 3 || len(q.Seeds) > 30 || len(q.Seeds) == 0 && (len(q.Queries) == 0 || len(q.Sources) == 0) {
		return nil, ErrTopicSelection
	}
	allowed := map[string]bool{}
	for _, kind := range q.Sources {
		if kind != "timeline" && kind != "candidate" && kind != "memory" {
			return nil, ErrTopicSelection
		}
		allowed[kind] = true
	}
	for _, ref := range q.Seeds {
		if ref.Kind != "timeline" {
			return nil, ErrTopicSelection
		}
	}
	var groups [][]string
	for _, query := range q.Queries {
		terms := strings.Fields(strings.ToLower(query))
		if len(terms) == 0 || len(terms) > 8 || utf8.RuneCountInString(query) > 200 {
			return nil, ErrTopicSelection
		}
		groups = append(groups, terms)
	}
	ads, err := s.timelineAdIDs(ctx)
	if err != nil {
		return nil, err
	}
	const summaryText = "coalesce(json_extract(item_json,'$.whatChanged'),'')||' '||coalesce(json_extract(item_json,'$.whyItMatters'),'')"
	const text = "lower(" + summaryText + "||' '||coalesce(json_extract(item_json,'$.author'),''))"
	const perSource = 12
	// Automatic searches check content without author metadata before applying
	// the source quota. Manual searches retain their original SQL limit.
	itemProjection, memoryProjection, scanLimit := "''", "''", perSource
	if q.StartupFunding {
		// Bound the shortlist even for a very common term in a long history.
		itemProjection, memoryProjection, scanLimit = summaryText, "title||' '||summary", 8*perSource
	}
	sources := []struct {
		kind, stmt, field, order string
		args                     []any
	}{
		{"timeline", "SELECT " + itemProjection + ",id,'' FROM timeline_items WHERE " + organicTimelineSQL, text, "created_at DESC,id", []any{ads}},
		{"memory", "SELECT " + memoryProjection + ",id,'' FROM memory_items WHERE id IN (SELECT id FROM (" + discoverableMemory + "))", "lower(title||' '||summary||' '||author)", "updated_at DESC,id", nil},
		{"candidate", "SELECT " + itemProjection + `,a.run_id,a.evidence_key FROM candidate_assessments a JOIN runs r ON r.id=a.run_id
 WHERE a.selected=0 AND r.status='completed' AND json_valid(a.item_json)
 AND NOT EXISTS(SELECT 1 FROM timeline_items t WHERE t.run_id=a.run_id AND t.evidence_key=a.evidence_key)`, text, "a.created_at DESC,a.run_id,a.evidence_key", nil},
	}
	refs := append([]domain.TopicEvidenceRef{}, q.Seeds...)
	for _, src := range sources {
		if !allowed[src.kind] || len(groups) == 0 {
			continue
		}
		var alternatives []string
		for _, terms := range groups {
			var predicates []string
			for _, term := range terms {
				predicates = append(predicates, "instr("+src.field+",?)>0")
				src.args = append(src.args, term)
			}
			alternatives = append(alternatives, "("+strings.Join(predicates, " AND ")+")")
		}
		src.stmt += " AND (" + strings.Join(alternatives, " OR ") + ")"
		src.args = append(src.args, scanLimit)
		rows, err := s.db.QueryContext(ctx, src.stmt+" ORDER BY "+src.order+" LIMIT ?", src.args...)
		if err != nil {
			return nil, err
		}
		start := len(refs)
		var background []domain.TopicEvidenceRef
		for len(refs)-start < perSource && rows.Next() {
			ref := domain.TopicEvidenceRef{Kind: src.kind}
			var key, summary string
			if err := rows.Scan(&summary, &ref.ID, &key); err != nil {
				rows.Close()
				return nil, err
			}
			if q.StartupFunding && (!startupContext.MatchString(summary) || !fundingContext.MatchString(summary)) {
				continue
			}
			if key != "" {
				ref.Candidate = candidateRef(ref.ID, key)
			}
			if q.StartupFunding && !opportunityContext.MatchString(summary) {
				if len(background) < perSource {
					background = append(background, ref)
				}
				continue
			}
			refs = append(refs, ref)
		}
		refs = append(refs, background[:min(len(background), perSource-(len(refs)-start))]...)
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	key, err := s.existingMemoryTombstoneKey(ctx)
	if err != nil {
		return nil, err
	}
	hits := []domain.TopicHit{}
	seen := map[string]int{}
	for _, ref := range refs {
		item, err := s.investigationEvidence(ctx, ref, ads)
		if errors.Is(err, ErrTopicSelection) || errors.Is(err, sql.ErrNoRows) || errors.Is(err, errReviewExpired) || errors.Is(err, ErrMemoryNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			return nil, err
		}
		id, err := item.available(ctx, tx, key)
		tx.Rollback()
		if errors.Is(err, ErrTopicSelection) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if id == "" {
			id = memoryIdentityDigest(key, item.normalized.Identity)
		}
		if idx, ok := seen[id]; ok {
			hits[idx].Library = hits[idx].Library || item.hit.Library
		} else {
			seen[id] = len(hits)
			hits = append(hits, item.hit)
		}
	}
	return hits, nil
}

func (s *Store) investigationEvidence(ctx context.Context, ref domain.TopicEvidenceRef, ads string) (investigationItem, error) {
	var result investigationItem
	result.hit.Ref = ref
	if ref.ID == "" || len(ref.ID) > 256 || len(ref.Candidate) > 128 {
		return result, ErrTopicSelection
	}
	var item domain.TimelineItem
	switch ref.Kind {
	case "memory":
		m, err := memoryItemByQueryer(ctx, s.db, ref.ID)
		if err != nil {
			return result, err
		}
		result.hit.Title, result.hit.Source, result.hit.Author = m.Title, m.Source, m.Author
		result.hit.URL, _ = domain.CanonicalSourceURL(m.Source, m.CanonicalPermalink)
		result.hit.PublishedAt, result.hit.Library = m.PublishedAt, m.PermanentKeep
		return result, nil
	case "timeline":
		var ok bool
		if err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM timeline_items WHERE id=? AND "+organicTimelineSQL+")", ref.ID, ads).Scan(&ok); err != nil {
			return result, err
		}
		if !ok {
			return result, ErrTopicSelection
		}
		t, err := s.TimelineItem(ctx, ref.ID)
		if err != nil {
			return result, err
		}
		item = t
	case "candidate":
		c, err := s.selectionCorrectionCandidate(ctx, ref.ID, ref.Candidate)
		if err != nil {
			return result, err
		}
		if c.OriginallySelected || c.Run.Status != "completed" || c.Item.Item.EvidenceKey != c.Item.EvidenceKey {
			return result, ErrTopicSelection
		}
		item = c.Item
		blocks, err := continuityBlocksForRun(ctx, s.db, item.Source, item.RunID)
		if err != nil {
			return result, err
		}
		if b, ok := blocks[item.EvidenceKey]; ok {
			item.Evidence = &b
		}
	default:
		return result, ErrTopicSelection
	}
	if item.Evidence != nil && domain.TimelineAd(item.Source, *item.Evidence) {
		return result, ErrTopicSelection
	}
	input := routineMoreMemoryInput(item)
	input.Reason = "living_topic_manual"
	input.Provenance = []domain.MemoryProvenance{{
		ProvenanceKind: "captured", Source: item.Source, CanonicalEvidenceKey: input.Identity.CanonicalEvidenceKey,
		SourceURL: input.Identity.CanonicalPermalink, Reason: input.Reason,
		CaptureContext: map[string]any{"surface": ref.Kind, "action": "manual_topic_evidence", "timelineId": item.ID, "sessionId": item.SessionID},
	}}
	n, err := s.normalizeMemoryInput("topic_member", input)
	if err != nil {
		return result, ErrTopicSelection
	}
	result.normalized = &n
	result.hit.Title, result.hit.Source, result.hit.Author = input.Title, item.Source, input.Author
	result.hit.URL, _ = domain.CanonicalSourceURL(item.Source, input.Identity.CanonicalPermalink)
	result.hit.PublishedAt = input.PublishedAt
	return result, nil
}

func (i investigationItem) available(ctx context.Context, tx *sql.Tx, key []byte) (string, error) {
	id := i.hit.Ref.ID
	if n := i.normalized; n != nil {
		forgotten, err := tombstonedMemoryID(ctx, tx, key, n.Identity)
		if err != nil {
			return "", err
		}
		if forgotten != "" {
			return "", ErrTopicSelection
		}
		id, err = resolveMemoryIdentity(ctx, tx, n.Identity)
		if err != nil {
			return "", err
		}
	}
	if id != "" {
		ok, err := memoryDiscoverable(ctx, tx, id)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", ErrTopicSelection
		}
	}
	return id, nil
}

func (s *Store) InvestigateTopic(ctx context.Context, req domain.TopicInvestigation) (string, error) {
	return s.applyInvestigation(ctx, req, nil)
}

// ApplyDiscovery distinguishes replay from a new write so background jobs run once.
func (s *Store) ApplyDiscovery(ctx context.Context, req domain.TopicInvestigation) (string, bool, error) {
	var replay bool
	id, err := s.applyInvestigation(ctx, req, &replay)
	return id, replay, err
}

func (s *Store) applyInvestigation(ctx context.Context, req domain.TopicInvestigation, replay *bool) (string, error) {
	id := strings.TrimSpace(req.TopicID)
	if (id == "") == (strings.TrimSpace(req.Name) == "") || len(req.Evidence) < 1 || len(req.Evidence) > LivingTopicMaxMembers {
		return "", ErrTopicSelection
	}
	if req.Follow != nil {
		if existing, err := followReceipt(ctx, s.db, req); err != nil || existing != "" {
			if replay != nil {
				*replay = existing != ""
			}
			return existing, err
		}
	}
	ads, err := s.timelineAdIDs(ctx)
	if err != nil {
		return "", err
	}
	key, err := s.memoryTombstoneKey(ctx)
	if err != nil {
		return "", err
	}
	items := make([]investigationItem, 0, len(req.Evidence))
	for _, ref := range req.Evidence {
		item, err := s.investigationEvidence(ctx, ref, ads)
		if err != nil {
			return "", err
		}
		items = append(items, item)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if req.Follow != nil {
		if existing, err := followReceipt(ctx, tx, req); err != nil || existing != "" {
			if replay != nil {
				*replay = existing != ""
			}
			return existing, err
		}
		id, err = s.followDestination(ctx, tx, req)
		if err != nil {
			return "", err
		}
	} else if id == "" {
		input, err := normalizeLivingTopicCriteria(domain.LivingTopicCriteriaInput{Name: req.Name})
		if err != nil {
			return "", err
		}
		id = domain.NewID("topic")
		now := memoryNow(s)
		if _, err := tx.ExecContext(ctx, `INSERT INTO living_topics(id,name,description,aliases_json,include_criteria,exclude_criteria,created_at,updated_at) VALUES(?,?,'','[]','','',?,?)`, id, input.Name, now, now); err != nil {
			return "", err
		}
	}
	for _, item := range items {
		mid, err := item.available(ctx, tx, key)
		if err != nil {
			return "", err
		}
		if mid == "" {
			mid, err = s.upsertMemoryRecallStubTx(ctx, tx, key, *item.normalized)
			if err != nil {
				return "", err
			}
		}
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM living_topic_memberships WHERE topic_id=? AND memory_item_id=?)", id, mid).Scan(&exists); err != nil {
			return "", err
		}
		if exists {
			continue
		}
		if err := s.addTopicMemberTx(ctx, tx, id, mid); err != nil {
			return "", err
		}
	}
	return id, tx.Commit()
}
