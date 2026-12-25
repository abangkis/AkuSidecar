import { startBatchTiming } from "./batch-timing.js";
import { backToTopBoundaryBottom } from "./timeline-content-context-state.js";
import { backToTopHorizontalPosition } from "./timeline-scroll-layout.js";
import { decorateTimelineConversation, planTimelineConversations } from "./timeline-conversations.js";
import { formatTimelineCheckSummary } from "./timeline-check-summary.js";
import { renderWithCurrentScroll } from "./timeline-media-layout.js";
import { setInlineStyle } from "./ui-frame.js";
import { createTimelineBackgroundRefresh } from "./timeline-background-refresh.js";
import { createTimelineRefreshCoordinator } from "./timeline-refresh-coordinator.js";
import { createTimelineRefreshUi, renderWithReadingAnchor } from "./timeline-refresh-ui.js";
import { createTimelineVisibility } from "./timeline-visibility.js";

// Older LinkedIn captures could retain the disclosure only as attribution.
// That field also scans body text, so require corroborating company metadata
// and never override an explicit result from the current adapter.
function isLegacyLinkedInAd(block, presentation) {
  return presentation.adLabelVersion === undefined && presentation.promoted === false
    && /^Promoted$/i.test(presentation.attributionText)
    && /^\d[\d,. \u00a0\u202f]*\s+(?:followers?|pengikut)$/i.test(presentation.headline)
    && !presentation.socialContext && !presentation.connectionDegree
    && !presentation.timestampText && presentation.timestampAvailability === "unavailable"
    && presentation.timestampSource === "unavailable" && !block.publishedAt
    && presentation.permalinkSource === "embed_urn"
    && /^https:\/\/www\.linkedin\.com\/feed\/update\/urn:li:(?:share|ugcPost):\d+\/?$/i.test(block.permalink)
    && block.contentKind === "post" && block.relationshipType === "original"
    && !block.parentPermalink && !block.quotedPost
    && typeof block.author === "string" && Boolean(block.author.trim())
    && typeof block.text === "string" && Boolean(block.text.trim()) && !/\bpromoted\b/i.test(block.text);
}

export function isTimelineAd(entry) {
  if (entry.source !== "linkedin" && entry.source !== "x") return false;
  const presentation = entry.evidence?.presentation;
  if (!presentation) return false;
  const ad = presentation.adEvidence;
  if (ad === undefined) return entry.source === "linkedin" && isLegacyLinkedInAd(entry.evidence, presentation);
  if (ad?.kind !== "platform_ad_label" || ad.source !== entry.source || typeof ad.label !== "string") return false;
  const label = ad.label.trim();
  return entry.source === "linkedin"
    ? /^(?:Promoted|Sponsored|Dipromosikan)$/i.test(label)
    : /^(?:Ad|Promoted|Iklan|Ad from [a-z0-9-]+(?:\.[a-z0-9-]+)+)$/i.test(label);
}

