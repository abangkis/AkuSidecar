export const CONTENT_CONTEXT_DEFAULT_LIMIT = 3;
export const CONTENT_CONTEXT_MIN_LIMIT = 1;
export const CONTENT_CONTEXT_MAX_LIMIT = 5;
export const CONTENT_CONTEXT_RAIL_MIN_GUTTER = 280;
export const CONTENT_CONTEXT_RAIL_MAX_WIDTH = 420;
export const CONTENT_CONTEXT_TAB_DEFAULT_WIDTH = 42;
export const CONTENT_CONTEXT_READING_EXIT_RATIO = 0.2;
export const CONTENT_CONTEXT_TRIGGER_ENTRY_RATIO = 0.8;
export const CONTENT_CONTEXT_TRIGGER_HYSTERESIS = 16;
export const CONTENT_CONTEXT_TRIGGER_MIN_DRAWER_HEIGHT = 320;
export const CONTENT_CONTEXT_MIN_EXPAND_ROOM = 180;
export const CONTENT_CONTEXT_UP_SCROLL_MODE_CLOSE_OFFSCREEN = "close_offscreen";
export const CONTENT_CONTEXT_UP_SCROLL_MODE_PRESERVE = "preserve";
export const CONTENT_CONTEXT_UP_SCROLL_MODE_DEFAULT = CONTENT_CONTEXT_UP_SCROLL_MODE_CLOSE_OFFSCREEN;

const CONTENT_CONTEXT_RELATION_PROVENANCE = new Set(["observed_dom", "observed_response", "legacy_capture"]);

function isContentContextObject(value, expectedKind) {
  if (!value || typeof value !== "object" || Array.isArray(value) || value.kind !== expectedKind) return false;
  if (!["captured", "partial", "reference_only"].includes(value.availability)) return false;
  if (typeof value.text !== "undefined" && typeof value.text !== "string") return false;
  if (typeof value.hasMedia !== "undefined" && typeof value.hasMedia !== "boolean") return false;
  const hasText = Boolean(value.text?.trim());
  const hasMedia = value.hasMedia === true;
  if (value.availability === "captured" && !hasText && !hasMedia) return false;
  if (value.availability === "reference_only" && (hasText || hasMedia)) return false;
  return true;
}

function isKnownContentContextRelation(source, relation) {
  if (!relation || typeof relation !== "object" || Array.isArray(relation)) return false;
  if (!CONTENT_CONTEXT_RELATION_PROVENANCE.has(relation.provenance)) return false;
  if (relation.kind === "replies_to") {
    return ["linkedin", "instagram", "x", "facebook"].includes(source) && isContentContextObject(relation.target, "post") && !relation.parent;
  }
  if (source !== "linkedin" || !["feed_comment", "feed_reply"].includes(relation.kind)) return false;
  if (!isContentContextObject(relation.target, "comment")) return false;
  return relation.kind === "feed_reply"
    ? (!relation.parent || isContentContextObject(relation.parent, "comment"))
    : !relation.parent;
}

// Use only embedded evidence. Engagement counts and inline quotes are independent.
export function contentContextCue(source, relations) {
  const rows = (Array.isArray(relations) ? relations : []).filter(v => isKnownContentContextRelation(source, v));
  if (!rows.length) return null;
  const describe = v => {
    const reply = v.kind !== "feed_comment";
    const type = reply ? (v.kind === "feed_reply" ? "Reply to comment" : "Reply to post") : "Comment";
    const full = v.target.availability === "captured";
    const level = v.target.availability === "reference_only" ? "reference" : full ? "full" : "partial";
    const detail = level === "reference" ? (v.target.kind === "post" ? "post reference only" : "activity label only") :
      !v.target.text?.trim() ? "media only" : full ? "text captured" : "partial text";
    return { level, reply, label: type + " · " + detail };
  };
  const cues = rows.map(describe);
  const best = ["full", "partial", "reference"].map(key => cues.find(c => c.level === key)).find(Boolean);
  return { ...best, label: [...new Set(cues.map(c => c.label))].join(". ") };
}

