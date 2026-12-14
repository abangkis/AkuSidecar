// Failed playback is user initiated. Keep its recovery intent while capture is
// busy, without starting parallel jobs or retaining entire Timeline payloads.
const instagramWindowMs = 10 * 60 * 1000;
const instagramAttemptLimit = 2;

export function createPlaybackRecoveryQueue({ isReady, resolveEntry, recover, maxEntries = 64, now = Date.now }) {
  const pending = new Map();
  const attempted = new Map();
  let draining = false;

  function enqueue(request) {
    if (!request?.id || !request.source || !request.playbackUrl) return false;
    if (pending.get(request.id)?.playbackUrl === request.playbackUrl) return false;
    const history = attempted.get(request.id) ?? [];
    if (request.source === "instagram") {
      const recent = history.filter(item => now() - item.at < instagramWindowMs);
      const same = recent.findLast(item => item.url === request.playbackUrl);
      // Only an explicit Retry can repeat a failed link. It still uses one slot.
      const duplicate = same && !(request.retry && same.failed);
      if (recent.length >= instagramAttemptLimit || duplicate) {
        const blocked = duplicate ? same : recent[0];
        request.onPhase?.("limited", Math.max(1, blocked.at + instagramWindowMs - now()));
        return false;
      }
    } else if (history.at(-1)?.url === request.playbackUrl) return false;
    if (!pending.has(request.id) && pending.size >= maxEntries) {
      request.onPhase?.("limited", 30_000);
      return false;
    }
    pending.get(request.id)?.onPhase?.("removed");
    pending.set(request.id, { id: request.id, source: request.source, playbackUrl: request.playbackUrl, onRecovered: request.onRecovered, onPhase: request.onPhase });
    request.onPhase?.("waiting");
    return true;
  }

  async function drain() {
    if (draining) return;
    draining = true;
    try {
      while (pending.size && isReady()) {
        const [id, request] = pending.entries().next().value;
        const entry = resolveEntry(request);
        pending.delete(id);
        // A refresh may already have replaced the failed URL or removed the post.
        if (!entry) {
          request.onPhase?.("removed");
          continue;
        }
        if (!attempted.has(id) && attempted.size >= maxEntries) attempted.delete(attempted.keys().next().value);
        // Count only dispatched jobs. A replacement can itself be stale.
        const previous = request.source === "instagram" ? (attempted.get(id) ?? []).slice(1 - instagramAttemptLimit) : [];
        attempted.delete(id);
        const attempt = { url: request.playbackUrl, at: now() };
        attempted.set(id, [...previous, attempt]);
        request.onPhase?.("refreshing");
        let refreshed;
        try {
          refreshed = await recover(entry);
        } finally {
          attempt.failed = refreshed !== true;
          if (attempt.failed) request.onPhase?.("failed");
        }
        if (refreshed === true && request.source === "instagram") {
          if (request.onRecovered?.(id, request.playbackUrl) === false) attempt.failed = true;
        }
      }
    } finally {
      draining = false;
    }
  }

  return { enqueue, drain };
}
