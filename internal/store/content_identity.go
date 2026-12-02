package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/abangkis/AkuSidecar/internal/capture"
	"github.com/abangkis/AkuSidecar/internal/contentidentity"
	"github.com/abangkis/AkuSidecar/internal/domain"
)

const contentIdentityVersion = "content-identity-v1"
const contentIdentityBackfillKey = "content_identity_backfill_v1"

type contentIdentityAlias struct {
	canonicalEvidenceKey string
	nativeIdentity       contentidentity.Native
	metadata             contentidentity.Metadata
	firstSeenAt          string
	ambiguous            bool
}

type contentIdentitySummary struct {
	Version            string `json:"version"`
	NativePresent      int    `json:"nativePresent"`
	NativeMissing      int    `json:"nativeMissing"`
	AliasesReused      int    `json:"aliasesReused"`
	FallbacksPromoted  int    `json:"fallbacksPromoted"`
	NativeConflicts    int    `json:"nativeConflicts"`
	AmbiguousFallbacks int    `json:"ambiguousFallbacks"`
}

type identityBlockRef struct {
	snapshot int
	block    int
}

func (s *Store) resolveObservationContentIdentity(
	ctx context.Context,
	tx *sql.Tx,
	runID string,
	observation *domain.Observation,
	observedAt string,
) (contentIdentitySummary, error) {
	summary := contentIdentitySummary{Version: contentIdentityVersion}
	observation.Snapshots = capture.ReconcileSnapshots(observation.Source, observation.Snapshots)

	seenEvidence := map[string]bool{}
	groups := map[string][]identityBlockRef{}
	for snapshotIndex := range observation.Snapshots {
		for blockIndex := range observation.Snapshots[snapshotIndex].Blocks {
			block := &observation.Snapshots[snapshotIndex].Blocks[blockIndex]
			evidenceKey := strings.TrimSpace(block.EvidenceKey)
			if evidenceKey != "" && !seenEvidence[evidenceKey] {
				seenEvidence[evidenceKey] = true
				if contentidentity.NativeFromBlock(observation.Source, *block).Empty() {
					summary.NativeMissing++
				} else {
					summary.NativePresent++
				}
			}
			// Explicit saved relations also cover short captions; they do not rely
			// on the text-signature threshold used by heuristic fallback identity.
			if observation.Source == domain.SourceFacebook {
				key, err := savedPhotoParentKey(ctx, tx, *block)
				if err != nil {
					return contentIdentitySummary{}, err
				}
				if key != "" {
					if block.EvidenceKey != key {
						block.EvidenceKey = key
						summary.AliasesReused++
					}
					continue
				}
			}
			signature := capture.ContentSignature(observation.Source, *block)
			if signature == "" {
				continue
			}
			fingerprint := contentIdentityFingerprint(signature)
			groups[fingerprint] = append(groups[fingerprint], identityBlockRef{snapshot: snapshotIndex, block: blockIndex})
		}
	}

	for fingerprint, refs := range groups {
		currentIdentity := contentidentity.Native{}
		currentMetadata := contentidentity.Metadata{}
		currentIdentityAmbiguous := false
		currentMetadataAmbiguous := false
		currentFallbackPresent := false
		currentEvidenceKey := ""
		for _, ref := range refs {
			block := observation.Snapshots[ref.snapshot].Blocks[ref.block]
			if currentEvidenceKey == "" {
				currentEvidenceKey = strings.TrimSpace(block.EvidenceKey)
			}
			var metadataConflict bool
			currentMetadata, metadataConflict = contentidentity.MergeMetadata(
				currentMetadata,
				contentidentity.MetadataFromBlock(block),
			)
			currentMetadataAmbiguous = currentMetadataAmbiguous || metadataConflict
			blockIdentity := contentidentity.NativeFromBlock(observation.Source, block)
			if blockIdentity.Empty() {
				currentFallbackPresent = true
				continue
			}
			switch contentidentity.Compare(currentIdentity, blockIdentity) {
			case contentidentity.Conflict, contentidentity.Incomparable:
				currentIdentityAmbiguous = true
			default:
				currentIdentity = contentidentity.MergeNative(currentIdentity, blockIdentity)
			}
		}
		if currentEvidenceKey == "" {
			continue
		}
		if currentIdentityAmbiguous ||
			(currentMetadataAmbiguous && (currentFallbackPresent || currentIdentity.Empty())) {
			if currentIdentityAmbiguous {
				summary.NativeConflicts++
			} else {
				summary.AmbiguousFallbacks++
			}
			if err := markContentIdentityAmbiguous(ctx, tx, observation.Source, fingerprint, currentEvidenceKey, currentIdentity, currentMetadata, observedAt, runID); err != nil {
				return contentIdentitySummary{}, err
			}
			continue
		}

		alias, found, err := lookupContentIdentityAlias(ctx, tx, observation.Source, fingerprint)
		if err != nil {
			return contentIdentitySummary{}, err
		}
		if !found {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO content_identity_aliases(
				  source,identity_fingerprint,canonical_evidence_key,canonical_platform_id,
				  canonical_permalink,canonical_content_kind,canonical_published_at,
				  ambiguous,first_seen_at,last_seen_at,last_run_id,seen_count
				) VALUES(?,?,?,?,?,?,?,0,?,?,?,1)`,
				observation.Source, fingerprint, currentEvidenceKey,
				currentIdentity.PlatformID, currentIdentity.Permalink,
				currentMetadata.ContentKind, currentMetadata.PublishedAt,
				observedAt, observedAt, runID); err != nil {
				return contentIdentitySummary{}, err
			}
			continue
		}

		if alias.ambiguous {
			switch contentidentity.Compare(alias.nativeIdentity, currentIdentity) {
			case contentidentity.MissingIdentity:
				summary.AmbiguousFallbacks++
			case contentidentity.Conflict, contentidentity.Incomparable:
				summary.NativeConflicts++
			default:
				if rewriteIdentityEvidenceKeys(observation, refs, alias.canonicalEvidenceKey) {
					summary.AliasesReused++
				}
			}
			if err := touchContentIdentityAlias(ctx, tx, observation.Source, fingerprint, observedAt, runID); err != nil {
				return contentIdentitySummary{}, err
			}
			continue
		}

		relation := contentidentity.Compare(alias.nativeIdentity, currentIdentity)
		if relation == contentidentity.Conflict || relation == contentidentity.Incomparable {
			summary.NativeConflicts++
			if err := markContentIdentityAmbiguous(ctx, tx, observation.Source, fingerprint, currentEvidenceKey, contentidentity.MergeNative(alias.nativeIdentity, currentIdentity), currentMetadata, observedAt, runID); err != nil {
				return contentIdentitySummary{}, err
			}
			continue
		}
		if relation == contentidentity.MissingIdentity && !contentidentity.MetadataCompatible(alias.metadata, currentMetadata, alias.firstSeenAt, observedAt) {
			summary.AmbiguousFallbacks++
			if err := markContentIdentityAmbiguous(ctx, tx, observation.Source, fingerprint, alias.canonicalEvidenceKey, alias.nativeIdentity, alias.metadata, observedAt, runID); err != nil {
				return contentIdentitySummary{}, err
			}
			continue
		}
		if alias.nativeIdentity.Empty() && !currentIdentity.Empty() {
			summary.FallbacksPromoted++
		}
		alias.nativeIdentity = contentidentity.MergeNative(alias.nativeIdentity, currentIdentity)
		alias.metadata, _ = contentidentity.MergeMetadata(alias.metadata, currentMetadata)
		if rewriteIdentityEvidenceKeys(observation, refs, alias.canonicalEvidenceKey) {
			summary.AliasesReused++
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE content_identity_aliases
			SET canonical_platform_id=?,canonical_permalink=?,canonical_content_kind=?,
			    canonical_published_at=?,last_seen_at=?,last_run_id=?,seen_count=seen_count+1
			WHERE source=? AND identity_fingerprint=?`,
			alias.nativeIdentity.PlatformID, alias.nativeIdentity.Permalink,
			alias.metadata.ContentKind, alias.metadata.PublishedAt,
			observedAt, runID, observation.Source, fingerprint); err != nil {
			return contentIdentitySummary{}, err
		}
	}
	return summary, nil
}