export function contentContextKnownTypes({ source = "", directContext = [] } = {}) {
  const types = [];
  for (const relation of (Array.isArray(directContext) ? directContext.slice(0, 8) : [])) {
    if (!isKnownContentContextRelation(source, relation)) continue;
    const label = ({ replies_to: "Reply to post", feed_comment: "Comment", feed_reply: "Reply to comment" })[relation.kind];
    if (label && !types.includes(label)) types.push(label);
  }
  return types;
}

export function contentContextKnownTypesDescription(types = []) {
  const normalized = Array.isArray(types) ? types.map((value) => String(value || "").trim()).filter(Boolean) : [];
  if (!normalized.length) return "";
  return "Known conversation: " + normalized.map((value) => value.toLowerCase()).join(" and ") + ".";
}

export function contentContextRelationLabel(source, relation) {
  if (!relation || typeof relation !== "object") return "Conversation context";
  if (relation.kind === "replies_to") return "Reply to post";
  if (source === "linkedin" && relation.kind === "feed_comment") {
    const actor = typeof relation.actor === "string" ? relation.actor.trim() : "";
    return actor ? "Comment by " + actor : "Comment";
  }
  if (source === "linkedin" && relation.kind === "feed_reply") {
    const actor = typeof relation.actor === "string" ? relation.actor.trim() : "";
    const parentAuthor = typeof relation.parent?.author === "string" ? relation.parent.author.trim() : "";
    return actor && parentAuthor ? actor + " replied to " + parentAuthor : "Reply to comment";
  }
  return "Conversation context";
}

export function contentContextObjectCaptureLabel(object) {
  if (object?.availability === "partial") return "Partial capture";
  if (Boolean(typeof object?.text === "string" && object.text.trim()) || object?.hasMedia === true) return "Captured evidence";
  return "Content not captured";
}

export function contentContextObjectCaptureReason(object) {
  if (object?.kind !== "comment" || object.availability !== "reference_only") return "";
  return ({
    actor_identity_unresolved: "The account in the platform label could not be verified.",
    comments_not_observed: "No comment elements were observed in this capture.",
    comments_not_visible: "Comment elements were present, but none were visible in this capture.",
    matching_comments_not_observed: "No visible comments matched the account in the platform label.",
    comment_author_unresolved: "Some visible comment authors could not be verified; no matching account was established.",
    comment_body_not_observed: "The comment was identified, but its text was not observed.",
    comment_body_ambiguous: "Multiple separate text regions prevented a reliable comment capture.",
    comment_identity_ambiguous: "Conflicting observations of the same comment prevented a reliable capture.",
    comment_read_failed: "Comment elements could not be read reliably during this capture.",
  })[object.captureReason] || "The reason was not recorded in this capture.";
}
export function normalizeContentContextUpScrollMode(value) {
  return value === CONTENT_CONTEXT_UP_SCROLL_MODE_PRESERVE
    ? CONTENT_CONTEXT_UP_SCROLL_MODE_PRESERVE
    : CONTENT_CONTEXT_UP_SCROLL_MODE_DEFAULT;
}

export function contentContextReadingExitLine({ viewportHeight = 0 } = {}) {
  const height = Number(viewportHeight);
  if (!Number.isFinite(height) || height <= 0) return Number.NaN;
  return height * CONTENT_CONTEXT_READING_EXIT_RATIO;
}

export function contentContextPostPassedReadingExitLine({ postBottom = 0, viewportHeight = 0 } = {}) {
  const bottom = Number(postBottom);
  const line = contentContextReadingExitLine({ viewportHeight });
  if (!Number.isFinite(bottom) || !Number.isFinite(line)) return false;
  return bottom <= line;
}

export function contentContextPostPassedViewportBottom({ postTop = 0, viewportHeight = 0 } = {}) {
  const top = Number(postTop);
  const viewport = Number(viewportHeight);
  if (!Number.isFinite(top) || !Number.isFinite(viewport) || viewport <= 0) return false;
  return top >= viewport;
}

