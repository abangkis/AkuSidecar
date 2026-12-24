export const LIBRARY_DEFAULT_LIMIT = 24;
export const LIBRARY_MAX_LIMIT = 50;
export const LIBRARY_MAX_QUERY = 200;
export const LIBRARY_STORAGE_DEFAULT_LIMIT = 6;
export const LIBRARY_STORAGE_MAX_LIMIT = 12;
export const LIBRARY_TAB_SAVED = "saved";
export const LIBRARY_TAB_LIBRARY = "library";
export const LIBRARY_TAB_CLEANING = "cleaning";

const allowedTiers = new Set(["recall", "full_copy"]);

export function normalizeLibraryTab(value) {
  if (value === LIBRARY_TAB_CLEANING) return LIBRARY_TAB_CLEANING;
  if (value === LIBRARY_TAB_LIBRARY) return LIBRARY_TAB_LIBRARY;
  return LIBRARY_TAB_SAVED;
}

export function normalizeLibraryFilters(input = {}) {
  const query = Array.from(String(input.query ?? "").trim()).slice(0, LIBRARY_MAX_QUERY).join("");
  const source = String(input.source ?? "").trim();
  const tier = String(input.tier ?? "").trim();
  const publishedFrom = String(input.publishedFrom ?? "").trim();
  const publishedTo = String(input.publishedTo ?? "").trim();
  const parsedLimit = Number.parseInt(input.limit, 10);
  const limit = Number.isFinite(parsedLimit)
    ? Math.min(LIBRARY_MAX_LIMIT, Math.max(1, parsedLimit))
    : LIBRARY_DEFAULT_LIMIT;
  return {
    query,
    source,
    tier: allowedTiers.has(tier) ? tier : "",
    publishedFrom,
    publishedTo,
    limit,
  };
}

export function buildLibraryRequestPath(filters = {}, cursor = "", savedOnly = false) {
  const normalized = normalizeLibraryFilters(filters);
  const params = new URLSearchParams();
  if (normalized.query) params.set("query", normalized.query);
  if (normalized.source) params.set("source", normalized.source);
  if (normalized.tier) params.set("tier", normalized.tier);
  if (savedOnly) params.set("saved", "true");
  if (normalized.publishedFrom) params.set("publishedFrom", normalized.publishedFrom);
  if (normalized.publishedTo) params.set("publishedTo", normalized.publishedTo);
  params.set("limit", String(normalized.limit));
  const nextCursor = String(cursor ?? "").trim();
  if (nextCursor) params.set("cursor", nextCursor);
  return `/api/library/items?${params.toString()}`;
}

export function buildSavedLibraryRequestPath(filters = {}, cursor = "") {
  return buildLibraryRequestPath(filters, cursor, true);
}

export function buildLibraryStorageRequestPath(limit = LIBRARY_STORAGE_DEFAULT_LIMIT) {
  const parsedLimit = Number.parseInt(limit, 10);
  const normalized = Number.isFinite(parsedLimit)
    ? Math.min(LIBRARY_STORAGE_MAX_LIMIT, Math.max(1, parsedLimit))
    : LIBRARY_STORAGE_DEFAULT_LIMIT;
  return normalized === LIBRARY_STORAGE_DEFAULT_LIMIT
    ? "/api/library/storage"
    : `/api/library/storage?limit=${normalized}`;
}

export function normalizeLibraryStorageReport(input = {}) {
  return {
    usage: input?.usage && typeof input.usage === "object" ? input.usage : null,
    recommendations: Array.isArray(input?.recommendations) ? input.recommendations : [],
    savedPressure: input?.savedPressure && typeof input.savedPressure === "object" ? input.savedPressure : null,
    savedRecommendations: Array.isArray(input?.savedRecommendations) ? input.savedRecommendations : [],
  };
}

export function formatLibraryStorageBytes(value) {
  if (value === null || value === undefined || String(value).trim() === "") return "Unknown";
  const bytes = Number(value);
  if (!Number.isFinite(bytes) || bytes < 0) return "Unknown";
  if (bytes < 1024) return `${Math.round(bytes)} B`;
  const units = ["KB", "MB", "GB", "TB"];
  let amount = bytes;
  let unit = "B";
  for (const nextUnit of units) {
    amount /= 1024;
    unit = nextUnit;
    if (amount < 1024 || nextUnit === units[units.length - 1]) break;
  }
  const precision = amount >= 100 ? 0 : amount >= 10 ? 1 : 2;
  return `${amount.toFixed(precision)} ${unit}`;
}

export function buildLibraryRemovePath(id) {
  const normalized = String(id ?? "").trim();
  return normalized ? `/api/library/items/${encodeURIComponent(normalized)}` : "";
}

export function buildLibraryForgetPath(id) {
  const normalized = String(id ?? "").trim();
  return normalized ? `/api/library/items/${encodeURIComponent(normalized)}/forget-permanently` : "";
}