export function createTimelineRendering({
  loadAds,
  $, AI_DEEP_POLL_INTERVAL_MS, BACK_TO_TOP_THRESHOLD_PX, DEFAULT_TIMELINE_BATCH_GAP_PX, DEFAULT_TIMELINE_BOUNDARY_RETURN_MS, api, buildTimelineItem, closeTimelineContentContextDrawer, formatDate, measureTimelineContentContextTabs, renderAutoUpdateStatus, schedulePassiveMediaEnrichment, scheduleTimelineContentContextPosition, getScrollPerformanceTrace, getScrollUIFrames, showError, showNotice, startVisibleUpdate, state, stopObservingInlineVideoVisibilityWithin, syncRunButtons, syncTimelineContentContextTabs, getTimelineScrollIdle
}) {
  const backgroundRefresh = createTimelineBackgroundRefresh();
  const visibility = createTimelineVisibility({
    beforeHide(card, id) {
      if (state.timelineContentContextActiveID === id) {
        closeTimelineContentContextDrawer({ clearActive: true, focusTrigger: false });
      }
      stopObservingInlineVideoVisibilityWithin(card);
      for (const video of card.querySelectorAll("video")) video.pause();
    },
    afterReplace(card, restored) {
      renderTimelineActions();
      if (restored && card.parentElement === $("#result-items")) observeTimelineItem(card, card.dataset.timelineId);
      syncTimelineContentContextTabs();
      scheduleTimelineContentContextPosition();
      scheduleTimelineSidePanePosition();
      scheduleBackToTop();
    },
  });
  let backgroundApplication = false;
  const refreshUI = createTimelineRefreshUi({
    document: globalThis.document,
    viewport: globalThis.window,
    onApply: () => applyBackgroundTimelineRefresh(),
    isVisible: () => state.currentView === "timeline",
    isApplying: () => refreshCoordinator.applying,
  });
  function pageSnapshot(page) {
    if (!Array.isArray(page.preparedBatches)) return page;
    const current = state.bootstrap?.autoUpdate ?? {};
    const preparedBatches = page.preparedBatches;
    return { ...page, autoUpdate: {
      ...current, preparedBatches,
      availablePreparedSlots: Math.max(0, (current.preparedBatchLimit ?? 0) - preparedBatches.length),
      adaptiveReadyItems: preparedBatches.reduce((sum, batch) => sum + batch.itemCount, 0),
    } };
  }

  async function readPage(limit) {
    return pageSnapshot(await api(`/api/timeline?limit=${limit}&offset=0&scope=page`));
  }

  const refreshCoordinator = createTimelineRefreshCoordinator({
    fetchSnapshot: () => readPage(Math.min(50, state.bootstrap?.settings?.timelineCapacity ?? 24)),
    onSnapshot(snapshot) {
      if (state.bootstrap) state.bootstrap.autoUpdate = snapshot.autoUpdate ?? state.bootstrap.autoUpdate;
      renderAutoUpdateStatus(snapshot.autoUpdate);
      schedulePassiveMediaEnrichment(snapshot.items ?? []);
    },
    isUnchanged: snapshot => backgroundRefresh.isUnchanged(timelinePresentationSnapshot(
      snapshot.items ?? [], snapshot.latestCheck ?? null, snapshot.timelineBatches, "",
    )),
    onStage: snapshot => refreshUI.show(snapshot),
    hasPendingDetection: snapshot => routeAIDetectedItems(snapshot.items ?? []).pending,
    waitForIdle: () => getTimelineScrollIdle().wait(),
    canApply: () => refreshUI.canApply(),
    getContextKey: () => backgroundRefresh.capture({ settings: state.bootstrap?.settings ?? {}, controls: { view: state.currentView } }),
    onError: error => showError(error),
    schedule: (callback, delay) => window.setTimeout(callback, delay),
    cancel: timer => clearTimeout(timer),
    pollIntervalMs: AI_DEEP_POLL_INTERVAL_MS,
    applySnapshot(snapshot) {
      backgroundApplication = true;
      try {
        if (state.bootstrap) state.bootstrap.latestCheck = snapshot.latestCheck ?? null;
        if (state.bootstrap) state.bootstrap.timelineBatches = snapshot.timelineBatches ?? state.bootstrap.timelineBatches ?? [];
        state.timelineBatches = snapshot.timelineBatches ?? state.timelineBatches;
        renderWithReadingAnchor(() => renderTimeline(snapshot.items ?? [], snapshot.latestCheck ?? null, state.timelineBatches));
      } finally { backgroundApplication = false; }
    },
  });

  function applyStreamWidth(value) {
    document.body.dataset.streamWidth = ["compact", "social", "comfortable", "wide"].includes(value) ? value : "social";
    scheduleBackToTop();
    scheduleTimelineSidePanePosition();
  }

  function applySingleImageFit(value) {
    document.body.dataset.singleImageFit = value === "contain" ? "contain" : "cover";
  }

  function applyPostFreshnessStyle(value) {
    document.body.dataset.postFreshnessStyle = ["header_shade", "border_shade", "off"].includes(value) ? value : "header_shade";
  }

  function scheduleTimelineSidePanePosition() {
    if (state.currentView !== "timeline") return;
    getScrollUIFrames().schedule("side-pane");
  }

  function syncTimelineSidePanePosition() {
    if (state.currentView !== "timeline") return;
    const stream = document.querySelector(".timeline-heading-row");
    if (!stream) return;
    const rect = stream.getBoundingClientRect();
    const firstTimelineItem = document.querySelector("#result-items > [data-timeline-id]");
    const verticalAnchor = firstTimelineItem?.getBoundingClientRect() ?? rect;
    const attachmentInset = firstTimelineItem
      ? Number.parseFloat(window.getComputedStyle(firstTimelineItem).borderTopLeftRadius) || 0
      : 0;
    const attachmentTop = verticalAnchor.top + attachmentInset;
    const viewportPadding = 16;
    const minimumTop = 18;
    const availableWidth = Math.max(0, rect.left - viewportPadding);
    const paneWidth = Math.min(420, Math.max(280, availableWidth));
    const paneLeft = Math.max(viewportPadding, rect.left - paneWidth);
    const paneTop = Math.max(minimumTop, Math.min(attachmentTop, window.innerHeight - 240));
    const toggleLeft = Math.max(12, rect.left - 56);
    const toggle = $("#timeline-side-tabs");
    const toggleHeight = toggle?.getBoundingClientRect().height || 72;
    const toggleHalfHeight = toggleHeight / 2;
    const toggleTop = Math.min(
      window.innerHeight - minimumTop - toggleHalfHeight,
      Math.max(minimumTop + toggleHalfHeight, attachmentTop + toggleHalfHeight),
    );
    const pane = $("#timeline-side-pane");
    setInlineStyle(pane, "--timeline-side-pane-left", `${Math.round(paneLeft)}px`);
    setInlineStyle(pane, "--timeline-side-pane-width", `${Math.round(paneWidth)}px`);
    setInlineStyle(pane, "--timeline-side-pane-top", `${Math.round(paneTop)}px`);
    setInlineStyle(toggle, "--timeline-side-pane-toggle-left", `${Math.round(toggleLeft)}px`);
    setInlineStyle(toggle, "--timeline-side-pane-toggle-top", `${Math.round(toggleTop)}px`);
  }

  function applyTimelineBatchGap(value) {
    const parsed = Number.parseInt(value, 10);
    const bounded = Number.isFinite(parsed) ? Math.min(80, Math.max(16, parsed)) : DEFAULT_TIMELINE_BATCH_GAP_PX;
    document.documentElement.style.setProperty("--timeline-batch-gap", `${bounded}px`);
  }

  function resetTimelineBatchGap() {
    $("#timeline-batch-gap").value = DEFAULT_TIMELINE_BATCH_GAP_PX;
    applyTimelineBatchGap(DEFAULT_TIMELINE_BATCH_GAP_PX);
    $("#runtime-settings-status").textContent = "Default restored · save settings to keep it.";
  }

  function applyTimelineBoundaryReturnDuration(value) {
    const parsed = Number.parseInt(value, 10);
    const bounded = Number.isFinite(parsed) ? Math.min(1000, Math.max(100, parsed)) : DEFAULT_TIMELINE_BOUNDARY_RETURN_MS;
    document.documentElement.style.setProperty("--back-to-top-return-duration", `${bounded}ms`);
  }

  function resetTimelineBoundaryReturnDuration() {
    $("#timeline-boundary-return-ms").value = DEFAULT_TIMELINE_BOUNDARY_RETURN_MS;
    applyTimelineBoundaryReturnDuration(DEFAULT_TIMELINE_BOUNDARY_RETURN_MS);
    $("#runtime-settings-status").textContent = "Default restored · save settings to keep it.";
  }

  function scheduleBackToTop() {
    getScrollUIFrames().schedule("back-to-top");
  }

  function syncBackToTopNow() {
    const top = document.scrollingElement?.scrollTop ?? window.scrollY ?? 0;
    const measurements = state.currentView === "timeline" ? measureTimelineContentContextTabs() : [];
    const button = $("#back-to-top");
    // Reserve space in the mobile title instead of floating over form controls.
    const docked = state.currentView === "settings" && window.innerWidth <= 760
      && !$("#settings-panel").classList.contains("hidden");
    const host = docked ? $("#settings-title") : document.body;
    if (button.parentElement !== host) {
      host.append(button);
      if (docked) {
        releaseBackToTopBoundary();
        setInlineStyle(button, "left", "");
        setInlineStyle(button, "right", "");
      }
    }
    button.classList.toggle("hidden", top < BACK_TO_TOP_THRESHOLD_PX);
    if (!docked && top >= BACK_TO_TOP_THRESHOLD_PX) syncBackToTopPosition(top, measurements);
    syncTimelineContentContextTabs(measurements);
  }

  function timelineContentContextObstacles(measurements) {
    if (state.currentView !== "timeline") return [];
    const obstacles = [];
    for (const { rect: anchorRect, width, height, eligible } of measurements) {
      if (!eligible) continue;
      if (!anchorRect || anchorRect.bottom < 0 || anchorRect.top > window.innerHeight) continue;
      if (width <= 0 || height <= 0) continue;
      const left = anchorRect.right - 1;
      obstacles.push({ left, right: left + width, top: anchorRect.top, bottom: anchorRect.top + height });
    }
    const drawer = state.timelineContentContextDrawerOpen && $("#timeline-content-context-drawer");
    if (drawer && !drawer.classList.contains("hidden")) obstacles.push(drawer.getBoundingClientRect());
    return obstacles;
  }

  function syncBackToTopPosition(top, measurements) {
    const anchorsByView = {
      timeline: [$("#result-panel"), document.querySelector(".timeline-heading-row")],
      inbox: [$("#inbox-panel")],
      library: [$("#library-panel")],
      topics: [$("#topics-panel")],
      settings: [$("#settings-panel")],
    };
    const candidates = anchorsByView[state.currentView] ?? [$("#timeline-panel")];
    let anchorRect;
    for (const element of candidates) {
      if (!element || element.classList.contains("hidden")) continue;
      const rect = element.getBoundingClientRect();
      if (rect.width > 0 && rect.height > 0) { anchorRect = rect; break; }
    }
    const button = $("#back-to-top");
    const measured = button.getBoundingClientRect();
    const obstacles = timelineContentContextObstacles(measurements);
    const bottom = syncBackToTopBoundaryPosition(top, measured.height || 48);
    const buttonRect = Number.isFinite(bottom)
      ? { width: measured.width, top: window.innerHeight - bottom - measured.height, bottom: window.innerHeight - bottom }
      : measured;
    const position = backToTopHorizontalPosition({ anchor: anchorRect, button: buttonRect, viewportWidth: window.innerWidth, obstacles });
    setInlineStyle(button, "left", position.left);
    setInlineStyle(button, "right", position.right);
  }

  function syncBackToTopBoundaryPosition(top, buttonHeight) {
    const button = $("#back-to-top");
    const delta = top - state.backToTopLastScrollY;
    state.backToTopLastScrollY = top;
    const cueEnabled = state.bootstrap?.settings?.timelineBoundaryCueMode !== "static";
    if (!cueEnabled || state.currentView !== "timeline" || delta < -1 || top < BACK_TO_TOP_THRESHOLD_PX) {
      releaseBackToTopBoundary();
      return;
    }

    const restBottom = window.innerWidth <= 700 ? 14 : 20;
    const safeTop = 16 + buttonHeight / 2;
    const acquisitionBottom = window.innerHeight;
    const linePosition = (marker) => marker?.isConnected ? marker.getBoundingClientRect().bottom : Number.NaN;
    let marker = state.backToTopBoundary;
    let lineY = linePosition(marker);
    const markerVisible = Number.isFinite(lineY) && lineY >= safeTop && lineY <= acquisitionBottom;

    if (marker && !markerVisible) {
      marker = null;
    }
    if (!marker && delta > 1) {
      marker = [...document.querySelectorAll(".timeline-older-batch-marker")].find((candidate) => {
        const candidateY = linePosition(candidate);
        return Number.isFinite(candidateY) && candidateY >= safeTop && candidateY <= acquisitionBottom;
      }) ?? null;
      lineY = linePosition(marker);
    }
    if (!marker || !Number.isFinite(lineY)) { releaseBackToTopBoundary(); return; }

    state.backToTopBoundary = marker;
    button.classList.add("is-following-boundary");
    const bottom = backToTopBoundaryBottom({ lineY, viewportHeight: window.innerHeight, restBottom });
    setInlineStyle(button, "--back-to-top-bottom", `${Math.round(bottom)}px`);
    return Math.round(bottom);
  }

  function releaseBackToTopBoundary() {
    state.backToTopBoundary = null;
    const button = $("#back-to-top");
    button.classList.remove("is-following-boundary");
    setInlineStyle(button, "--back-to-top-bottom", "");
  }

  function returnToTop() {
    const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    window.scrollTo({ top: 0, behavior: reducedMotion ? "auto" : "smooth" });
    $("#app-heading").focus({ preventScroll: true });
  }

  async function refreshTimeline(options = {}) {
    if (options.background) return refreshCoordinator.request();
    refreshCoordinator.invalidate();
    try {
      const configuredLimit = state.bootstrap?.settings?.timelineCapacity ?? 24;
      const limit = Math.min(50, configuredLimit + Math.max(0, options.extraItems || 0));
      const { items, timelineBatches, latestCheck, autoUpdate } = options.page ? pageSnapshot(options.page) : await readPage(limit);
      options.timing?.mark("render");
      if (state.bootstrap) state.bootstrap.latestCheck = latestCheck ?? null;
      if (state.bootstrap) state.bootstrap.timelineBatches = timelineBatches ?? state.bootstrap.timelineBatches ?? [];
      if (state.bootstrap) state.bootstrap.autoUpdate = autoUpdate ?? state.bootstrap.autoUpdate;
      state.timelineBatches = timelineBatches ?? state.timelineBatches;
      renderAutoUpdateStatus(autoUpdate);
      const timelineItems = options.revealedSessionID
        ? orderTimelineForRevealedBatch(
            items ?? [],
            options.previousItems ?? [],
            options.revealedSessionID,
            options.revealPlacement ?? "append",
          )
        : items ?? [];
      const render = () => renderTimeline(timelineItems, latestCheck ?? null, state.timelineBatches, options.highlightSessionID || "");
      if (options.preserveScroll) renderWithCurrentScroll(render);
      else render();
      return true;
    } catch (error) {
      // A failed explicit refresh must not strand detection on the retained
      // presentation. The invalidated staged response remains discarded.
      scheduleAIDeepRefresh(routeAIDetectedItems(state.timelineItems ?? []).pending);
      showError(error);
      return false;
    }
  }

  function orderTimelineForRevealedBatch(items, previousItems, revealedSessionID, placement = "append") {
    const byID = new Map(items.map((entry) => [entry.id, entry]));
    const previousIDs = new Set(previousItems.map((entry) => entry.id));
    const previous = previousItems.map((entry) => byID.get(entry.id)).filter(Boolean);
    const revealed = items.filter((entry) => entry.sessionId === revealedSessionID && !previousIDs.has(entry.id));
    const included = new Set([...previous, ...revealed].map((entry) => entry.id));
    const remaining = items.filter((entry) => !included.has(entry.id));
    if (placement === "prepend") return [...revealed, ...previous, ...remaining];
    return [...previous, ...revealed, ...remaining];
  }

  async function handleFinishLineAction() {
    if (!state.bootstrap?.autoUpdate?.preparedBatches?.length) return startVisibleUpdate();
    const revealed = await revealPreparedBatch("continue");
    if (!revealed) syncRunButtons();
  }

  async function revealPreparedBatch(presentation) {
    if (state.revealingPreparedBatch) return true;
    const latest = presentation === "latest";
    const revealPlacement = latest ? "prepend" : "append";
    const timing = state.bootstrap?.deployment?.mode === "development"
      ? startBatchTiming({ api, placement: revealPlacement }) : null;
    state.revealingPreparedBatch = true;
    syncRunButtons();
    let sessionID = "";
    try {
      sessionID = state.bootstrap?.autoUpdate?.preparedBatches?.[0]?.sessionId;
      if (!sessionID) {
        const { autoUpdate } = await api("/api/auto-update/status");
        if (state.bootstrap) state.bootstrap.autoUpdate = autoUpdate;
        renderAutoUpdateStatus(autoUpdate);
        sessionID = autoUpdate?.preparedBatches?.[0]?.sessionId;
      }
      if (!sessionID) { timing?.finish("empty"); return false; }
      const previousItems = [...state.timelineItems];
      timing?.mark("reveal");
      const { batch, page, timelineMs } = await api(`/api/auto-update/batches/${encodeURIComponent(sessionID)}/reveal`, {
        method: "POST",
        body: { presentation: revealPlacement, timelineCapacity: state.bootstrap?.settings?.timelineCapacity ?? 24 },
      });
      timing?.mark("timeline", timelineMs);
      const refreshed = await refreshTimeline({
        page,
        revealedSessionID: sessionID,
        revealPlacement,
        previousItems,
        extraItems: batch?.itemCount || 0,
        preserveScroll: !latest,
        highlightSessionID: latest ? "" : sessionID,
        timing,
      });
      // The batch has already been consumed. A failed refresh must not start
      // an unrelated visible update or claim the new items are on screen.
      if (!refreshed) { timing?.finish(); return true; }
      timing?.afterRender(() => {
        if (state.currentView !== "timeline") return false;
        const ids = new Set(state.timelineItems.filter(item => item.sessionId === sessionID).map(item => item.id));
        return [...$("#result-items").children].some(card => ids.has(card.dataset.timelineId) && card.getClientRects().length);
      });
      if (latest) {
        showNotice(`Loaded ${batch?.itemCount || 0} item${batch?.itemCount === 1 ? "" : "s"} from the next prepared batch.`);
        requestAnimationFrame(() => {
          $("#timeline-heading")?.scrollIntoView({ block: "start", behavior: window.matchMedia?.("(prefers-reduced-motion: reduce)").matches ? "instant" : "smooth" });
          $("#timeline-heading")?.focus({ preventScroll: true });
        });
      }
      return true;
    } catch (error) {
      timing?.finish();
      // A stale button, a lost response or a competing tab must never consume
      // the next session or start an unrelated collection. Reconcile by GET.
      if (sessionID) await refreshTimeline({ preserveScroll: true });
      showError(error);
      return true;
    } finally {
      state.revealingPreparedBatch = false;
      syncRunButtons();
    }
  }

  function routeAIDetectedItems(items) {
    const enabled = state.bootstrap?.settings?.aiDetectionEnabled !== false;
    const mode = state.bootstrap?.settings?.aiDetectionPresentation || "drawer";
    const result = { inline: [], drawer: [], ads: [], hidden: [], pending: false };
    for (const entry of items) {
      const detection = enabled ? entry.aiDetection : null;
      result.pending ||= Boolean(detection?.pendingDeep || detection?.pendingMedia);
      // Compatibility path for ads previously stored as Timeline items.
      if (isTimelineAd(entry)) {
        result.ads.push(entry);
        continue;
      }
      const seen = state.seenTimelineItems.has(entry.id);
      const explicitAIOverride = detection?.personalPolicy?.applied
        && detection.personalPolicy.verdict === "ai";
      const keepPreviouslySeenInline = seen
        && !detection?.directOriginEvidence
        && !explicitAIOverride;
      if (mode === "drawer" && detection?.routeToSignals && !keepPreviouslySeenInline) result.drawer.push(entry);
      else if (mode === "hide" && detection?.hideEligible && !keepPreviouslySeenInline) result.hidden.push(entry);
      else result.inline.push(entry);
    }
    return result;
  }

  function renderTimeline(items, latestCheck, timelineBatches = null, highlightSessionID = "") {
    if (!backgroundApplication) refreshCoordinator.invalidate();
    const presentation = timelinePresentationSnapshot(items, latestCheck, timelineBatches, highlightSessionID);
    // A failed render may already have torn down the old DOM. It cannot leave
    // the previous successful checkpoint eligible for a later no-op.
    backgroundRefresh.invalidate();
    const rendered = getScrollPerformanceTrace().measure("timeline_render", () => renderTimelineNow(items, latestCheck, timelineBatches, highlightSessionID));
    backgroundRefresh.commit(presentation);
    return rendered;
  }

  function timelinePresentationSnapshot(items, latestCheck, timelineBatches, highlightSessionID) {
    const routed = routeAIDetectedItems(items ?? []);
    return backgroundRefresh.capture({
      items: items ?? [],
      latestCheck: latestCheck ?? null,
      timelineBatches: Array.isArray(timelineBatches)
        ? timelineBatches
        : (state.bootstrap?.timelineBatches ?? state.timelineBatches ?? []),
      settings: state.bootstrap?.settings ?? {},
      routing: Object.fromEntries(["inline", "drawer", "ads", "hidden"].map(key => [key, routed[key].map(entry => entry.id)])),
      preparedBatchCount: state.bootstrap?.autoUpdate?.preparedBatches?.length ?? 0,
      highlightSessionID: highlightSessionID || "",
      controls: {
        sessionActive: Boolean(state.session),
        mediaRecaptureActive: Boolean(state.mediaRecaptureActive),
        collectionMode: state.bootstrap?.collectionRuntime?.effective,
        bridgeCompatible: state.bootstrap?.bridge?.compatible,
        onboardingStatus: state.bootstrap?.onboarding?.status,
        onboardingEditing: Boolean(state.onboardingEditing),
        calibrationActive: Boolean(state.bootstrap?.calibration?.active),
      },
    });
  }

  function renderTimelineNow(items, latestCheck, timelineBatches = null, highlightSessionID = "") {
    const allItems = Array.isArray(items) ? items : [];
    const batchMetadata = Array.isArray(timelineBatches)
      ? timelineBatches
      : (state.bootstrap?.timelineBatches ?? state.timelineBatches ?? []);
    state.timelineBatches = batchMetadata;
    state.timelineItems = allItems;
    const retainedIDs = new Set(allItems.map((entry) => entry.id));
    visibility.retain(retainedIDs);
    for (const timelineID of state.passiveMediaEvidenceAttempts.keys()) {
      if (!retainedIDs.has(timelineID)) state.passiveMediaEvidenceAttempts.delete(timelineID);
    }
    for (const key of state.expandedTimelineText) {
      if (!retainedIDs.has(key.split("|")[0])) state.expandedTimelineText.delete(key);
    }
    for (const timelineID of state.expandedAIDetails) {
      if (!retainedIDs.has(timelineID)) state.expandedAIDetails.delete(timelineID);
    }
    for (const timelineID of state.expandedAIFeedbackOptions) {
      if (!retainedIDs.has(timelineID)) state.expandedAIFeedbackOptions.delete(timelineID);
    }
    for (const timelineID of state.timelineContentContext.keys()) {
      if (!retainedIDs.has(timelineID)) state.timelineContentContext.delete(timelineID);
    }
    if (state.timelineContentContextActiveID && !retainedIDs.has(state.timelineContentContextActiveID)) {
      closeTimelineContentContextDrawer({ clearActive: true, focusTrigger: false });
    }
    schedulePassiveMediaEnrichment(allItems.filter(entry => !visibility.isHidden(entry.id)));
    const routed = routeAIDetectedItems(items);
    items = routed.inline;
    renderTimelineSidePane(routed.drawer, routed.pending, routed.ads);
    scheduleAIDeepRefresh(routed.pending);
    const container = $("#result-items");
    stopObservingInlineVideoVisibilityWithin(container);
    container.replaceChildren();
    if (latestCheck) {
      const duplicates = latestCheck.duplicateReports ?? 0;
      const parts = [formatTimelineCheckSummary(latestCheck)];
      if (duplicates) parts.push(`${duplicates} duplicate report${duplicates === 1 ? "" : "s"}`);
      if (routed.ads.length) parts.push(`${routed.ads.length} in Ads`);
      if (routed.drawer.length) parts.push(`${routed.drawer.length} in AI Signals`);
      if (routed.hidden.length) parts.push(`${routed.hidden.length} AI-signal post${routed.hidden.length === 1 ? "" : "s"} hidden`);
      $("#timeline-meta").textContent = `${parts.join(" \u00b7 ")} from the latest check`;
    } else {
      $("#timeline-meta").textContent = "No completed check yet.";
    }
    const count = $("#timeline-post-count");
    if (count) count.textContent = items.length + (items.length === 1 ? " post" : " posts");
    state.inlineIDs = items.map(item => item.id);
    renderTimelineActions();
    if (!items.length) {
      const empty = document.createElement("section");
      empty.className = "finish-line";
      const title = document.createElement("h3");
      title.textContent = routed.ads.length || routed.drawer.length || routed.hidden.length ? "No inline updates in this view" : "No retained updates yet";
      const detail = document.createElement("p");
      detail.textContent = routed.ads.length
        ? "Open Ads to view captured ads."
        : routed.drawer.length
        ? "Strong AI-origin signals are available in the AI Signals side pane."
        : routed.hidden.length
          ? "The active high-risk Hide policy removed Deep-confirmed or directly labeled posts from this view."
          : "Use the controls above to load posts or check for updates.";
      empty.append(title, detail);
      container.append(empty);
      syncTimelineContentContextTabs();
      scheduleBackToTop();
      scheduleTimelineContentContextPosition();
      return;
    }

    const latestSession = latestCheck?.sessionId ?? items[0].sessionId;
    const batchBySession = new Map(batchMetadata.map((batch) => [batch.sessionId, batch]));
    let previousSession = null;
    let historyBoundaryMarked = false;
    const conversations = planTimelineConversations(items);
    for (const group of conversations) {
      const entry = group.anchor;
      if (entry.sessionId !== previousSession) {
        const marker = document.createElement("div");
        marker.className = "timeline-batch-marker";
        if (previousSession !== null) {
          marker.classList.add("timeline-older-batch-marker");
        }
        if (!historyBoundaryMarked && previousSession === latestSession && entry.sessionId !== latestSession) {
          marker.classList.add("timeline-history-boundary");
          marker.setAttribute("role", "separator");
          marker.setAttribute("aria-label", "Earlier retained updates");
          historyBoundaryMarked = true;
        }
        const checked = document.createElement("strong");
        const metadata = batchBySession.get(entry.sessionId);
        const checkedAt = metadata?.completedAt || (entry.sessionId === latestCheck?.sessionId ? latestCheck.completedAt : entry.createdAt);
        const detail = document.createElement("span");
        const isPrepared = metadata?.delivery === "prepared" || metadata?.trigger === "scheduler";
        if (isPrepared) marker.classList.add("timeline-auto-batch-marker");
        if (entry.sessionId === highlightSessionID) {
          marker.classList.add("timeline-revealed-batch-marker");
          marker.setAttribute("aria-label", "New prepared batch");
          checked.textContent = "New prepared batch";
          detail.textContent = `Checked ${formatDate(checkedAt)} · continue scrolling`;
        } else {
          checked.textContent = isPrepared ? "Auto check" : `Checked ${formatDate(checkedAt)}`;
          detail.textContent = isPrepared
            ? `Checked ${formatDate(checkedAt)} · ${metadata?.itemCount ?? 0} item${metadata?.itemCount === 1 ? "" : "s"} in this batch`
            : "Unified personalized order";
        }
        marker.append(checked, detail);
        container.append(marker);
        previousSession = entry.sessionId;
      }
      let previousMemberID;
      for (const member of group.members) {
        const connected = member.parentID && member.parentID === previousMemberID;
        const rendered = visibility.render(member.entry, () => {
          const card = buildTimelineItem(member.entry);
          card.dataset.timelineId = member.entry.id;
          decorateTimelineConversation(card, member, group, {
            documentRef: document,
            formatDate,
            checkedAt: value => batchBySession.get(value.sessionId)?.completedAt || value.createdAt,
          });
          if (connected) {
            const connector = document.createElement("span");
            connector.className = "timeline-reply-connector";
            connector.setAttribute("aria-hidden", "true");
            card.append(connector);
          }
          return card;
        });
        container.append(rendered);
        if (!visibility.isHidden(member.entry.id)) observeTimelineItem(rendered, member.entry.id);
        previousMemberID = member.entry.id;
      }
    }
    syncTimelineContentContextTabs();
    scheduleBackToTop();
    scheduleTimelineContentContextPosition();
  }

  function renderTimelineActions() {
    const prepared = state.bootstrap?.autoUpdate?.preparedBatches?.length ?? 0;
    const primary = $("#timeline-runner-button");
    const preparedButton = $("#timeline-prepared-button");
    const finish = $("#done-button");
    const ids = state.inlineIDs ?? [];
    const hidden = ids.filter(id => visibility.isHidden(id)).length;
    const count = ids.length - hidden;
    $("#finish-line").classList.toggle("hidden", !ids.length);
    const stats = [
      count + (count === 1 ? " post shown" : " posts shown"),
      hidden ? hidden + " hidden in this tab" : "",
      prepared ? prepared + (prepared === 1 ? " batch ready" : " batches ready") : "",
    ].filter(Boolean).join(" · ");
    if ($("#finish-stats").textContent !== stats) $("#finish-stats").textContent = stats;
    preparedButton.textContent = "Load next batch (" + prepared + ")";
    preparedButton.classList.toggle("hidden", !prepared);
    finish.textContent = prepared ? "Continue below (" + prepared + ")" : "Check for updates";
    primary.classList.toggle("primary-button", !prepared);
    primary.classList.toggle("secondary-button", !!prepared);
    primary.classList.remove("hidden");
    syncRunButtons();
  }

  function observeTimelineItem(element, timelineId) {
    if (!("IntersectionObserver" in window)) return;
    const observer = new IntersectionObserver((entries) => {
      if (entries.some((entry) => entry.isIntersecting)) {
        state.seenTimelineItems.add(timelineId);
        observer.disconnect();
      }
    }, { threshold: 0.35 });
    observer.observe(element);
  }

  function scheduleAIDeepRefresh(pending) {
    refreshCoordinator.setPending(pending);
  }

  function timelineInteractionActive() {
    return refreshUI.interactionActive();
  }

  function queueBackgroundTimelineRefresh() {
    return refreshCoordinator.request();
  }

  async function flushBackgroundTimelineRefresh() {
    refreshUI.sync();
  }

  async function applyBackgroundTimelineRefresh() {
    try { return await refreshCoordinator.apply(); }
    finally { refreshUI.sync(); }
  }

  function invalidateBackgroundTimelineRefresh() {
    refreshCoordinator.invalidate();
    if (state.currentView === "timeline") void refreshCoordinator.request();
  }

  // Ads are independent of pagination, prepared-batch reveal and AI polling.
  let adsRequest = 0;
  let capturedAds = [];
  let adsBootstrap;
  let retainedAds = [];
  let adsPage = {};
  let latestAdsPage;
  let latestCards = [];

  function combinedAds() {
    const combined = [];
    const seen = new Set();
    for (const ad of [...retainedAds, ...capturedAds]) {
      const key = ad.source + ":" + (ad.evidenceKey || ad.id);
      if (seen.has(key)) continue;
      seen.add(key);
      combined.push(ad);
    }
    return combined;
  }

  function showAdsPage(page, cards) {
    adsPage = page;
    capturedAds = cards;
    state.timelineAds = combinedAds();
    $("#timeline-ads-count").textContent = String(state.timelineAds.length);
    syncTimelineSidePaneVisibility();
    const pane = $("#timeline-side-pane");
    if (state.sidePaneMode === "ads" && !pane.classList.contains("hidden")) {
      populateTimelineSidePane();
      pane.scrollTop = 0;
    }
  }

  async function refreshCapturedAds(before = "") {
    const bootstrap = state.bootstrap;
    if (!loadAds || bootstrap?.onboarding?.status !== "completed" || bootstrap.calibration?.active) return;
    const request = ++adsRequest;
    $("#ads-update").disabled = Boolean(before);
    try {
      const { ads, retainedAds: historical = [], batchId, capturedAt, hasOlder } = await loadAds(before);
      if (request !== adsRequest || bootstrap !== state.bootstrap) return;
      // Preserve existing actions and feedback when a retained card also appears in recent captures.
      const cards = [
        ...historical.filter(ad => ad.id && ad.evidenceKey && isTimelineAd(ad)),
        ...ads.filter(ad => ad.id?.startsWith("ad:") && ad.evidenceKey && isTimelineAd(ad)),
      ];
      if (before && !batchId) return refreshCapturedAds();
      const page = { batchId, capturedAt, hasOlder, history: Boolean(before) };
      if (!before) {
        const unchanged = latestAdsPage && latestAdsPage.batchId === batchId
          && latestAdsPage.hasOlder === hasOlder && latestCards.length === cards.length
          && cards.every((ad, i) => ad.id === latestCards[i].id);
        latestAdsPage = page;
        latestCards = cards;
        if (unchanged) return;
      }
      showAdsPage(page, cards);
    } catch (error) {
      globalThis.AkuWebDiagnostics?.issue("ads_refresh", error);
      if (before && request === adsRequest) showError(error);
    } finally {
      if (request === adsRequest) $("#ads-update").disabled = false;
    }
  }

  function renderTimelineSidePane(items, pending, ads) {
    if (adsBootstrap !== state.bootstrap) {
      adsBootstrap = state.bootstrap;
      capturedAds = [];
      latestCards = [];
      latestAdsPage = null;
      adsPage = {};
    }
    retainedAds = ads;
    ads = combinedAds();
    void refreshCapturedAds();
    state.sidePaneItems = items;
    state.sidePanePending = pending;
    state.timelineAds = ads;
    $("#timeline-side-pane-count").textContent = String(items.length);
    $("#timeline-ads-count").textContent = String(ads.length);
    syncTimelineSidePaneVisibility();
    if (!$("#timeline-side-pane").classList.contains("hidden")) populateTimelineSidePane();
  }

  function timelineSidePaneAvailable(mode = "signals") {
    const settings = state.bootstrap?.settings;
    return (mode === "ads" || (settings?.aiDetectionEnabled !== false && settings?.aiDetectionPresentation === "drawer"))
      && state.currentView === "timeline"
      && state.bootstrap?.onboarding?.status === "completed"
      && !state.onboardingEditing
      && !state.bootstrap?.calibration?.active
      && ((mode === "ads" && (state.timelineAds?.length > 0 || adsPage.hasOlder || adsPage.history || Boolean(state.bootstrap?.latestCheck)))
        || (mode === "signals" && (state.sidePaneItems?.length > 0 || state.sidePanePending)));
  }

  function syncTimelineSidePaneVisibility() {
    $("#timeline-side-pane-toggle").classList.toggle("hidden", !timelineSidePaneAvailable());
    $("#timeline-ads-toggle").classList.toggle("hidden", !timelineSidePaneAvailable("ads"));
    if (!timelineSidePaneAvailable(state.sidePaneMode)) closeTimelineSidePane();
    scheduleTimelineSidePanePosition();
  }

  function openTimelineSidePane(mode = "signals") {
    if (!timelineSidePaneAvailable(mode)) return;
    if (mode !== "ads" && adsPage.history) showAdsPage(latestAdsPage, latestCards);
    state.sidePaneMode = mode;
    if (mode === "ads") void refreshCapturedAds();
    const pane = $("#timeline-side-pane");
    pane.classList.remove("hidden");
    pane.scrollTop = 0;
    $("#timeline-side-pane-toggle").setAttribute("aria-expanded", String(mode === "signals"));
    $("#timeline-ads-toggle").setAttribute("aria-expanded", String(mode === "ads"));
    populateTimelineSidePane();
    $("#timeline-side-pane-close").focus();
  }

  function closeTimelineSidePane() {
    const pane = $("#timeline-side-pane");
    if (pane.classList.contains("hidden")) return;
    pane.classList.add("hidden");
    if (state.sidePaneMode === "ads") {
      ++adsRequest;
      if (adsPage.history) showAdsPage(latestAdsPage, latestCards);
    }
    $("#timeline-side-pane-toggle").setAttribute("aria-expanded", "false");
    $("#timeline-ads-toggle").setAttribute("aria-expanded", "false");
    const container = $("#timeline-side-pane-items");
    stopObservingInlineVideoVisibilityWithin(container);
    container.replaceChildren();
    if (timelineSidePaneAvailable(state.sidePaneMode)) {
      $(state.sidePaneMode === "ads" ? "#timeline-ads-toggle" : "#timeline-side-pane-toggle").focus();
    }
  }

  function populateTimelineSidePane() {
    const ads = state.sidePaneMode === "ads";
    const items = ads ? state.timelineAds : state.sidePaneItems;
    $("#ads-history").classList.toggle("hidden", !ads || !(adsPage.hasOlder || adsPage.history));
    $("#ads-update").classList.toggle("hidden", !adsPage.hasOlder);
    $("#ads-history-hint").classList.toggle("hidden", !adsPage.hasOlder);
    $("#ads-latest").classList.toggle("hidden", !adsPage.history);
    $("#ads-update").onclick = () => refreshCapturedAds(adsPage.batchId);
    $("#ads-latest").onclick = () => {
      ++adsRequest;
      $("#ads-update").disabled = false;
      showAdsPage(latestAdsPage, latestCards);
    };
    $("#timeline-side-pane-title").textContent = ads ? "Ads" : "AI Signals";
    $("#timeline-side-pane-detail").textContent = ads
      ? [adsPage.history ? "Previous batch" : "Latest batch", adsPage.capturedAt && formatDate(adsPage.capturedAt)].filter(Boolean).join(" · ")
      : state.sidePanePending
        ? `${items.length} routed post${items.length === 1 ? "" : "s"} · Deep Detection is still reviewing this Timeline.`
        : `${items.length} strong-signal post${items.length === 1 ? "" : "s"} routed from the current finite Timeline.`;
    const container = $("#timeline-side-pane-items");
    stopObservingInlineVideoVisibilityWithin(container);
    container.replaceChildren();
    if (!items.length) {
      const empty = document.createElement("p");
      empty.className = "timeline-side-pane-empty";
      empty.textContent = ads ? "No ads in this batch." : "No strong AI-origin signals are routed here yet.";
      container.append(empty);
      return;
    }
    for (const entry of items) {
      const build = () => {
        const item = buildTimelineItem(entry, { contentContext: false });
        item.classList.add("timeline-side-pane-card");
        item.dataset.timelineId = entry.id;
        return item;
      };
      container.append(ads ? build() : visibility.render(entry, build));
    }
  }

  return {
    applyStreamWidth, applySingleImageFit, applyPostFreshnessStyle, scheduleTimelineSidePanePosition, syncTimelineSidePanePosition, applyTimelineBatchGap, resetTimelineBatchGap, applyTimelineBoundaryReturnDuration, resetTimelineBoundaryReturnDuration, scheduleBackToTop, syncBackToTopNow, timelineContentContextObstacles, syncBackToTopPosition, syncBackToTopBoundaryPosition, releaseBackToTopBoundary, returnToTop, refreshTimeline, orderTimelineForRevealedBatch, handleFinishLineAction, revealPreparedBatch, routeAIDetectedItems, renderTimeline, renderTimelineNow, renderTimelineActions, observeTimelineItem, scheduleAIDeepRefresh, timelineInteractionActive, queueBackgroundTimelineRefresh, flushBackgroundTimelineRefresh, applyBackgroundTimelineRefresh, invalidateBackgroundTimelineRefresh, renderTimelineSidePane, timelineSidePaneAvailable, syncTimelineSidePaneVisibility, openTimelineSidePane, closeTimelineSidePane, populateTimelineSidePane, refreshCapturedAds
  };
}