// Only one rendered post owns the viewport-scoped trigger at a time. Prefer
// the post crossing the reading line, then the next substantially visible
// post. A small hysteresis band keeps the trigger from flickering at a card
// boundary while the user makes fine scroll adjustments.
export function selectContentContextViewportID({
  candidates = [],
  viewportHeight = 0,
  previousID = "",
  hysteresis = CONTENT_CONTEXT_TRIGGER_HYSTERESIS,
} = {}) {
  const viewport = Number(viewportHeight);
  const tolerance = Math.max(0, Number(hysteresis) || 0);
  if (!Number.isFinite(viewport) || viewport <= 0 || !Array.isArray(candidates)) return "";
  const readingLine = contentContextReadingExitLine({ viewportHeight: viewport });
  const entryLine = Math.min(
    viewport * CONTENT_CONTEXT_TRIGGER_ENTRY_RATIO,
    viewport - CONTENT_CONTEXT_TRIGGER_MIN_DRAWER_HEIGHT,
  );
  const eligible = candidates
    .map((candidate, index) => ({
      id: String(candidate?.id || ""),
      top: Number(candidate?.top),
      bottom: Number(candidate?.bottom),
      eligible: candidate?.eligible !== false,
      index,
    }))
    .filter((candidate) => candidate.id
      && candidate.eligible
      && Number.isFinite(candidate.top)
      && Number.isFinite(candidate.bottom)
      && candidate.bottom > 0
      && candidate.top >= 0
      && candidate.top < viewport);
  const previous = eligible.find((candidate) => candidate.id === String(previousID || ""));
  if (previous
    && previous.top <= readingLine + tolerance
    && previous.bottom > readingLine) {
    return previous.id;
  }
  const crossing = eligible.find((candidate) => candidate.top <= readingLine && candidate.bottom > readingLine);
  if (crossing) return crossing.id;
  const upcoming = eligible
    .filter((candidate) => candidate.top > readingLine && candidate.top < entryLine)
    .sort((left, right) => left.top - right.top || left.index - right.index)[0];
  return upcoming?.id || "";
}

// Downward movement keeps the existing 20% reading exit rule. Upward movement
// has a separate offscreen rule and can be configured to preserve the active
// drawer state while its post is below the viewport.
export function contentContextShouldCloseOnScroll({
  previousScrollY = 0,
  scrollY = 0,
  postTop = 0,
  postBottom = 0,
  viewportHeight = 0,
  upScrollMode = CONTENT_CONTEXT_UP_SCROLL_MODE_DEFAULT,
} = {}) {
  const previous = Number(previousScrollY);
  const current = Number(scrollY);
  if (!Number.isFinite(previous) || !Number.isFinite(current)) return false;
  if (current > previous) {
    return contentContextPostPassedReadingExitLine({ postBottom, viewportHeight });
  }
  if (current < previous && normalizeContentContextUpScrollMode(upScrollMode) === CONTENT_CONTEXT_UP_SCROLL_MODE_CLOSE_OFFSCREEN) {
    return contentContextPostPassedViewportBottom({ postTop, viewportHeight });
  }
  return false;
}

export function backToTopBoundaryBottom({ lineY = 0, viewportHeight = 0, restBottom = 0 } = {}) {
  const line = Number(lineY);
  const viewport = Number(viewportHeight);
  const rest = Number(restBottom) || 0;
  if (!Number.isFinite(line) || !Number.isFinite(viewport)) return rest;
  return Math.max(rest, viewport - line);
}

export function contentContextTabFits({
  postRight = 0,
  boundaryLeft = 0,
  viewportWidth = 0,
  tabWidth = CONTENT_CONTEXT_TAB_DEFAULT_WIDTH,
  gap = 12,
  viewportPadding = 12,
} = {}) {
  const values = [postRight, boundaryLeft, viewportWidth, tabWidth, gap, viewportPadding]
    .map(Number);
  if (values.some((value) => !Number.isFinite(value))) return false;
  const [right, boundary, width, buttonWidth, spacing, padding] = values;
  const safeBoundary = Math.min(boundary, width - padding);
  return safeBoundary - right >= buttonWidth + spacing;
}

