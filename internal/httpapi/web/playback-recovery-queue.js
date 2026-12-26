// Failed playback is user initiated. Keep its recovery intent while capture is
// busy, without starting parallel jobs or retaining entire Timeline payloads.
const instagramWindowMs = 10 * 60 * 1000;
const instagramAttemptLimit = 2;

export function createPlaybackRecoveryQueue({ isReady, resolveEntry, recover, maxEntries = 64, now = Date.now }) {
  const pending = new Map();
  const attempted = new Map();
  let draining = false;
  let active;
  const keyFor = ({ id, target }) => target ? JSON.stringify([id, target.assetRef, target.generation]) : id;

  function enqueue(request) {
    if (!request?.id || !request.source || !request.playbackUrl) return false;
    const key = keyFor(request);
    if (request.target && (active === key || pending.has(key))) return false;
    if (pending.get(key)?.playbackUrl === request.playbackUrl) return false;
    const history = attempted.get(request.id) ?? [];
    if (request.source === "instagram") {
      const recent = history.filter(item => now() - item.at < instagramWindowMs);
      const same = recent.findLast(item => item.key === key && item.url === request.playbackUrl);
      // Only an explicit Retry can repeat a failed link. It still uses one slot.
      const duplicate = same && !(request.retry && same.failed);
      if (recent.length >= instagramAttemptLimit || duplicate) {
        const blocked = duplicate ? same : recent[0];
        request.onPhase?.("limited", Math.max(1, blocked.at + instagramWindowMs - now()));
        return false;
      }
    } else if (history.some(item => item.key === key && item.url === request.playbackUrl)) return false;
    if (!pending.has(key) && pending.size >= maxEntries) {
      request.onPhase?.("limited", 30_000);
      return false;
    }
    pending.get(key)?.onPhase?.("removed");
    pending.set(key, { id: request.id, target: request.target, source: request.source, playbackUrl: request.playbackUrl, onRecovered: request.onRecovered, onPhase: request.onPhase });
    request.onPhase?.("waiting");
    return true;
  }

  async function drain() {
    if (draining) return;
    draining = true;
    try {
      while (pending.size && isReady()) {
        const [key, request] = pending.entries().next().value;
        const id = request.id;
        const entry = resolveEntry(request);
        pending.delete(key);
        // A refresh may already have replaced the failed URL or removed the post.
        if (!entry) {
          request.onPhase?.("removed");
          continue;
        }
        const recent = (attempted.get(id) ?? []).filter(item => now() - item.at < instagramWindowMs);
        if (request.source === "instagram" && recent.length >= instagramAttemptLimit) {
          request.onPhase?.("limited", Math.max(1, recent[0].at + instagramWindowMs - now()));
          continue;
        }
        if (!attempted.has(id) && attempted.size >= maxEntries) attempted.delete(attempted.keys().next().value);
        // Count only dispatched jobs. A replacement can itself be stale.
        // Dispatching B must not re-enable the failed request for A.
        const history = attempted.get(id) ?? [];
        const previous = request.source === "instagram" ? history.slice(1 - instagramAttemptLimit)
          : history.filter(item => item.key !== key).slice(-19);
        attempted.delete(id);
        const attempt = { key, url: request.playbackUrl, at: now() };
        active = key;
        const dispatched = () => attempted.set(id, [...previous, attempt]);
        if (!request.target) dispatched();
        request.onPhase?.("refreshing");
        let refreshed;
        try {
          refreshed = await recover(entry, request.target, dispatched);
        } finally {
          active = undefined;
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
