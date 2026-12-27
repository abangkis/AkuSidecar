import { classifyPostFreshness, postHeaderContext } from "./post-freshness.js";
import { primaryMediaMissing } from "./video-recapture-policy.js";
import { createBriefReader } from "./brief-reader.js";
import { resolvedRelationship } from "./brief-evidence.js";

const explanations = new Map([
  ["baseline", "This report qualified under the standard ranking rules."],
  ["protected", "The selection policy reserved a place for this report."],
  ["discovery", "This report was selected for exploration."],
  ["preference_promotion", "Your local preferences moved this report into the selection."]
]);

export function recommendationExplanation(entry) {
  const reason = entry.selectedByReader ? "" : entry.selectionReason;
  const relation = resolvedRelationship(entry.semanticEvent);
  const hint = relation === "Possible overlap" ? relation
    : entry.semanticEvent?.relation === "contradiction" || (!entry.semanticEvent && entry.item?.knowledgeDelta === "contradiction") ? "Conflicting reports"
    : entry.item?.evidenceState === "unverified" ? "Unverified evidence"
    : reason === "discovery" ? "Exploration"
    : reason === "preference_promotion" ? "Local preferences" : "";
  const message = entry.selectedByReader ? "You added this report from Inbox."
    : explanations.get(reason) || "The original selection reason is unavailable.";
  return { hint, message };
}