export function contentContextDrawerMode({ viewportWidth = 0, rightGutter = 0 } = {}) {
  const width = Number(viewportWidth) || 0;
  const gutter = Number(rightGutter) || 0;
  if (width <= 760) return "sheet";
  return gutter >= CONTENT_CONTEXT_RAIL_MIN_GUTTER ? "rail" : "overlay";
}

export function contentContextRailPlacement({
  postRight = 0,
  safeBoundary = 0,
  viewportWidth = 0,
  maxWidth = CONTENT_CONTEXT_RAIL_MAX_WIDTH,
} = {}) {
  const values = [postRight, safeBoundary, viewportWidth, maxWidth].map(Number);
  if (values.some((value) => !Number.isFinite(value))) return null;
  const [rightEdge, boundary, viewport, maximumWidth] = values;
  const availableWidth = Math.max(0, boundary - rightEdge);
  if (availableWidth < CONTENT_CONTEXT_RAIL_MIN_GUTTER) return null;
  const width = Math.min(Math.max(0, maximumWidth), availableWidth);
  return {
    width,
    right: Math.max(0, viewport - (rightEdge + width)),
  };
}

export function contentContextDrawerHeightLimits({
  postHeight = 0,
  viewportAvailable = 0,
  minimumHeight = 120,
  minimumExpandRoom = CONTENT_CONTEXT_MIN_EXPAND_ROOM,
} = {}) {
  const values = [postHeight, viewportAvailable, minimumHeight, minimumExpandRoom].map(Number);
  if (values.some((value) => !Number.isFinite(value))) return null;
  const [post, available, minimum, expandRoom] = values;
  const safeAvailable = Math.max(0, available);
  const floor = Math.max(0, minimum);
  const defaultHeight = Math.max(floor, Math.max(0, post));
  const expandedHeight = Math.max(defaultHeight, safeAvailable);
  return {
    defaultHeight,
    expandedHeight,
    hasExpandRoom: expandedHeight - defaultHeight >= Math.max(0, expandRoom),
  };
}

export function contentContextCanExpand({
  contentHeight = 0,
  defaultHeight = 0,
  expandedHeight = 0,
  minimumExpandRoom = CONTENT_CONTEXT_MIN_EXPAND_ROOM,
} = {}) {
  const values = [contentHeight, defaultHeight, expandedHeight, minimumExpandRoom].map(Number);
  if (values.some((value) => !Number.isFinite(value))) return false;
  const [content, baseline, expanded, minimum] = values;
  return content > baseline + 1 && expanded - baseline >= Math.max(0, minimum);
}

export function buildTimelineContentContextPath(id, limit = CONTENT_CONTEXT_DEFAULT_LIMIT) {
  const normalized = String(id ?? "").trim();
  if (!normalized) return "";
  const bounded = Math.min(CONTENT_CONTEXT_MAX_LIMIT, Math.max(CONTENT_CONTEXT_MIN_LIMIT, Number.parseInt(limit, 10) || CONTENT_CONTEXT_DEFAULT_LIMIT));
  return `/api/timeline/${encodeURIComponent(normalized)}/content-context?limit=${bounded}`;
}

// A drawer opening starts a fresh local lookup. The pending object also fences
// responses from an earlier opening of the same post.
export function beginTimelineContentContextLookup(cache, id) {
  const pending = { status: "loading", matches: [], topicInsights: [], feedbackDirty: false };
  cache.set(id, pending);
  return pending;
}

export function settleTimelineContentContextLookup(cache, id, pending, result) {
  if (cache.get(id) !== pending) return false;
  cache.set(id, result);
  return true;
}

export function buildTimelineContentContextFeedbackPath(id) {
  const normalized = String(id ?? "").trim();
  return normalized ? `/api/timeline/${encodeURIComponent(normalized)}/content-context-feedback` : "";
}

export function buildContentContextFeedbackUndoPath(id) {
  const normalized = String(id ?? "").trim();
  return normalized ? `/api/content-context-feedback/${encodeURIComponent(normalized)}/undo` : "";
}
