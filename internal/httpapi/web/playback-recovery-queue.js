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
      if (recent.length >= instagramAttemptLimit || recent.some(item => item.url === request.playbackUrl)) return false;
    } else if (history.at(-1)?.url === request.playbackUrl) return false;
    if (!pending.has(request.id) && pending.size >= maxEntries) return false;
    pending.set(request.id, { id: request.id, source: request.source, playbackUrl: request.playbackUrl, onRecovered: request.onRecovered });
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
        if (!entry) continue;
        if (!attempted.has(id) && attempted.size >= maxEntries) attempted.delete(attempted.keys().next().value);
        // Count only dispatched jobs. A replacement can itself be stale.
        const previous = request.source === "instagram" ? (attempted.get(id) ?? []).slice(1 - instagramAttemptLimit) : [];
        attempted.delete(id);
        attempted.set(id, [...previous, { url: request.playbackUrl, at: now() }]);
        const refreshed = await recover(entry);
        if (refreshed === true && request.source === "instagram") {
          request.onRecovered?.(id, request.playbackUrl);
        }
      }
    } finally {
      draining = false;
    }
  }

  return { enqueue, drain };
}