func lookupContentIdentityAlias(
	ctx context.Context,
	tx *sql.Tx,
	source domain.Source,
	fingerprint string,
) (contentIdentityAlias, bool, error) {
	var alias contentIdentityAlias
	var ambiguous int
	err := tx.QueryRowContext(ctx, `
		SELECT canonical_evidence_key,canonical_platform_id,canonical_permalink,
		       canonical_content_kind,canonical_published_at,first_seen_at,ambiguous
		FROM content_identity_aliases
		WHERE source=? AND identity_fingerprint=?`, source, fingerprint).
		Scan(
			&alias.canonicalEvidenceKey,
			&alias.nativeIdentity.PlatformID,
			&alias.nativeIdentity.Permalink,
			&alias.metadata.ContentKind,
			&alias.metadata.PublishedAt,
			&alias.firstSeenAt,
			&ambiguous,
		)
	if err == sql.ErrNoRows {
		return contentIdentityAlias{}, false, nil
	}
	if err != nil {
		return contentIdentityAlias{}, false, err
	}
	alias.ambiguous = ambiguous != 0
	return alias, true, nil
}

func rewriteIdentityEvidenceKeys(observation *domain.Observation, refs []identityBlockRef, canonical string) bool {
	changed := false
	for _, ref := range refs {
		block := &observation.Snapshots[ref.snapshot].Blocks[ref.block]
		if block.EvidenceKey != canonical {
			block.EvidenceKey = canonical
			changed = true
		}
	}
	return changed
}

