package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/abangkis/AkuSidecar/internal/contentcontext"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

const (
	contentContextDefaultLimit = domain.ContentContextDefaultLimit
	contentContextMinLimit     = domain.ContentContextMinLimit
	contentContextMaxLimit     = domain.ContentContextMaxLimit
)

var ErrContentContextNotEligible = errors.New("Timeline item is not a final visible item")

var ErrContentContextFeedbackNotCurrent = errors.New("only the current content context feedback decision can be cleared")

var contentContextEngine = contentcontext.NewEngine()

// ContentContext reads one final Timeline item and searches only the local
// Timeline and Personal Memory. It intentionally has no write path, provider
// invocation, Bridge call, or Timeline/feedback side effect.
func (s *Store) ContentContext(ctx context.Context, timelineID string, limit int) (domain.ContentContextResult, error) {
	return s.ScopedContentContext(ctx, timelineID, limit, domain.AllContextSources())
}

func (s *Store) ScopedContentContext(ctx context.Context, timelineID string, limit int, sources domain.ContextSources) (domain.ContentContextResult, error) {
	if limit == 0 {
		limit = contentContextDefaultLimit
	}
	if limit < contentContextMinLimit || limit > contentContextMaxLimit {
		return domain.ContentContextResult{}, fmt.Errorf("content context limit must be between %d and %d", contentContextMinLimit, contentContextMaxLimit)
	}

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return domain.ContentContextResult{}, fmt.Errorf("begin content context read snapshot: %w", err)
	}
	defer tx.Rollback()

	timeline, err := timelineItemForRetentionTx(ctx, tx, strings.TrimSpace(timelineID), false)
	if err != nil {
		if errors.Is(err, ErrTimelineMemoryNotEligible) {
			return domain.ContentContextResult{}, ErrContentContextNotEligible
		}
		return domain.ContentContextResult{}, err
	}
	var visible int
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM timeline_items t
			JOIN sessions s ON s.id=t.session_id
			LEFT JOIN auto_update_batches b ON b.session_id=s.id
			WHERE t.id=?
			  AND s.status IN ('completed','partial')
			  AND s.completed_at IS NOT NULL
			  AND (b.state IS NULL OR b.state='visible')
		)`, strings.TrimSpace(timelineID)).Scan(&visible); err != nil {
		return domain.ContentContextResult{}, fmt.Errorf("check content context Timeline visibility: %w", err)
	}
	if visible == 0 {
		return domain.ContentContextResult{}, ErrContentContextNotEligible
	}

	query := contentContextEngine.Extract(timeline)
	if err := tx.Commit(); err != nil {
		return domain.ContentContextResult{}, fmt.Errorf("commit content context read snapshot: %w", err)
	}
	if timeline.Evidence != nil && domain.TimelineAd(timeline.Source, *timeline.Evidence) {
		return domain.ContentContextResult{}, ErrContentContextNotEligible
	}
	direct, err := s.directContext(ctx, timeline, sources)
	if err != nil {
		return domain.ContentContextResult{}, err
	}
	result := domain.ContentContextResult{DirectContext: direct, Matches: []domain.ContentContextMatch{}, TopicInsights: []domain.ContentContextTopicInsight{}}
	seen := newContextIdentities(timeline, direct)
	if sources.History {
		if err := s.contextHistory(ctx, timeline, limit, seen, &result); err != nil {
			return domain.ContentContextResult{}, err
		}
	}
	if len(query.Terms) == 0 && len(query.IdentityPhrases) == 0 {
		return result, nil
	}
	if sources.Topics {
		result.TopicInsights, err = s.livingTopicContentContextInsights(ctx, query, limit)
		if err != nil {
			return domain.ContentContextResult{}, err
		}
	}
	if !sources.History && !sources.Library && !sources.Saved {
		return result, nil
	}
	items, err := s.scopedMemoryContextCandidates(ctx, query, contentContextEngine.CandidatePool, &sources)
	if err != nil {
		return domain.ContentContextResult{}, err
	}
	candidates := make([]contentcontext.Candidate, 0, len(items))
	for _, candidate := range items {
		item := candidate.Item
		if sameTimelineMemoryIdentity(timeline, item) || seen.contains(item.Source, item.CanonicalEvidenceKey, item.CanonicalPlatformID, item.CanonicalPermalink) {
			continue
		}
		if !contextMemoryAllowed(item, sources) {
			continue
		}
		candidate.Item.Saved = item.Saved && sources.Saved
		candidate.Item.PermanentKeep = item.PermanentKeep && sources.Library

		candidates = append(candidates, candidate)
	}
	feedback, err := s.latestContentContextFeedbackStates(ctx, contentContextKey(timeline), candidates)
	if err != nil {
		return domain.ContentContextResult{}, err
	}
	var suppressed []contentcontext.Candidate
	for index := range candidates {
		if state, ok := feedback[candidates[index].Item.ID]; ok {
			if state.Verdict == domain.ContentContextFeedbackNotRelevant {
				suppressed = append(suppressed, candidates[index])
			}
			candidates[index].Feedback = state.Verdict
			candidates[index].FeedbackID = state.ID
		}
	}
	// Re-evaluate negative pairs without their verdict. Only still-admissible
	// matches receive an Undo handle, and never their hidden title or text.
	for _, m := range contentContextEngine.Match(query, suppressed, contentContextMaxLimit) {
		result.Dismissed = append(result.Dismissed, domain.ContextUndo{ID: feedback[m.Item.ID].ID, MemoryItemID: m.Item.ID})
	}
	for _, m := range contentContextEngine.MatchAll(query, candidates) {
		item := m.Item
		if seen.contains(item.Source, item.CanonicalEvidenceKey, item.CanonicalPlatformID, item.CanonicalPermalink) {
			continue
		}
		seen.add(item.Source, item.CanonicalEvidenceKey, item.CanonicalPlatformID, item.CanonicalPermalink)
		result.Matches = append(result.Matches, m)
		if len(result.Matches) == limit {
			break
		}
	}
	return result, nil
}

func (s *Store) livingTopicContentContextInsights(ctx context.Context, query contentcontext.Query, limit int) ([]domain.ContentContextTopicInsight, error) {
	return s.matchLivingTopicKnowledge(ctx, query, limit, true)
}

// SearchLivingTopicKnowledge uses the explicit Library search policy, separate
// from automatic Related Context admission. Only current, source-supported topic
// understanding is eligible; the read never invokes a provider or mutates
// membership, feedback, snapshots, or Personal Memory.
func (s *Store) SearchLivingTopicKnowledge(ctx context.Context, rawQuery string, limit int) ([]domain.ContentContextTopicInsight, error) {
	if limit < contentContextMinLimit || limit > contentContextMaxLimit {
		return nil, fmt.Errorf("Living Topic knowledge limit must be between %d and %d", contentContextMinLimit, contentContextMaxLimit)
	}
	runes := []rune(strings.TrimSpace(rawQuery))
	if len(runes) == 0 {
		return []domain.ContentContextTopicInsight{}, nil
	}
	if len(runes) > memoryLibraryMaxQuery {
		return nil, fmt.Errorf("%w: query cannot exceed %d characters", ErrMemoryLibraryQuery, memoryLibraryMaxQuery)
	}
	query := contentContextEngine.ExtractSearch(string(runes))
	if len(query.Terms) == 0 || len(query.Anchors) == 0 {
		return []domain.ContentContextTopicInsight{}, nil
	}
	return s.matchLivingTopicKnowledge(ctx, query, limit, false)
}

func (s *Store) matchLivingTopicKnowledge(ctx context.Context, query contentcontext.Query, limit int, requireIdentity bool) ([]domain.ContentContextTopicInsight, error) {
	topics, err := s.ListLivingTopics(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]domain.ContentContextTopicInsight)
	identityScores := make(map[string]int)
	candidates := make([]contentcontext.Candidate, 0, len(topics))
	for _, topic := range topics {
		snapshot := topic.LatestSnapshot
		if snapshot == nil || !snapshot.IsCurrent || snapshot.ActiveEvidenceCount < 1 {
			continue
		}
		identityScore := contentcontext.TopicIdentitySpecificity(query, topic.Name, topic.Aliases)
		if requireIdentity && identityScore == 0 {
			continue
		}
		claims := make([]domain.LivingTopicClaim, 0, 3)
		claimText := make([]string, 0, 3)
		for _, centrality := range []string{"central", "secondary"} {
			for _, claim := range snapshot.Claims {
				if !livingTopicKnowledgeClaimEligible(claim) || (centrality == "central" && claim.Centrality != "" && claim.Centrality != "central") || (centrality == "secondary" && claim.Centrality != "secondary") {
					continue
				}
				claims = append(claims, claim)
				claimText = append(claimText, claim.Text)
				if len(claims) == 3 {
					break
				}
			}
			if len(claims) == 3 {
				break
			}
		}
		if len(claims) == 0 {
			continue
		}
		byID[topic.ID] = domain.ContentContextTopicInsight{
			TopicID: topic.ID, TopicName: topic.Name, Overview: snapshot.Overview, Claims: claims,
			SnapshotVersion: snapshot.Version, UpdatedAt: snapshot.CreatedAt, EvidenceAsOf: snapshot.EvidenceAsOf,
			EvidenceCount: snapshot.ActiveEvidenceCount,
		}
		evidenceAsOf := strings.TrimSpace(snapshot.EvidenceAsOf)
		identityScores[topic.ID] = identityScore
		candidates = append(candidates, contentcontext.Candidate{Item: domain.MemoryItem{
			ID: topic.ID, Title: topic.Name, Summary: strings.Join(append([]string{snapshot.Overview, topic.Description}, claimText...), " "),
			Tags: topic.Aliases, Facets: []string{topic.Name}, LifecycleState: domain.MemoryStateActive, UpdatedAt: evidenceAsOf,
		}})
	}
	if len(candidates) == 0 {
		return []domain.ContentContextTopicInsight{}, nil
	}
	topicLimit := limit
	if topicLimit > 2 {
		topicLimit = 2
	}
	matches := contentContextEngine.MatchAll(query, candidates)
	maxIdentity := 0
	for _, match := range matches {
		if identityScores[match.Item.ID] > maxIdentity {
			maxIdentity = identityScores[match.Item.ID]
		}
	}
	result := make([]domain.ContentContextTopicInsight, 0, len(matches))
	for _, match := range matches {
		if maxIdentity >= 100 && identityScores[match.Item.ID] != maxIdentity {
			continue
		}
		insight := byID[match.Item.ID]
		insight.MatchReason = match.MatchReason
		result = append(result, insight)
		if len(result) == topicLimit {
			break
		}
	}
	return result, nil
}

// Current topic knowledge requires explicit temporal applicability. This also
// fails closed for legacy snapshots whose claims have no temporal metadata.
func livingTopicKnowledgeClaimEligible(claim domain.LivingTopicClaim) bool {
	return claim.Assessment == "supported" && claim.TemporalStatus == "current"
}

// AddContentContextFeedback records an explicit relationship decision only for
// a match the current engine can reproduce. The server derives rank, reason,
// context identity, and engine version; clients cannot author learning data.
func (s *Store) AddContentContextFeedback(ctx context.Context, timelineID string, input domain.ContentContextFeedbackInput) (domain.ContentContextFeedbackEvent, error) {
	return s.AddScopedContentContextFeedback(ctx, timelineID, input, domain.AllContextSources())
}

func (s *Store) AddScopedContentContextFeedback(ctx context.Context, timelineID string, input domain.ContentContextFeedbackInput, sources domain.ContextSources) (domain.ContentContextFeedbackEvent, error) {
	if err := input.Validate(); err != nil {
		return domain.ContentContextFeedbackEvent{}, err
	}
	timelineID = strings.TrimSpace(timelineID)
	input.MemoryItemID = strings.TrimSpace(input.MemoryItemID)
	result, err := s.ScopedContentContext(ctx, timelineID, contentContextMaxLimit, sources)
	if err != nil {
		return domain.ContentContextFeedbackEvent{}, err
	}
	resultRank := 0
	matchReason := ""
	for index, match := range result.Matches {
		if match.Item.ID == input.MemoryItemID {
			resultRank = index + 1
			matchReason = match.MatchReason
			break
		}
	}
	if resultRank == 0 {
		return domain.ContentContextFeedbackEvent{}, errors.New("feedback requires a currently surfaced related context match")
	}
	timeline, err := s.TimelineItem(ctx, timelineID)
	if err != nil {
		return domain.ContentContextFeedbackEvent{}, err
	}
	value := domain.ContentContextFeedbackEvent{
		ID:            domain.NewID("content_context_feedback"),
		TimelineID:    timeline.ID,
		ContextKey:    contentContextKey(timeline),
		MemoryItemID:  input.MemoryItemID,
		Verdict:       input.Verdict,
		EngineVersion: domain.ContentContextEngineVersion,
		ResultRank:    resultRank,
		MatchReason:   matchReason,
		CreatedAt:     domain.Now(),
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.ContentContextFeedbackEvent{}, err
	}
	defer tx.Rollback()
	var latest domain.ContentContextFeedbackEvent
	err = tx.QueryRowContext(ctx, `
		SELECT id,timeline_id,context_key,memory_item_id,verdict,engine_version,result_rank,match_reason,COALESCE(supersedes_id,''),created_at
		FROM content_context_feedback_events
		WHERE context_key=? AND memory_item_id=?
		ORDER BY rowid DESC LIMIT 1`, value.ContextKey, value.MemoryItemID).
		Scan(&latest.ID, &latest.TimelineID, &latest.ContextKey, &latest.MemoryItemID, &latest.Verdict,
			&latest.EngineVersion, &latest.ResultRank, &latest.MatchReason, &latest.SupersedesID, &latest.CreatedAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return domain.ContentContextFeedbackEvent{}, err
	}
	if err == nil && latest.Verdict == value.Verdict {
		if err := tx.Commit(); err != nil {
			return domain.ContentContextFeedbackEvent{}, err
		}
		return latest, nil
	}
	if err == nil {
		value.SupersedesID = latest.ID
	}
	var supersedes any
	if value.SupersedesID != "" {
		supersedes = value.SupersedesID
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO content_context_feedback_events(
		  id,timeline_id,context_key,memory_item_id,verdict,engine_version,result_rank,match_reason,supersedes_id,created_at
		) VALUES(?,?,?,?,?,?,?,?,?,?)`, value.ID, value.TimelineID, value.ContextKey, value.MemoryItemID,
		value.Verdict, value.EngineVersion, value.ResultRank, value.MatchReason, supersedes, value.CreatedAt); err != nil {
		return domain.ContentContextFeedbackEvent{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.ContentContextFeedbackEvent{}, err
	}
	return value, nil
}

