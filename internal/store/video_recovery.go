package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/abangkis/AkuSidecar/internal/domain"
)

func videoGeneration(m map[string]any) int64 {
	n, err := strconv.ParseInt(fmt.Sprint(m["videoGeneration"]), 10, 53)
	if err != nil || n < 1 {
		return 1
	}
	return n
}

func videoStream(source domain.Source, m map[string]any) string {
	b := domain.Block{Media: []map[string]any{m}}
	if source == domain.SourceX && hasInlineXHLSPlayback(b) {
		return stringValue(m, "playbackUrl")
	}
	return inlinePlaybackURL(b, source, "")
}

func expiredVideo(source domain.Source, stream string) bool {
	if source != domain.SourceInstagram {
		return false
	}
	u, err := url.Parse(stream)
	if err != nil {
		return false
	}
	values := u.Query()["oe"]
	if len(values) != 1 || len(values[0]) != 8 {
		return false
	}
	expiry, err := strconv.ParseUint(values[0], 16, 32)
	return err == nil && expiry > 0 && int64(expiry) <= time.Now().Unix()
}

type videoSlot struct {
	owner          domain.Block
	role, strength string
	index          int
	variants       []int
}

// Rebuild the public identity from the current override. Never use client
// positions, owner URLs, or identity maps supplied in a capture.
func storedVideoSlot(id string, source domain.Source, b domain.Block, target domain.VideoTarget) (videoSlot, bool) {
	var slot videoSlot
	if target.AssetRef == "" || target.Generation < 1 {
		return slot, false
	}
	projected := b
	projectVideoIdentity(&domain.TimelineItem{ID: id, Source: source, Evidence: &projected})
	found := false
	for _, role := range []string{"primary", "quote"} {
		owner, media := b, projected.Media
		if role == "quote" {
			owner = domain.Block{Permalink: stringValue(b.QuotedPost, "permalink"), PlatformID: stringValue(b.QuotedPost, "platformId"), Media: timelineQuoteMedia(b.QuotedPost["media"])}
			media = timelineQuoteMedia(projected.QuotedPost["media"])
		}
		for i, m := range media {
			identity, _ := m["videoIdentity"].(map[string]any)
			if identity["assetRef"] != target.AssetRef {
				continue
			}
			if identity["generation"] != target.Generation {
				return slot, false
			}
			slot.variants = append(slot.variants, i)
			candidate := stringValue(identity, "candidateRef")
			alternate, _ := identity["alternative"].(map[string]any)
			if candidate != target.CandidateRef && (target.CandidateRef == "" || stringValue(alternate, "candidateRef") != target.CandidateRef) {
				if target.CandidateRef == "" {
					return slot, false
				}
				continue
			}
			if !found {
				slot.owner, slot.role, slot.strength, slot.index = owner, role, stringValue(identity, "strength"), i
			}
			found = true
		}
	}
	return slot, found
}

func payloadVideoTarget(payload map[string]any) (domain.VideoTarget, bool) {
	var target domain.VideoTarget
	raw, ok := payload["videoTarget"]
	if !ok {
		return target, false
	}
	data, err := json.Marshal(raw)
	if err != nil || json.Unmarshal(data, &target) != nil {
		return domain.VideoTarget{}, true
	}
	return target, true
}

func siblingStream(block domain.Block, index int, stream string) bool {
	for i, m := range block.Media {
		if i != index && videoStream(domain.SourceInstagram, m) == stream {
			return true
		}
	}
	return false
}

func replacementStream(job domain.MediaRecapture, target domain.VideoTarget, slot videoSlot, observation domain.Observation) (string, string, string) {
	source := job.Source
	item := domain.TimelineItem{ID: job.TimelineID, Source: source}
	owner := videoOwner(source, slot.owner)
	reason := "capture_empty"
	best, master := "", ""
	matched := false
	previous := map[string]bool{}
	for _, i := range slot.variants {
		previous[videoStream(source, slot.owner.Media[i])] = true
		if source == domain.SourceX {
			previous[xAlternateMaster(slot.owner.Media[i])] = true
		}
	}
	for _, snapshot := range observation.Snapshots {
		for _, b := range snapshot.Blocks {
			if reason == "capture_empty" {
				reason = "target_mismatch"
			}
			next := videoOwner(source, b)
			if next == "" {
				continue
			}
			if source == domain.SourceInstagram {
				if _, ok := instagramBindings(b, next); !ok && next == owner {
					return "", "", "ambiguous_asset"
				}
			}
			single := slot.strength == "single"
			if single {
				if next != owner || !sameNativeURL(slot.owner.Permalink, b.Permalink) || slot.owner.PlatformID != "" && b.PlatformID != "" && slot.owner.PlatformID != b.PlatformID {
					continue
				}
				if videoCount(b) != 1 || matched {
					return "", "", "ambiguous_asset"
				}
				if source == domain.SourceLinkedIn && !samePlaybackTarget(source, slot.owner, b) {
					return "", "", "asset_mismatch"
				}
			}
			projected := projectVideoMedia(item, slot.role, b, next)
			for i, m := range projected {
				identity, _ := m["videoIdentity"].(map[string]any)
				if identity == nil || !single && identity["assetRef"] != target.AssetRef {
					continue
				}
				matched = true
				stream := videoStream(source, b.Media[i])
				if source == domain.SourceX {
					if alt := xAlternateMaster(b.Media[i]); alt != "" && !previous[alt] {
						master = alt
					}
				}
				switch {
				case stream == "":
					reason = "invalid_stream"
				case source == domain.SourceInstagram && (siblingStream(slot.owner, slot.index, stream) || siblingStream(b, i, stream)):
					return "", "", "ambiguous_asset"
				case previous[stream]:
					reason = "unchanged"
				case expiredVideo(source, stream):
					reason = "expired"
				default:
					// Prefer progressive over HLS without taking another asset's URL.
					if best == "" || inlinePlaybackURL(domain.Block{Media: []map[string]any{b.Media[i]}}, source, "") != "" {
						best = stream
					}
				}
			}
			if next == owner && !matched {
				reason = "asset_mismatch"
			}
		}
	}
	if best != "" {
		return best, master, "replacement"
	}
	if master != "" {
		return master, "", "replacement"
	}
	return "", "", reason
}