export function createTimelineContent({
  api,
  QUOTE_TEXT_COLLAPSE_CHARACTERS, QUOTE_TEXT_COLLAPSE_LINES, SOURCE_TEXT_COLLAPSE_CHARACTERS, SOURCE_TEXT_COLLAPSE_LINES, buildAIDetectionControls, buildActions, buildForegroundRecaptureOffer, buildMedia, buildMediaRecaptureButton, buildSourceIcon, buildTimelineContentContextAnchor, closeTimelineContentContextDrawer, formatDate, humanize, initials, mediaRecaptureReasonForEntry, getPostScreenshotUI, safeMediaUrl, safeSourceUrl, sourceDescriptor, sourceIdentity, sourceLabel, state, syncTimelineContentContextTabs
}) {
  const postHeaderContexts = new WeakMap();
  const briefHelpers = {
    api, formatDate, sourceLabel,
    isOnTimeline: entry => state.timelineItems?.some(item => item.id === entry.id && item.evidenceKey === entry.evidenceKey)
  };

  function buildCapturedAd(entry) {
    const card = document.createElement("article");
    card.className = "presentable-item";
    const bar = document.createElement("div");
    bar.className = "item-presentation-toolbar";
    const label = document.createElement("strong");
    label.textContent = entry.evidence.presentation.adEvidence.label;
    bar.append(buildSourceIcon(entry.source), label);
    const url = safeSourceUrl(entry.evidence.permalink, entry.source);
    if (url) {
      const link = document.createElement("a");
      link.href = url;
      link.target = "_blank";
      link.rel = "noopener noreferrer";
      link.textContent = "Open post";
      bar.append(link);
    }
    const button = document.createElement("button");
    button.type = "button";
    button.className = "secondary-button";
    button.textContent = "Generate AI brief";
    const status = document.createElement("div");
    status.setAttribute("role", "status");
    const source = buildSourceCard(entry);
    let brief;
    button.addEventListener("click", async () => {
      if (button.disabled) return;
      if (!brief) {
        button.disabled = true;
        button.textContent = "Generating…";
        status.textContent = "";
        try {
          const { item } = await api("/api/ads/evaluate", { method: "POST", body: { id: entry.id } });
          brief = buildBrief({ ...entry, item });
          brief.hidden = true;
          card.append(brief);
        } catch (error) {
          status.textContent = error.message;
          button.textContent = "Retry AI brief";
          return;
        } finally {
          button.disabled = false;
        }
      }
      brief.hidden = !brief.hidden;
      source.hidden = !brief.hidden;
      button.textContent = brief.hidden ? "Show AI brief" : "Switch to source";
    });
    bar.append(button);
    card.append(bar, status, source);
    return card;
  }

  function buildTimelineItem(entry, { contentContext = true } = {}) {
    if (entry.id?.startsWith("ad:")) return buildCapturedAd(entry);
    if (entry.semanticEvent?.relation === "duplicate_report") return buildCollapsedDuplicate(entry, { contentContext });
    const item = buildExpandedTimelineItem(entry);
    return contentContext ? buildTimelineContentContextAnchor(entry, item) : item;
  }

  function buildCollapsedDuplicate(entry, { contentContext = true } = {}) {
    const container = document.createElement("article");
    container.className = "presentable-item semantic-duplicate-item";
    const summary = document.createElement("div");
    summary.className = "semantic-duplicate-summary";
    const copy = document.createElement("div");
    const label = document.createElement("span");
    label.className = "semantic-duplicate-label";
    label.textContent = "Cross-author semantic duplicate";
    const claim = document.createElement("strong");
    claim.textContent = entry.semanticEvent.canonicalClaim || entry.item?.whatChanged || "Same reported event";
    const provenance = document.createElement("small");
    provenance.textContent = [sourceLabel(entry.source), entry.item?.author, `${entry.semanticEvent.reportCount || 2} reports in this event`].filter(Boolean).join(" \u00b7 ");
    copy.append(label, claim, provenance);
    const toggle = document.createElement("button");
    toggle.type = "button";
    toggle.className = "secondary-button semantic-duplicate-toggle";
    toggle.textContent = "Show report";
    toggle.setAttribute("aria-expanded", "false");
    const expandedReport = buildExpandedTimelineItem(entry);
    const report = contentContext ? buildTimelineContentContextAnchor(entry, expandedReport) : expandedReport;
    report.classList.add("semantic-duplicate-report", "hidden");
    toggle.addEventListener("click", () => {
      const expanded = toggle.getAttribute("aria-expanded") === "true";
      if (expanded && state.timelineContentContextActiveID === entry.id) {
        closeTimelineContentContextDrawer({ clearActive: true, focusTrigger: false });
      }
      toggle.setAttribute("aria-expanded", String(!expanded));
      toggle.textContent = expanded ? "Show report" : "Hide report";
      report.classList.toggle("hidden", expanded);
      container.classList.toggle("is-report-expanded", !expanded);
      syncTimelineContentContextTabs();
    });
    summary.append(copy, toggle);
    container.append(summary, report);
    return container;
  }

  function buildExpandedTimelineItem(entry) {
    const container = document.createElement("article");
    container.className = "presentable-item";
    const toolbar = document.createElement("div");
    toolbar.className = "item-presentation-toolbar";
    const signalSlot = document.createElement("span");
    signalSlot.className = "item-signal-slot";
    const ai = buildAIDetectionControls(entry);
    const platform = buildSourceIcon(entry.source);
    signalSlot.append(ai.badge);
    const toggle = document.createElement("button");
    toggle.type = "button";
    toggle.className = "presentation-toggle";
    const brief = createBriefReader(entry, briefHelpers);
    const source = buildSourceCard(entry);
    const byline = source.querySelector(":scope > header > div > strong");
    const header = source.querySelector(":scope > header");
    const avatar = header.querySelector(".source-layout-badge");
    const defaultBadge = avatar?.textContent;
    header.classList.add("reading-byline");
    const position = document.createComment("Source byline");
    header.before(position);
    container.classList.add("reading-post");
    container.dataset.freshness = source.dataset.freshness;
    const actions = buildActions(entry);
    let layout = entry.evidence && state.bootstrap?.settings?.defaultPresentation !== "brief" ? "source" : "brief";
    const render = (requested = false) => {
      const sourceActive = layout === "source" && Boolean(entry.evidence);
      if (sourceActive) {
        position.after(header);
        header.after(ai.details);
        source.after(toolbar);
      } else {
        toolbar.prepend(header);
        container.prepend(toolbar, ai.details);
      }
      toolbar.classList.toggle("source-tools", sourceActive);
      if (avatar) {
        const author = entry.evidence?.author || entry.item?.author;
        avatar.textContent = sourceActive || !author ? defaultBadge : initials(author);
      }
      toolbar.classList.toggle("brief-toolbar", !sourceActive);
      source.classList.toggle("hidden", !sourceActive);
      brief.render(!sourceActive, requested);
      toggle.textContent = sourceActive ? "Brief" : "Source";
      toggle.disabled = !entry.evidence;
      toggle.title = toggle.disabled ? "Source layout unavailable"
        : sourceActive ? "Switch to Brief" : "Switch to Source layout";
      toggle.setAttribute("aria-label", toggle.title);
    };
    toggle.addEventListener("click", () => {
      const top = toggle.getBoundingClientRect().top;
      layout = layout === "source" ? "brief" : "source";
      render(true);
      toggle.focus({ preventScroll: true });
      const shift = toggle.getBoundingClientRect().top - top;
      if (Math.abs(shift) >= 1) window.scrollBy({ top: shift, behavior: "instant" });
    });
    const presentationActions = document.createElement("div");
    presentationActions.className = "item-presentation-actions";
    const overflow = getPostScreenshotUI().createMenu(entry);
    const trigger = overflow.querySelector("button");
    const panel = overflow.querySelector(".post-screenshot-menu-list");
    // The combined panel also contains form controls and disclosures.
    trigger.setAttribute("aria-haspopup", "dialog");
    trigger.textContent = "•••";
    panel.setAttribute("role", "dialog");
    panel.setAttribute("aria-label", "Post options");
    for (const item of panel.querySelectorAll('[role="menuitem"]')) item.removeAttribute("role");
    for (const button of actions.querySelectorAll(".feedback-actions > button[aria-pressed]")) {
      if (button.textContent === "More like this") button.textContent = "More";
      if (button.textContent === "Less like this") button.textContent = "Less";
    }
    const options = actions.querySelector(".post-options");
    if (options) {
      panel.append(...Array.from(options.children).slice(1));
      options.remove();
    }
    if (ai.badge.classList.contains("ai-origin-neutral")) {
      panel.append(ai.badge);
      ai.badge.addEventListener("click", () => {
        trigger.click();
        trigger.focus();
      });
    }
    presentationActions.append(toggle, overflow);
    toolbar.append(signalSlot);
    container.append(toolbar);
    container.append(ai.details);
    const explanation = document.createElement("details");
    explanation.className = "recommendation-why";
    const key = entry.id + "|selection-reason";
    explanation.open = state.expandedTimelineText.has(key);
    explanation.addEventListener("toggle", () => {
      if (!explanation.isConnected) return;
      if (explanation.open) state.expandedTimelineText.add(key);
      else state.expandedTimelineText.delete(key);
    });
    const summary = document.createElement("summary");
    const { hint, message } = recommendationExplanation(entry);
    summary.textContent = hint ? "Why this? · " + hint : "Why this?";
    explanation.append(summary, message);
    byline.append(platform);
    header.append(explanation, presentationActions);
    container.append(brief.shell, source, actions);
    render();
    return container;
  }

  // Ads retain the independent explicit Generate AI brief workflow.
  function buildBrief(entry) {
    const item = entry.item ?? {};
    const brief = document.createElement("div");
    brief.className = "item-layout-view";
    const badge = document.createElement("span");
    badge.className = "evidence-badge";
    badge.textContent = entry.semanticEvent?.unresolved
      ? [humanize(item.evidenceState), "Possible overlap"].filter(Boolean).join(" · ")
      : [humanize(item.evidenceState), `${Math.round((item.confidence ?? 0) * 100)}%`, humanize(item.knowledgeDelta)].filter(Boolean).join(" · ");
    const title = document.createElement("h3");
    title.textContent = item.whatChanged;
    const why = document.createElement("details");
    why.className = "why-it-matters";
    const implication = document.createElement("summary");
    implication.textContent = "Why it may matter · AI interpretation";
    why.hidden = !item.whyItMatters;
    why.append(implication, item.whyItMatters || "");
    const provenance = document.createElement("p");
    provenance.className = "provenance";
    provenance.textContent = [sourceLabel(entry.source), item.author, item.publishedAt ? formatDate(item.publishedAt) : null].filter(Boolean).join(" · ");
    brief.append(badge, title, why, provenance);
    return brief;
  }

  function buildSourceCard(entry) {
    const evidence = entry.evidence ?? {};
    const item = entry.item ?? {};
    const source = entry.source;
    const descriptor = sourceDescriptor(source) || {};
    const card = document.createElement("div");
    card.className = `source-layout-card source-${source}`;
    const header = document.createElement("header");
    const avatar = buildAvatar(evidence.avatarUrl, source, evidence.author || item.author);
    const identity = document.createElement("div");
    const author = document.createElement("strong");
    const parsed = sourceIdentity(evidence.author || item.author, source);
    author.textContent = parsed.displayName;
    const context = document.createElement("span");
    const presentation = evidence.presentation ?? {};
    const headerContext = {
      publishedAt: evidence.publishedAt || item.publishedAt,
      timestampText: presentation.timestampText,
      connectionDegree: presentation.connectionDegree,
      secondary: parsed.secondary,
    };
    context.textContent = postHeaderContext(headerContext)
      || formatDate(evidence.publishedAt || item.publishedAt);
    identity.append(author);
    if (presentation.headline) {
      const headline = document.createElement("span");
      headline.className = "source-layout-headline";
      headline.textContent = presentation.headline;
      identity.append(headline);
    }
    if (context.textContent) identity.append(context);
    header.append(avatar, identity);
    applyPostFreshness(card, {
      publishedAt: evidence.publishedAt || item.publishedAt,
      timestampText: presentation.timestampText || parsed.secondary,
    });
    postHeaderContexts.set(card, { context, value: headerContext });

    if (descriptor.socialContextPlacement === "above" && presentation.socialContext) {
      const social = document.createElement("div");
      social.className = "source-social-context-above";
      const socialAvatarUrl = safeMediaUrl(presentation.socialContextAvatarUrl);
      if (socialAvatarUrl) {
        const socialAvatar = document.createElement("img");
        socialAvatar.src = socialAvatarUrl;
        socialAvatar.alt = "";
        socialAvatar.loading = "lazy";
        socialAvatar.referrerPolicy = "no-referrer";
        social.append(socialAvatar);
      }
      const socialCopy = document.createElement("span");
      socialCopy.textContent = presentation.socialContext;
      social.append(socialCopy);
      card.append(social);
    }
    card.append(header);

    const content = document.createElement("div");
    content.className = `source-layout-content source-${descriptor.presentationStyle || "social"}-content`;
    if (descriptor.socialContextPlacement !== "above" && presentation.socialContext) {
      const social = document.createElement("p");
      social.className = "source-social-context-content";
      social.textContent = presentation.socialContext;
      content.append(social);
    }
    const hasCapturedContent = typeof evidence.text === "string"
      || (Array.isArray(evidence.media) && evidence.media.length > 0)
      || (Array.isArray(evidence.attachments) && evidence.attachments.length > 0)
      || (evidence.quotedPost && Object.keys(evidence.quotedPost).length > 0);
    const sourceText = hasCapturedContent ? evidence.text : item.whatChanged;
    if (typeof sourceText === "string" && sourceText.trim()) {
      content.append(buildExpandableText(sourceText, {
        characterLimit: SOURCE_TEXT_COLLAPSE_CHARACTERS,
        lineLimit: SOURCE_TEXT_COLLAPSE_LINES,
        label: "post",
        expansionKey: entry.id ? `${entry.id}|post` : null,
      }));
    }
    const quote = buildQuotedPost(evidence.quotedPost, source, entry.id ? `${entry.id}|quote` : null, entry);
    if (quote) content.append(quote);
    if (content.children.length) card.append(content);
    const attachments = buildAttachments(evidence.attachments, source);
    if (attachments) card.append(attachments);
    const nativePostUrl = safeSourceUrl(item.sourceUrl || evidence.permalink, source);
    const media = buildMedia(evidence.media, source, evidence.contentKind, nativePostUrl, entry);
    if (media) card.append(media);
    const recaptureReason = mediaRecaptureReasonForEntry(entry);
    const missingMedia = primaryMediaMissing(evidence, source);
    const videos = evidence.media?.filter(m => ["video", "video_poster"].includes(m.kind)) ?? [];
    const perAsset = videos.some(m => m.videoConflict || m.videoIdentity?.recoveryVersion === 1 && safeMediaUrl(m.posterUrl || m.url));
    if (!perAsset && videos.length < 2 && (recaptureReason === "unresolved_video" || missingMedia)) {
      const unavailable = document.createElement("div");
      unavailable.className = "source-layout-media-unavailable";
      const message = document.createElement("span");
      message.textContent = recaptureReason === "unresolved_video"
        ? "Video playback was not captured."
        : "Media was present at the source but unavailable in this captured view.";
      if (source === "instagram" && evidence.mediaRecovery?.reason === "playback_error"
        && evidence.mediaRecovery.outcome === "unavailable") {
        message.textContent = "Video refresh failed. No playable link was found.";
      }
      unavailable.append(message);
      if (nativePostUrl && !entry.id?.startsWith("ad:")) {
        unavailable.append(state.foregroundRecaptureOffers.has(entry.id) && state.bootstrap?.collectionRuntime?.effective !== "headless"
          ? buildForegroundRecaptureOffer(entry)
          : buildMediaRecaptureButton(entry, recaptureReason));
      } else {
        if (!nativePostUrl) message.textContent += " The native post link was not captured.";
      }
      card.append(unavailable);
    }
    const engagement = buildEngagement(evidence.engagement, source);
    if (engagement) card.append(engagement);
    return card;
  }

  function applyPostFreshness(card, value) {
    const result = classifyPostFreshness(value);
    card.dataset.freshness = result.key;
    if (Number.isFinite(result.referenceAt)) card.dataset.freshnessReferenceAt = String(result.referenceAt);
    else delete card.dataset.freshnessReferenceAt;
    const item = card.closest(".presentable-item");
    if (item) item.dataset.freshness = result.key;
  }

  function refreshVisiblePostFreshness() {
    const now = Date.now();
    for (const card of document.querySelectorAll(".source-layout-card[data-freshness]")) {
      applyPostFreshness(card, { referenceAt: Number(card.dataset.freshnessReferenceAt), now });
      const header = postHeaderContexts.get(card);
      if (header && Number.isFinite(Number(card.dataset.freshnessReferenceAt))) {
        header.context.textContent = postHeaderContext({
          ...header.value,
          referenceAt: Number(card.dataset.freshnessReferenceAt),
          now,
        });
      }
    }
  }

  function buildAvatar(url, source, author) {
    if (safeMediaUrl(url)) {
      const image = document.createElement("img");
      image.className = "source-layout-avatar";
      image.src = url;
      image.alt = "";
      image.loading = "lazy";
      image.referrerPolicy = "no-referrer";
      image.addEventListener("error", () => image.replaceWith(buildAvatar(null, source, author)), { once: true });
      return image;
    }
    const fallback = document.createElement("span");
    fallback.className = "source-layout-badge";
    const descriptor = sourceDescriptor(source);
    fallback.textContent = descriptor?.avatarFallback === "source_icon"
      ? (descriptor.iconText || sourceLabel(source).slice(0, 1))
      : initials(author);
    return fallback;
  }

  function buildQuotedPost(value, source, expansionKey = null, entry = null) {
    const text = typeof value?.text === "string" ? value.text : "";
    const media = buildMedia(value?.media, source, value?.contentKind, safeSourceUrl(value?.permalink, source), entry, "quote");
    if (!text.trim() && !media) return null;
    const quote = document.createElement("section");
    quote.className = "source-quote-card";
    const header = document.createElement("header");
    const avatar = buildAvatar(value.avatarUrl, source, value.author);
    const identity = document.createElement("div");
    const author = document.createElement("strong");
    author.textContent = value.author || "Quoted source";
    const timestamp = document.createElement("span");
    timestamp.textContent = formatDate(value.publishedAt);
    identity.append(author, timestamp);
    header.append(avatar, identity);
    quote.append(header);
    if (text.trim()) {
      quote.append(buildExpandableText(text, {
        characterLimit: QUOTE_TEXT_COLLAPSE_CHARACTERS,
        lineLimit: QUOTE_TEXT_COLLAPSE_LINES,
        label: "quoted post",
        expansionKey,
      }));
    }
    if (media) quote.append(media);
    return quote;
  }

  function buildExpandableText(value, { characterLimit, lineLimit, label, expansionKey = null }) {
    const wrapper = document.createElement("div");
    wrapper.className = "expandable-text";
    const text = document.createElement("p");
    text.className = "expandable-text-copy";
    text.textContent = value || "";
    wrapper.append(text);

    const logicalLines = text.textContent.split(/\r?\n/).length;
    if (text.textContent.length <= characterLimit && logicalLines <= lineLimit) return wrapper;

    const initiallyExpanded = expansionKey && state.expandedTimelineText.has(expansionKey);
    text.classList.toggle("is-collapsed", !initiallyExpanded);
    text.style.setProperty("--collapse-lines", String(lineLimit));
    const toggle = document.createElement("button");
    toggle.type = "button";
    toggle.className = "content-expander";
    toggle.textContent = initiallyExpanded ? "Show less" : "Show more";
    toggle.setAttribute("aria-expanded", String(Boolean(initiallyExpanded)));
    toggle.setAttribute("aria-label", `${initiallyExpanded ? "Show less" : "Show more"} ${label} text`);
    toggle.addEventListener("click", () => {
      const expanded = toggle.getAttribute("aria-expanded") === "true";
      text.classList.toggle("is-collapsed", expanded);
      toggle.setAttribute("aria-expanded", String(!expanded));
      toggle.setAttribute("aria-label", `${expanded ? "Show more" : "Show less"} ${label} text`);
      toggle.textContent = expanded ? "Show more" : "Show less";
      if (expansionKey) {
        if (expanded) state.expandedTimelineText.delete(expansionKey);
        else state.expandedTimelineText.add(expansionKey);
      }
    });
    wrapper.append(toggle);
    return wrapper;
  }

  function buildAttachments(values, source) {
    const attachments = (Array.isArray(values) ? values : [])
      .map((value) => ({ ...value, safeUrl: safeMediaUrl(value.url) }))
      .filter((value) => value.safeUrl && value.title)
      .slice(0, 3);
    if (!attachments.length) return null;
    const list = document.createElement("div");
    list.className = "source-layout-attachments";
    for (const value of attachments) {
      const link = document.createElement("a");
      link.className = "source-layout-attachment";
      link.href = value.safeUrl;
      link.target = "_blank";
      link.rel = "noopener noreferrer";
      const imageUrl = safeMediaUrl(value.imageUrl);
      if (imageUrl) {
        const image = document.createElement("img");
        image.src = imageUrl;
        image.alt = "";
        image.loading = "lazy";
        image.referrerPolicy = "no-referrer";
        link.append(image);
      } else {
        const fallback = document.createElement("span");
        fallback.className = "source-layout-attachment-fallback";
        fallback.textContent = sourceDescriptor(source)?.iconText || sourceLabel(source).slice(0, 1);
        link.append(fallback);
      }
      const copy = document.createElement("span");
      copy.className = "source-layout-attachment-copy";
      const title = document.createElement("strong");
      title.textContent = value.title;
      copy.append(title);
      const subtitle = [value.subtitle, value.detail].filter(Boolean).join(" · ");
      if (subtitle) {
        const detail = document.createElement("span");
        detail.textContent = subtitle;
        copy.append(detail);
      }
      const domain = document.createElement("small");
      domain.textContent = value.domain || value.actionLabel || "Open attachment";
      copy.append(domain);
      link.append(copy);
      list.append(link);
    }
    return list;
  }

  function buildEngagement(value, source) {
    if (!value || typeof value !== "object") return null;
    const definitions = (sourceDescriptor(source)?.engagementMetrics ?? [])
      .map((metric) => [metric.key, metric.icon]);
    const available = definitions.filter(([key]) => value[key]);
    if (!available.length) return null;
    const footer = document.createElement("footer");
    footer.className = "source-layout-engagement";
    for (const [key, icon] of available) {
      const metric = document.createElement("span");
      metric.textContent = `${icon} ${value[key]}`;
      footer.append(metric);
    }
    return footer;
  }

  return {
    buildTimelineItem, buildCollapsedDuplicate, buildExpandedTimelineItem, buildBrief, buildSourceCard, applyPostFreshness, refreshVisiblePostFreshness, buildAvatar, buildQuotedPost, buildExpandableText, buildAttachments, buildEngagement
  };
}
