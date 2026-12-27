import { briefRevision, needsComparison } from "./brief-evidence.js";
import { node, provenance } from "./brief-view.js";

// Only the plain single-post presentation is reusable. Both optional projections
// are short-lived, revocable views. Never put them in application state, URLs,
// search queries or the saved summary.
export function mountBriefContext(host, entry, view, parts, helpers) {
  const { api, isOnTimeline } = helpers;
  if (!api || !entry.id || entry.id.startsWith("ad:") || !isOnTimeline(entry)) return () => {};
  const { evidence, personal, comparison, previous } = parts;
  const revision = briefRevision(entry);
  const path = "/api/timeline/" + encodeURIComponent(entry.id);
  const life = new AbortController();
  const { signal } = life;
  let history, permission, historyExpiry, topicExpiry;
  const current = request => !signal.aborted && !request.signal.aborted && host.isConnected &&
    !document.hidden && isOnTimeline(entry) && briefRevision(entry).every((value, i) => value === revision[i]);
  function clearHistory() {
    history?.abort();
    clearTimeout(historyExpiry);
    comparison.replaceChildren();
    previous.replaceChildren();
  }
  async function showEarlier() {
    if (!needsComparison(entry, view.kind) || document.hidden) return;
    clearHistory();
    const request = history = new AbortController();
    const started = performance.now();
    try {
      const result = await api(path + "/brief-history", { signal: request.signal });
      const event = entry.semanticEvent;
      const prior = result?.prior;
      const remaining = result?.validForMs - (performance.now() - started);
      if (!(remaining > 0)) return;
      if (!current(request) || !prior?.text || !prior.author || !prior.source ||
          result.evidenceKey !== entry.evidenceKey || result.eventId !== event.eventId ||
          result.relation !== event.relation || Boolean(result.corrected) !== Boolean(event.corrected) ||
          (result.correctionId || "") !== (event.correctionId || "")) return;
      const separate = result.kind === "separate_offer";
      if (!separate && result.kind !== "same_event") return;
      const origin = provenance(prior, helpers);
      const warning = node("p", "", separate ? "brief-warning" : "brief-note");
      warning.append(node("strong", separate ? "Separate offer. " : "Earlier report. "));
      if (separate) warning.append("The grant in " + prior.author + "’s post is not confirmed by this invitation.");
      else warning.append(prior.text);
      if (!separate) warning.append(node("small", origin));
      comparison.append(warning);
      previous.append(node("strong", (separate ? "Other post · " : "Earlier report · ") + origin), node("blockquote", prior.text));
      historyExpiry = setTimeout(clearHistory, Math.min(remaining, 5 * 60_000));
    } catch {
      // Reading the current evidence is independent of a retained comparison.
    }
  }
  const button = node("button", "", "brief-topic-toggle");
  button.type = "button";
  const result = node("p");
  result.setAttribute("role", "status");
  function revoke() {
    permission?.abort();
    permission = null;
    clearTimeout(topicExpiry);
    result.replaceChildren();
    button.textContent = "Show my Living Topic links for this post";
    button.setAttribute("aria-pressed", "false");
  }
  async function toggle() {
    if (permission) return revoke();
    if (!evidence.open || document.hidden) return;
    const request = permission = new AbortController();
    button.textContent = "Hide my Living Topic links";
    button.setAttribute("aria-pressed", "true");
    result.textContent = "Checking this post locally…";
    topicExpiry = setTimeout(revoke, 60_000);
    try {
      const response = await api(path + "/brief-topics?scope=this-post", { signal: request.signal });
      if (!current(request) || !evidence.open || permission !== request) return;
      const names = response?.topics;
      result.textContent = names?.length
        ? "Currently linked to " + names.join(" · ") + "."
        : "No current Living Topic links for this post.";
    } catch {
      if (current(request) && evidence.open) result.textContent = "Topic links are unavailable.";
    }
  }
  const reset = () => { revoke(); clearHistory(); };
  revoke();
  personal.replaceChildren(button, node("small", "Local only · visible for one minute or until closed"), result);
  button.addEventListener("click", toggle, { signal });
  evidence.addEventListener("toggle", () => { if (!evidence.open) revoke(); }, { signal });
  window.addEventListener("brief-context-changed", reset, { signal });
  window.addEventListener("blur", revoke, { signal });
  window.addEventListener("pagehide", reset, { signal });
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) reset();
    else if (host.getClientRects().length) void showEarlier();
  }, { signal });
  void showEarlier();
  return () => {
    life.abort();
    reset();
    personal.replaceChildren();
  };
}