func completeVideoTarget(ctx context.Context, tx *sql.Tx, job domain.MediaRecapture, observation domain.Observation) (domain.MediaRecapture, error) {
	b, err := timelineEvidenceFrom(ctx, tx, job.TimelineID, job.EvidenceKey)
	if err != nil {
		return domain.MediaRecapture{}, err
	}
	target, _ := payloadVideoTarget(job.Payload)
	slot, valid := storedVideoSlot(job.TimelineID, job.Source, b, target)
	stream, master, reason := "", "", "stale_target"
	var routeInfo map[string]any
	if valid {
		var rejection string
		if job.Source == domain.SourceInstagram {
			routeInfo, rejection = inspectInstagramRoutes(slot, observation)
		}
		if rejection != "" {
			reason = rejection
		} else if job.Source == domain.SourceLinkedIn && hasLinkedInEmbedEvidence(observation) {
			stream, reason = verifiedLinkedInEmbed(job, target, slot, observation), "target_mismatch"
			if stream != "" {
				reason = "replacement"
			}
		} else {
			stream, master, reason = replacementStream(job, target, slot, observation)
		}
	}
	now := domain.Now()
	job.Outcome = "unavailable"
	if stream != "" {
		target.Generation++
		for _, i := range slot.variants {
			slot.owner.Media[i]["videoGeneration"] = target.Generation
			delete(slot.owner.Media[i], "playbackAlternatives")
			// A refresh follows exhaustion of the old set. Keep its posters and
			// evidence, but do not give a failed progressive variant priority again.
			if i != slot.index {
				delete(slot.owner.Media[i], "playbackUrl")
				delete(slot.owner.Media[i], "playbackMode")
			}
		}
		m := slot.owner.Media[slot.index]
		m["kind"], m["playbackMode"], m["playbackUrl"] = "video", "inline", stream
		if master != "" && stream != master && !hasInlineXHLSPlayback(domain.Block{Media: []map[string]any{m}}) {
			m["playbackAlternatives"] = []string{master}
		}
		m["videoRecovery"] = map[string]any{"outcome": "recovered", "reason": mediaRecaptureReason(job.Payload)}
		job.Outcome = "recovered"
		raw, err := json.Marshal(b)
		if err != nil {
			return domain.MediaRecapture{}, err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO timeline_evidence_overrides(timeline_id,recapture_id,evidence_json,updated_at) VALUES(?,?,?,?) ON CONFLICT(timeline_id) DO UPDATE SET recapture_id=excluded.recapture_id,evidence_json=excluded.evidence_json,updated_at=excluded.updated_at`, job.TimelineID, job.ID, string(raw), now); err != nil {
			return domain.MediaRecapture{}, err
		}
	}
	resultInfo := map[string]any{"assetRef": target.AssetRef, "generation": target.Generation, "outcome": job.Outcome, "reason": reason}
	if routeInfo != nil {
		resultInfo["instagramRoute"] = routeInfo
	}
	job.Payload["assetResult"] = resultInfo
	payload, err := json.Marshal(job.Payload)
	if err != nil {
		return domain.MediaRecapture{}, err
	}
	result, err := json.Marshal(observation)
	if err != nil {
		return domain.MediaRecapture{}, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE media_recaptures SET status='completed',outcome=?,payload_json=?,result_json=?,completed_at=? WHERE id=? AND status='claimed'`, job.Outcome, string(payload), string(result), now, job.ID); err != nil {
		return domain.MediaRecapture{}, err
	}
	if err = tx.Commit(); err != nil {
		return domain.MediaRecapture{}, err
	}
	job.Status, job.CompletedAt = "completed", &now
	return job, nil
}
