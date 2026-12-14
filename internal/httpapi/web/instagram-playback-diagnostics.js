// Page-local only. Never retain resource URLs, browser messages or post IDs.
const events = [];
let sequence = 0;

export function instagramPlaybackEvents(since = "", until = "") {
  return events.filter(row => (!since || row.at >= since) && (!until || row.at <= until))
    .map(row => ({ ...row }));
}

// The CDN's oe parameter is a hint, not proof of validity or an HTTP error.
export function instagramExpiryHint(url, now = Date.now()) {
  try {
    const values = new URL(url).searchParams.getAll("oe");
    if (values.length !== 1 || !/^[a-f0-9]{8}$/i.test(values[0])) return false;
    const seconds = Number.parseInt(values[0], 16);
    return seconds > 0 && seconds * 1000 <= now;
  } catch {
    return false;
  }
}

export function observeInstagramPlayback(video, recovery, { expired = false, automatic = false, onVerified } = {}) {
  const attempt = ++sequence;
  const started = performance.now();
  const afterRecovery = recovery?.reason === "playback_error" && recovery.outcome === "recovered";
  let progressed = false;
  let failed = false;
  function record(phase, rejection) {
    const row = {
      at: new Date().toISOString(), attempt, phase, afterRecovery, automatic, progressed,
      elapsedMs: Math.round(performance.now() - started),
      readyState: video.readyState, networkState: video.networkState,
    };
    if (afterRecovery) {
      row.recoveryPlayback = phase === "expired_hint" ? "expired_hint"
        : failed ? "failed" : progressed ? "verified" : "unverified";
    }
    if (rejection) row.rejection = ["NotAllowedError", "NotSupportedError", "AbortError"].includes(rejection)
      ? rejection : "other";
    if (phase === "error") {
      const code = video.error?.code;
      row.mediaError = ["aborted", "network", "decode", "source_not_supported"][code - 1] ?? "unknown";
    }
    if (phase !== "attempt" && phase !== "expired_hint") {
      // Cross-origin timing may be opaque. Never probe the CDN for a status.
      try {
        const resource = performance.getEntriesByName(video.currentSrc || video.src, "resource")
          .filter(r => r.startTime >= started && r.initiatorType === "video").at(-1);
        const status = resource?.responseStatus;
        if (Number.isInteger(status) && status >= 100 && status <= 599) row.httpStatus = status;
      } catch { /* Resource Timing is optional. */ }
    }
    events.push(row);
    if (events.length > 128) events.shift();
  }
  if (expired) {
    record("expired_hint");
    return;
  }
  record("attempt");
  video.addEventListener("playing", () => {
    if (!failed) record("playing");
  }, { once: true });
  video.addEventListener("timeupdate", () => {
    if (failed || progressed || video.isConnected === false || video.error || video.seeking || !(video.played?.length > 0)) return;
    if (video.played.end(0) <= video.played.start(0)) return;
    progressed = true;
    record("progress");
    if (afterRecovery) onVerified?.();
  });
  video.addEventListener("error", () => {
    failed = true;
    record("error");
  }, { once: true });
  return error => {
    if (!failed) record("play_rejected", error?.name || "other");
  };
}