func (s *Store) UndoContentContextFeedback(ctx context.Context, id string) (domain.ContentContextFeedbackEvent, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.ContentContextFeedbackEvent{}, err
	}
	defer tx.Rollback()
	var prior domain.ContentContextFeedbackEvent
	err = tx.QueryRowContext(ctx, `
		SELECT id,timeline_id,context_key,memory_item_id,verdict,engine_version,result_rank,match_reason,COALESCE(supersedes_id,''),created_at
		FROM content_context_feedback_events WHERE id=? AND verdict<>'clear'`, strings.TrimSpace(id)).
		Scan(&prior.ID, &prior.TimelineID, &prior.ContextKey, &prior.MemoryItemID, &prior.Verdict,
			&prior.EngineVersion, &prior.ResultRank, &prior.MatchReason, &prior.SupersedesID, &prior.CreatedAt)
	if err != nil {
		return domain.ContentContextFeedbackEvent{}, err
	}
	var latestID string
	if err := tx.QueryRowContext(ctx, `
		SELECT id FROM content_context_feedback_events
		WHERE context_key=? AND memory_item_id=?
		ORDER BY rowid DESC LIMIT 1`, prior.ContextKey, prior.MemoryItemID).Scan(&latestID); err != nil {
		return domain.ContentContextFeedbackEvent{}, err
	}
	if latestID != prior.ID {
		return domain.ContentContextFeedbackEvent{}, ErrContentContextFeedbackNotCurrent
	}
	var available bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM (`+discoverableMemory+`) mi WHERE mi.id=? AND `+panelMemorySQL+`)`, prior.MemoryItemID, true, true, true).Scan(&available)
	if err != nil {
		return domain.ContentContextFeedbackEvent{}, err
	}
	if !available {
		return domain.ContentContextFeedbackEvent{}, ErrContentContextFeedbackNotCurrent
	}
	value := prior
	value.ID = domain.NewID("content_context_feedback")
	value.Verdict = domain.ContentContextFeedbackClear
	value.SupersedesID = prior.ID
	value.CreatedAt = domain.Now()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO content_context_feedback_events(
		  id,timeline_id,context_key,memory_item_id,verdict,engine_version,result_rank,match_reason,supersedes_id,created_at
		) VALUES(?,?,?,?,?,?,?,?,?,?)`, value.ID, value.TimelineID, value.ContextKey, value.MemoryItemID,
		value.Verdict, value.EngineVersion, value.ResultRank, value.MatchReason, value.SupersedesID, value.CreatedAt); err != nil {
		return domain.ContentContextFeedbackEvent{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.ContentContextFeedbackEvent{}, err
	}
	return value, nil
}