func markContentIdentityAmbiguous(
	ctx context.Context,
	tx *sql.Tx,
	source domain.Source,
	fingerprint, canonicalEvidenceKey string,
	nativeIdentity contentidentity.Native,
	metadata contentidentity.Metadata,
	observedAt, runID string,
) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO content_identity_aliases(
		  source,identity_fingerprint,canonical_evidence_key,canonical_platform_id,
		  canonical_permalink,canonical_content_kind,canonical_published_at,
		  ambiguous,first_seen_at,last_seen_at,last_run_id,seen_count
		) VALUES(?,?,?,?,?,?,?,1,?,?,?,1)
		ON CONFLICT(source,identity_fingerprint) DO UPDATE SET
		  ambiguous=1,last_seen_at=excluded.last_seen_at,last_run_id=excluded.last_run_id,
		  seen_count=content_identity_aliases.seen_count+1`,
		source, fingerprint, canonicalEvidenceKey, nativeIdentity.PlatformID, nativeIdentity.Permalink,
		metadata.ContentKind, metadata.PublishedAt,
		observedAt, observedAt, runID)
	return err
}

func touchContentIdentityAlias(
	ctx context.Context,
	tx *sql.Tx,
	source domain.Source,
	fingerprint, observedAt, runID string,
) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE content_identity_aliases
		SET last_seen_at=?,last_run_id=?,seen_count=seen_count+1
		WHERE source=? AND identity_fingerprint=?`,
		observedAt, runID, source, fingerprint)
	return err
}

func contentIdentityFingerprint(signature string) string {
	sum := sha256.Sum256([]byte(signature))
	return hex.EncodeToString(sum[:])
}

func (s *Store) backfillContentIdentityAliases(ctx context.Context) error {
	var completed string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key=?`, contentIdentityBackfillKey).Scan(&completed)
	if err == nil {
		return nil
	}
	if err != sql.ErrNoRows {
		return err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT o.run_id,o.observation_json,o.captured_at
		FROM observations o JOIN runs r ON r.id=o.run_id
		ORDER BY o.created_at,r.ordinal`)
	if err != nil {
		return err
	}
	type historicalObservation struct {
		runID       string
		observation domain.Observation
		capturedAt  string
	}
	values := []historicalObservation{}
	for rows.Next() {
		var value historicalObservation
		var raw string
		if err := rows.Scan(&value.runID, &raw, &value.capturedAt); err != nil {
			rows.Close()
			return err
		}
		if err := json.Unmarshal([]byte(raw), &value.observation); err != nil {
			rows.Close()
			return err
		}
		values = append(values, value)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for index := range values {
		if _, err := s.resolveObservationContentIdentity(
			ctx,
			tx,
			values[index].runID,
			&values[index].observation,
			values[index].capturedAt,
		); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO meta(key,value) VALUES(?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`,
		contentIdentityBackfillKey, contentIdentityVersion); err != nil {
		return err
	}
	return tx.Commit()
}
