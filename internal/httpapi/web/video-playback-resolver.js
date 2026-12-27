import { instagramExpiryHint } from "./instagram-playback-diagnostics.js";
import { timelineHlsPlayback } from "./timeline-hls-policies.js";
import { xProgressiveMatchesPoster } from "./x-hls-policy.js";

export function videoTarget(identity) {
  if (identity?.version !== 1 || identity.recoveryVersion !== 1 || !identity.assetRef
    || !Number.isSafeInteger(identity.generation) || identity.generation < 1) return null;
  const { assetRef, generation, candidateRef } = identity;
  return { assetRef, generation, ...(candidateRef ? { candidateRef } : {}) };
}

// The app may retry a rejected initial media load through a bounded local
// range. Pass only the current opaque slot references, never a CDN locator.
export function instagramRangeUrl(entry, media) {
  const id = media?.videoIdentity;
  const target = videoTarget(id);
  if (entry?.source !== "instagram" || !/^timeline_[a-f0-9]{32}$/.test(entry.id) ||
      !entry.evidence?.media?.includes(media) || media?.videoConflict || id?.rejection ||
      id?.role !== "primary" || id.strength !== "native" || media.playbackMode !== "inline" ||
      !/^va1_[a-f0-9]{32}$/.test(target?.assetRef) || !/^va1_[a-f0-9]{32}$/.test(target?.candidateRef)) return null;
  try {
    const u = new URL(media.playbackUrl);
    if (u.protocol !== "https:" || u.username || u.password || u.port || u.hash ||
        !/^instagram\.[a-z0-9][a-z0-9-]{0,62}\.fna\.fbcdn\.net$/.test(u.host) || !u.pathname.endsWith(".mp4") ||
        u.searchParams.get("_nc_ht") !== u.host || !u.searchParams.has("oh") ||
        !/^[0-9a-f]{8}$/i.test(u.searchParams.get("oe")) || instagramExpiryHint(u.href)) return null;
  } catch { return null; }
  return `/api/timeline/${entry.id}/instagram-video?${new URLSearchParams(target)}`;
}

// The server binds the optional master to this slot, role and generation.
// Never expand a raw capture field into another display tile.
export function videoCandidates(media) {
  const id = media?.videoIdentity;
  const alt = id?.alternative;
  if (!alt?.candidateRef || !id.candidateRef || id.strength !== "native" || !videoTarget(id) ||
      alt.candidateRef === id.candidateRef || media.videoConflict ||
      !timelineHlsPlayback({...media, playbackUrl:alt.playbackUrl}, "x")) return [media];
  return [media, {...media, playbackUrl: alt.playbackUrl,
    videoIdentity: {...id, candidateRef:alt.candidateRef, alternative:undefined}}];
}

export function currentVideoCandidate(media, target) {
  if (!target) return null;
  return media.flatMap(videoCandidates).find(item => {
    const id = videoTarget(item?.videoIdentity);
    return !item?.videoConflict && id?.assetRef === target.assetRef && id.generation === target.generation
      && id.candidateRef === target.candidateRef;
  }) ?? null;
}

// Keep alternatives only for the same provider-proven asset. Legacy records
// can play their own URL but cannot contribute a variant to another entry.
export function resolveVideo(value, values, source, safePlaybackUrl, now = Date.now()) {
  const binding = value.videoIdentity;
  if (value.videoConflict) return { target:null, stale:false, alternative:null, rejected:["ownership_conflict"] };
  const candidates = [], rejected = [];
  const seen = new Set();
  const pool = [value, ...(binding?.strength === "native" ? values : [])];
  for (const m of source === "x" ? pool.flatMap(videoCandidates) : pool) {
    if (!m) continue;
    const id = m.videoIdentity;
    if (m !== value && !(binding?.strength === "native" && binding.assetRef && binding.assetRef === id?.assetRef
      && binding.generation === id.generation && binding.role === id.role && id.strength === "native")) continue;
    if (m.videoConflict) { rejected.push("ownership_conflict"); continue; }
    if (m.playbackMode !== "inline") continue;
    const playbackUrl = safePlaybackUrl(m.playbackUrl, source);
    if (source === "x" && playbackUrl && !xProgressiveMatchesPoster(m, playbackUrl)) {
      rejected.push("ownership_conflict");
      continue;
    }
    const hlsPlaylist = playbackUrl ? null : timelineHlsPlayback(m, source);
    const url = playbackUrl || hlsPlaylist?.url;
    if (!url || (id?.recoveryVersion === 1 && !videoTarget(id)?.candidateRef)) {
      rejected.push("invalid_stream");
      continue;
    }
    if (seen.has(url)) continue;
    seen.add(url);
    const expired = source === "instagram" && instagramExpiryHint(url, now);
    if (expired) rejected.push("expired");
    candidates.push({ playbackUrl, hlsPlaylist, target: videoTarget(id), expired });
  }
  candidates.sort((a, b) => Number(a.expired) - Number(b.expired) || Number(!!a.hlsPlaylist) - Number(!!b.hlsPlaylist));
  const [first, alternative] = candidates;
  return { inlinePlaybackUrl: first?.playbackUrl, hlsPlaylist: first?.hlsPlaylist,
    target: first?.target ?? videoTarget(binding), stale: !!first?.expired,
    alternative: alternative && !alternative.expired ? alternative : null, rejected };
}