export function buildLibraryReleasePath(id) {
  const normalized = String(id ?? "").trim();
  return normalized ? `/api/library/items/${encodeURIComponent(normalized)}/release-full-copy` : "";
}

export function buildLibraryKeepPath(id) {
  const normalized = String(id ?? "").trim();
  return normalized ? `/api/library/items/${encodeURIComponent(normalized)}/keep-in-library` : "";
}

export function buildLibraryDonePath(id) {
  const normalized = String(id ?? "").trim();
  return normalized ? `/api/library/items/${encodeURIComponent(normalized)}/done` : "";
}

export function libraryKeepConfirmation(item = {}) {
  const title = String(item?.title ?? "").trim() || "this memory";
  return `Keep “${title}” in Library? This keeps the locally available full copy after it leaves Saved.`;
}

export function invalidateMemoryViews(state, item, response) {
  state.timelineContentContext?.clear();
  if (state.livingTopics) {
    state.livingTopics.detail = null;
    state.livingTopics.candidates = [];
    state.livingTopics.candidatesLoaded = false;
    state.livingTopics.topics = [];
  }
  if (!item.canonicalEvidenceKey) return;
  for (const entry of state.timelineItems ?? []) {
    if (entry.source !== item.source || entry.evidenceKey !== item.canonicalEvidenceKey) continue;
    entry.personalMemory = response.permanentKeep || response.saved ? {
      saved: response.saved === true, permanentKeep: response.permanentKeep === true,
      retentionTier: response.retentionTier,
    } : null;
    state.memoryActionRenderers?.get(entry)?.();
  }
}

export function reviewStillCurrent(preview, item) {
  return !!preview?.updatedAt && preview.id === item?.id &&
    preview.updatedAt === item.updatedAt && preview.retentionTier === item.retentionTier &&
    preview.saved === item.saved && preview.permanentKeep === item.permanentKeep;
}

export function savedReviewEffect(entry) {
  if (entry.permanentKeep) return "Done keeps the Library copy. No text space will be freed.";
  if (entry.sourceDependent) return "Done clears the Saved entry. There is no local text to release.";
  return `Done releases about ${formatLibraryStorageBytes(entry.contentBytes)} of temporary text. Keep moves it to Library.`;
}

export function savedCopyState(item = {}) {
  if (item.permanentKeep) return {
    canKeep: false,
    note: "Already in Library. Done removes it from Saved and keeps the Library copy.",
    effect: "The Library copy stays available.",
  };
  if (item.retentionTier === "full_copy" && libraryHasFullContent(item)) return {
    canKeep: true,
    note: "Keep moves the local text to Library. Done releases the temporary text.",
    effect: "Done permanently releases the temporary local text. Choose Keep in Library instead to retain it.",
  };
  return {
    canKeep: false,
    note: "Only a source reference is available. Keep requires local text. Done removes the reference from Saved.",
    effect: "There is no local text to keep.",
  };
}

export function libraryDoneConfirmation(item = {}) {
  const title = String(item?.title ?? "").trim() || "this memory";
  return `Done reading “${title}”? It will leave Saved. ${savedCopyState(item).effect}`;
}

export function libraryRemoveConfirmation(item = {}) {
  const title = String(item?.title ?? "").trim() || "this memory";
  return `Remove “${title}” from Personal Memory on this device? This removes the local Library copy, Saved entry and linked topic evidence. Past topic summaries may still mention it. You can save it again.`;
}

export function libraryForgetConfirmation(item = {}) {
  const title = String(item?.title ?? "").trim() || "this memory";
  return `Forget “${title}” permanently? This removes the Saved entry, Library copy and linked topic evidence and blocks automatic recapture of the same source item. Past topic summaries may still mention it. This cannot be undone without a reset.`;
}

export function libraryReleaseConfirmation(item = {}) {
  const title = String(item?.title ?? "").trim() || "this memory";
  return `Release the full copy for “${title}”? This removes the item from Library and permanently deletes the stored text. Only recall metadata stays on this device.`;
}

export function libraryFilterKey(filters = {}) {
  const normalized = normalizeLibraryFilters(filters);
  return JSON.stringify(normalized);
}

export function mergeLibraryPage(existingItems = [], page = {}, append = false) {
  const incoming = Array.isArray(page?.items) ? page.items : [];
  const merged = append ? [...existingItems] : [];
  const seen = new Set(merged.map((item) => String(item?.id ?? "")).filter(Boolean));
  for (const item of incoming) {
    const id = String(item?.id ?? "").trim();
    if (!id || seen.has(id)) continue;
    seen.add(id);
    merged.push(item);
  }
  return {
    items: merged,
    nextCursor: typeof page?.nextCursor === "string" ? page.nextCursor : "",
  };
}

export function formatLibraryTier(tier, item = {}) {
  if (tier === "full_copy" && item.saved && !item.permanentKeep) return "Temporary text";
  return tier === "full_copy" ? "Full copy kept" : "Recall stub";
}

export function libraryHasFullContent(item) {
  return typeof item?.fullContent === "string" && item.fullContent.trim().length > 0;
}