func (s *Store) latestContentContextFeedbackStates(ctx context.Context, contextKey string, candidates []contentcontext.Candidate) (map[string]domain.ContentContextFeedbackState, error) {
	result := make(map[string]domain.ContentContextFeedbackState)
	if contextKey == "" || len(candidates) == 0 {
		return result, nil
	}
	placeholders := make([]string, 0, len(candidates))
	args := make([]any, 0, len(candidates)+1)
	args = append(args, contextKey)
	for _, candidate := range candidates {
		placeholders = append(placeholders, "?")
		args = append(args, candidate.Item.ID)
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT event.memory_item_id,event.id,event.verdict
		FROM content_context_feedback_events event
		JOIN (
		  SELECT memory_item_id,MAX(rowid) AS latest_rowid
		  FROM content_context_feedback_events
		  WHERE context_key=? AND memory_item_id IN (`+strings.Join(placeholders, ",")+`)
		  GROUP BY memory_item_id
		) latest ON latest.latest_rowid=event.rowid`, args...)
	if err != nil {
		return nil, fmt.Errorf("read content context feedback state: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var memoryID string
		var state domain.ContentContextFeedbackState
		if err := rows.Scan(&memoryID, &state.ID, &state.Verdict); err != nil {
			return nil, err
		}
		if state.Verdict.ValidDecision() {
			result[memoryID] = state
		}
	}
	return result, rows.Err()
}

func contentContextKey(timeline domain.TimelineItem) string {
	source := strings.TrimSpace(string(timeline.Source))
	evidenceKey := strings.TrimSpace(timeline.EvidenceKey)
	if evidenceKey == "" {
		evidenceKey = strings.TrimSpace(timeline.ID)
	}
	return source + "|" + evidenceKey
}

// Topic-only evidence is projected through a supported topic insight. Filter
// before ranking so inaccessible items cannot exhaust the candidate pool.
const panelMemorySQL = `(
 (? AND NOT EXISTS (SELECT 1 FROM memory_retention_claims c WHERE c.memory_item_id=mi.id)
    AND NOT EXISTS (SELECT 1 FROM living_topic_memberships t WHERE t.memory_item_id=mi.id))
 OR EXISTS (SELECT 1 FROM memory_retention_claims c WHERE c.memory_item_id=mi.id
      AND c.resolved_at IS NULL AND ((? AND c.claim_kind='saved') OR (? AND c.claim_kind='keep')))
)`

// searchMemoryContextCandidates uses the existing FTS5 index with a bounded
// OR query. It intentionally overfetches so the relevance engine can reject
// weak generic-token matches without filling the public result quota from the
// first BM25 rows.
func (s *Store) searchMemoryContextCandidates(ctx context.Context, query contentcontext.Query, limit int) ([]contentcontext.Candidate, error) {
	return s.scopedMemoryContextCandidates(ctx, query, limit, nil)
}

func (s *Store) scopedMemoryContextCandidates(ctx context.Context, query contentcontext.Query, limit int, sources *domain.ContextSources) ([]contentcontext.Candidate, error) {
	quoted := make([]string, 0, len(query.Terms)+len(query.IdentityPhrases))
	seen := make(map[string]bool)
	for _, term := range contentContextFTSFeatures(query) {
		normalized, err := memorySearchTerms(term)
		if err != nil || len(normalized) == 0 {
			continue
		}
		// FTS unicode61 splits model punctuation. Quote the entire normalized
		// sequence so version parts never become independent OR candidates.
		parts := make([]string, 0, len(normalized))
		for _, token := range normalized {
			parts = append(parts, strings.Trim(token, `"`))
		}
		phrase := `"` + strings.Join(parts, " ") + `"`
		if !seen[phrase] {
			seen[phrase] = true
			quoted = append(quoted, phrase)
		}
	}
	if len(quoted) == 0 {
		return []contentcontext.Candidate{}, nil
	}

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("begin content context FTS snapshot: %w", err)
	}
	defer tx.Rollback()
	rank := libraryBM25Expression()
	filter := ""
	args := []any{strings.Join(quoted, " OR ")}
	if sources != nil {
		filter = " AND " + panelMemorySQL
		args = append(args, sources.History, sources.Saved, sources.Library)
	}
	args = append(args, limit)
	rows, err := tx.QueryContext(ctx, `
		SELECT mi.id,`+rank+` AS score
		FROM memory_search_fts
		JOIN (`+discoverableMemory+`) mi ON mi.id=memory_search_fts.memory_item_id
		WHERE memory_search_fts MATCH ?`+filter+`
		ORDER BY `+rank+` ASC,mi.updated_at DESC,mi.id DESC
		LIMIT ?`, args...)
	if err != nil {
		return nil, fmt.Errorf("search local content context: %w", err)
	}
	defer rows.Close()
	items := make([]contentcontext.Candidate, 0, limit)
	for rows.Next() {
		var id string
		var bm25 float64
		if err := rows.Scan(&id, &bm25); err != nil {
			return nil, err
		}
		item, err := memoryItemByQueryer(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		if item.LifecycleState == domain.MemoryStateActive {
			items = append(items, contentcontext.Candidate{Item: item, BM25: bm25})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit content context FTS snapshot: %w", err)
	}
	return items, nil
}

// The FTS tokenizer retains letter/digit compounds while the relevance engine
// canonicalizes them. Generate a few whole-identity spellings for retrieval;
// final admission still compares the complete canonical identity and subject.
func contentContextFTSFeatures(query contentcontext.Query) []string {
	features := make([]string, 0, len(query.Terms)+len(query.IdentityPhrases))
	for _, term := range query.Terms {
		if query.Mode == contentcontext.QueryLibrarySearch {
			features = append(features, term)
		} else {
			// Expand only the engine's explicit feature equivalents. Do not
			// stem model identities or broaden deliberate Library searches.
			features = append(features, contentcontext.FeatureVariants(term)...)
		}
	}
	for index, identity := range query.IdentityPhrases {
		if index >= contentcontext.MaxIdentityPhrases {
			break
		}
		parts := strings.Fields(identity)
		features = append(features, identity)
		if len(parts) < 2 {
			continue
		}
		features = append(features, strings.Join(parts, ""))
		for position, part := range parts {
			if position == 0 || len(part) == 0 || part[0] < '0' || part[0] > '9' {
				continue
			}
			joined := append([]string{}, parts[:position-1]...)
			joined = append(joined, parts[position-1]+part)
			joined = append(joined, parts[position+1:]...)
			features = append(features, strings.Join(joined, " "), strings.Join(parts[:position], " ")+" "+strings.Join(parts[position:], ""))
			break
		}
	}
	return features
}

func sameTimelineMemoryIdentity(timeline domain.TimelineItem, memory domain.MemoryItem) bool {
	if timeline.Source != memory.Source {
		return false
	}
	if evidenceKey := strings.TrimSpace(timeline.EvidenceKey); evidenceKey != "" && evidenceKey == strings.TrimSpace(memory.CanonicalEvidenceKey) {
		return true
	}
	if sourceURL := strings.TrimSpace(timeline.Item.SourceURL); sourceURL != "" && sourceURL == strings.TrimSpace(memory.CanonicalPermalink) {
		return true
	}
	if timeline.Evidence == nil {
		return false
	}
	if permalink := strings.TrimSpace(timeline.Evidence.Permalink); permalink != "" && permalink == strings.TrimSpace(memory.CanonicalPermalink) {
		return true
	}
	if platformID := strings.TrimSpace(timeline.Evidence.PlatformID); platformID != "" && platformID == strings.TrimSpace(memory.CanonicalPlatformID) {
		return true
	}
	return false
}
