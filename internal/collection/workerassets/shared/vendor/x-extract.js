// This PoC collector reuses the real adapter; it is not the production admission pipeline.
(() => {
  const primitives = globalThis.AkuCapturePrimitives;
  if (!primitives) throw new Error('Shared capture primitives were not loaded.');
  const compactText = value => String(typeof value === 'object' && value !== null
    ? value.innerText ?? value.textContent ?? '' : value ?? '').replace(/\s+/g, ' ').trim();
  const normalizeHttpUrl = value => {
    if (typeof value !== 'string' || !value.trim()) return null;
    try { const u = new URL(value, location.href); return /^https?:$/.test(u.protocol) ? u.href : null; }
    catch { return null; }
  };
  const normalizeAuthoredUrl = value => {
    if (typeof value !== 'string' || value.length > 4096) return null;
    try {
      const url = new URL(value, location.href);
      if (url.protocol !== 'https:' || url.username || url.password || url.port) return null;
      url.hash = '';
      return url.href.length <= 2048 ? url.href : null;
    } catch { return null; }
  };
  function authoredLinks(root, quote) {
    if (!root || quote?.contains(root)) return [];
    const links = [], seen = new Set();
    for (const anchor of root.querySelectorAll('a[href]')) {
      if (quote?.contains(anchor) || anchor.closest?.('[data-testid="quoteTweet"]')) continue;
      const href = normalizeAuthoredUrl(anchor.href || anchor.getAttribute?.('href') || '');
      if (!href || seen.has(href)) continue;
      seen.add(href);
      links.push({ text: compactText(anchor.innerText || anchor.textContent).slice(0, 300), href });
      if (links.length >= 20) break;
    }
    return links;
  }
  const structuredText = primitives.structuredText;
  const helpers = { compactText, structuredText, normalizeHttpUrl, uniqueElements: values => [...new Set(values)] };
  const expansionStates = new WeakMap();
  async function expandDetail(adapter, container) {
    if (globalThis.AkuWorkerCapturePolicy?.allowContentExpansion !== true) return;
    if (primitives.detectXAccessChallenge(document, location)) return;
    const quote = adapter.findQuotedRoot(container);
    const identity = adapter.resolveIdentity?.(container, quote);
    if (identity && identity.status !== 'identified') return;
    const ownLink = identity?.permalink ?? [...container.querySelectorAll('time')]
      .find(t => !quote?.contains(t))?.closest('a[href]')?.href;
    const detailPermalink = canonical(location.href);
    if (location.hostname === 'x.com' && (!detailPermalink || detailPermalink !== canonical(ownLink))) return;
    if (expansionStates.has(container)) return;
    const expansion = await primitives.expandContent({ container, adapter, readText: root => adapter.extractText(root, helpers),
      expectedPermalink: ownLink, requireExactXPermalink: true,
      route: () => location.href, deadlineAt: globalThis.AkuWorkerCapturePolicy?.deadlineAt ?? Infinity });
    const state = expansion.state === 'expanded_no_restore_control' ? 'expanded'
      : expansion.state === 'route_changed' ? 'navigation_changed'
      : expansion.state === 'no_collapse_observed' ? 'visible_text_no_collapse_control' : expansion.state;
    expansionStates.set(container, state);
  }
  const canonical = primitives.canonicalizeXPermalink;
  function findMedia(adapter, container, excludeRoot = null) {
    const policy = globalThis.AkuBoundedCapturePolicy;
    if (typeof policy?.extractXDOMMedia !== 'function') throw new Error('Shared X DOM media collector was not loaded.');
    const result = policy.extractXDOMMedia(container, adapter, { excludeRoot });
    return result.media.map((item, index) => ({ ...item,
      kind: item.kind === 'video' ? 'video_poster' : item.kind,
      ...result.observations[index],
    }));
  }
  function mediaEvidence(media, expected) {
    const expectedWithoutUrl = expected.filter(kind => !media.some(m => kind === 'video' ? m.kind === 'video_poster' : m.kind === kind));
    return { status: expectedWithoutUrl.length ? 'missing_expected_url' : media.length ? 'observed_urls_partial' : 'no_media_observed',
      expectedWithoutUrl, notReady: media.filter(m => !m.loaded).length };
  }
  function xDOMShadow(sample) {
    const diagnostic = globalThis.AkuXDOMShadow?.assess(sample);
    return diagnostic ? { sharedDOMShadow: diagnostic } : {};
  }
  function explicitHomeFeedEmpty() {
    const empty = document.querySelector('main [data-testid="primaryColumn"] [data-testid="emptyState"]');
    if (!empty?.checkVisibility?.({ visibilityProperty: true, opacityProperty: true })) return false;
    const box = empty.getBoundingClientRect();
    return box.width > 0 && box.height > 0 && box.bottom > 0 && box.top < innerHeight &&
      box.right > 0 && box.left < innerWidth && /^(?:No posts yet|No posts to show)[.!]?$/i.test(compactText(empty));
  }
  function challengeSnapshot(adapter, challenge) {
    return {
      adapterVersion: adapter.version,
      visibility: document.visibilityState,
      url: location.href,
      title: document.title,
      candidateCount: 0,
      discoveryStrategy: 'access_challenge',
      rejected: 0,
      rejectionReasons: { missing_identity: 0, ambiguous_identity: 0, missing_author: 0, empty_evidence: 0 },
      posts: [],
      scroll: { y: scrollY, height: document.scrollingElement?.scrollHeight ?? null,
        viewportWidth: innerWidth, viewportHeight: innerHeight },
      loginRequired: false,
      challengeDetected: true,
      challengeCategory: challenge.category,
      challengeMessage: challenge.message,
      ...xDOMShadow({ access: 'challenge_required' }),
      documentReady: document.readyState === 'complete',
      authenticatedUiObserved: false,
    };
  }
  globalThis.AkuWorkerExtractor = {
    clickQuote(primaryId) {
      if (primitives.detectXAccessChallenge(document, location)) return false;
      const adapter = globalThis.AkuSourceAdapters.get('x');
      for (const container of adapter.discoverCandidates(helpers).candidates) {
        const quote = adapter.findQuotedRoot(container);
        if (!quote) continue;
        const identity = adapter.resolveIdentity?.(container, quote);
        if (identity && identity.permalink?.match(/\/status\/(\d+)$/)?.[1] !== primaryId) continue;
        const quoteIdentity = adapter.resolveIdentity?.(quote, undefined, true);
        if (quoteIdentity?.status === 'conflicting' || quoteIdentity?.permalink?.match(/\/status\/(\d+)$/)?.[1] === primaryId) continue;
        const ownIds = [...container.querySelectorAll('time')].filter(t => !quote.contains(t))
          .map(t => canonical(t.closest('a[href]')?.href)?.match(/\/status\/(\d+)/)?.[1]).filter(Boolean);
        if (new Set(ownIds).size !== 1 || ownIds[0] !== primaryId) continue;
        if (quote.getAttribute('role') !== 'link' && quote.getAttribute('data-testid') !== 'quoteTweet') return false;
        quote.click();
        return true;
      }
      return false;
    },
    async collect() {
      const adapter = globalThis.AkuSourceAdapters.get('x');
      const challenge = primitives.detectXAccessChallenge(document, location);
      if (challenge) return challengeSnapshot(adapter, challenge);
      for (const container of adapter.discoverCandidates(helpers).candidates) {
        const box = container.getBoundingClientRect();
        if (box.height > 0 && box.bottom > 0 && box.top < innerHeight) {
          const currentChallenge = primitives.detectXAccessChallenge(document, location);
          if (currentChallenge) return challengeSnapshot(adapter, currentChallenge);
          await expandDetail(adapter, container);
          const afterExpansionChallenge = primitives.detectXAccessChallenge(document, location);
          if (afterExpansionChallenge) return challengeSnapshot(adapter, afterExpansionChallenge);
        }
      }
      const challengeBeforeDiscovery = primitives.detectXAccessChallenge(document, location);
      if (challengeBeforeDiscovery) return challengeSnapshot(adapter, challengeBeforeDiscovery);
      const discovery = adapter.discoverCandidates(helpers);
      const capturedAt = new Date().toISOString();
      let rejected = 0;
      const rejectionReasons = { missing_identity: 0, ambiguous_identity: 0, missing_author: 0, empty_evidence: 0 };
      const posts = discovery.candidates.filter(container => {
        const box = container.getBoundingClientRect();
        return box.height > 0 && box.bottom > 0 && box.top < innerHeight;
      }).flatMap(container => {
        const quote = adapter.findQuotedRoot(container);
        const times = [...container.querySelectorAll('time')].filter(t => !quote?.contains(t));
        const urls = [...new Set(times.map(t => canonical(t.closest('a[href]')?.href)).filter(Boolean))];
        const legacyIdentity = primitives.resolvePrimaryIdentity({ permalinks: urls });
        const sharedIdentity = adapter.resolveIdentity?.(container, quote);
        const identity = sharedIdentity ?? legacyIdentity;
        const author = adapter.findAuthor(container, helpers);
        if (identity.status !== 'identified' || !author) {
          rejected++;
          rejectionReasons[identity.status === 'missing' ? 'missing_identity'
            : identity.status !== 'identified' ? 'ambiguous_identity' : 'missing_author']++;
          return [];
        }
        const permalink = identity.permalink;
        const id = permalink.match(/\/status\/(\d+)$/)[1];
        const selectedTextRoot = container.querySelector(adapter.contentRootSelector);
        const textRoots = [...(container.querySelectorAll?.(adapter.contentRootSelector) || [])];
        if (!textRoots.length && selectedTextRoot) textRoots.push(selectedTextRoot);
        const primaryTextRoot = adapter.resolveContentRoot?.(container) ?? textRoots.find(root => !quote?.contains(root)) ?? null;
        const text = primaryTextRoot
          ? adapter.extractText(primaryTextRoot, helpers)
          : quote ? '' : adapter.extractText(container, helpers);
        const links = authoredLinks(primaryTextRoot, quote);
        const semantics = adapter.extractSemantics(container, helpers);
        const presentation = adapter.extractPresentation?.(container, helpers) || {};
        const timestamp = adapter.extractTimestamp?.(container, { permalink, capturedAt });
        if (timestamp) {
          presentation.timestampSource = timestamp.source;
          presentation.timestampEstimated = timestamp.estimated;
          presentation.timestampPrecision = timestamp.precision;
          if (timestamp.text) presentation.timestampText = timestamp.text;
          if (timestamp.estimated) presentation.timestampCapturedAt = capturedAt;
        }
        if (sharedIdentity) {
          presentation.primaryIdentity = sharedIdentity;
          presentation.permalinkSource = sharedIdentity.source;
        }
        const avatar = adapter.findAvatar(container, { ...helpers, quotedRoot: quote });
        const media = findMedia(adapter, container, quote);
        const mediaExpected = adapter.mediaAcquisition.detectExpectedKinds(container, { ...helpers, excludeRoot: quote });
        const quotedPost = adapter.extractQuotedPost(container, { ...helpers, capturedAt, findMedia: root => findMedia(adapter, root) });
        const textCollapsed = Boolean(primitives.findExpansionButton(container, adapter, 'more'));
        if (quotedPost) {
          const quoteIdentity = quotedPost.identityConflictReason
            ? { permalink: null, status: 'conflicting_identity', provenance: null,
                evidence: { conflictReason: quotedPost.identityConflictReason } }
            : globalThis.AkuXWorkerQuoteIdentity.resolve(container, id, quotedPost.permalink);
          quotedPost.permalink = quoteIdentity.permalink;
          quotedPost.identityStatus = quoteIdentity.status;
          quotedPost.identityProvenance = quoteIdentity.provenance;
          quotedPost.identityEvidence = quoteIdentity.evidence;
          semantics.parentPermalink = quoteIdentity.permalink;
          quotedPost.mediaExpected = [...new Set(adapter.mediaAcquisition.detectExpectedKinds(quote, helpers))];
          quotedPost.mediaEvidence = mediaEvidence(quotedPost.media, quotedPost.mediaExpected);
          quotedPost.textCollapsed = Boolean(primitives.findExpansionButton(quote, adapter, 'more'));
          quotedPost.textStatus = quotedPost.textCollapsed ? 'requires_permalink_capture' : 'visible_text_no_collapse_control';
          quotedPost.textCompleteness = primitives.textCompleteness({ collapsed: quotedPost.textCollapsed, textStatus: quotedPost.textStatus });
        }
        let replyDOM;
        const directContext = typeof adapter.extractDirectContext === 'function'
          ? adapter.extractDirectContext(container, {
            ...helpers, permalink, quotedPost, recordReplyDOM: value => { replyDOM = value; },
          }) : [];
        if (!text && !media.length && !mediaExpected.length &&
            !(quote && (!sharedIdentity || !adapter.captureReadinessRejections(container, helpers)))) {
          rejected++;
          rejectionReasons.empty_evidence++;
          return [];
        }
        const post = { id, permalink, author, avatar,
          text, publishedAt: timestamp ? timestamp.publishedAt : times.find(t => canonical(t.closest('a[href]')?.href) === permalink)?.dateTime || null,
          ...semantics, presentation, links, media, mediaExpected: [...new Set(mediaExpected)], mediaEvidence: mediaEvidence(media, [...new Set(mediaExpected)]),
          directContext: Array.isArray(directContext) ? directContext.slice(0, 8) : [],
          ...(replyDOM ? { replyDOM } : {}),
          avatarEvidenceKeys: [`x:status:${id}`,
            globalThis.AkuXMediaEvidence?.avatarKeyFromContainer?.(container, quote)].filter(Boolean).slice(0, 2),
          quotedPostObserved: Boolean(quote),
          quotedPost, textCollapsed,
          identityComparison: { legacyDecision: legacyIdentity.status, sharedDecision: identity.status,
            agrees: legacyIdentity.permalink === permalink },
          textCompleteness: primitives.textCompleteness({ collapsed: textCollapsed,
            textStatus: expansionStates.get(container) || (textCollapsed ? 'requires_permalink_capture' : 'visible_text_no_collapse_control') }),
          textStatus: textCollapsed ? expansionStates.get(container) || 'requires_permalink_capture'
            : expansionStates.get(container) || 'visible_text_no_collapse_control',
          limitations: ['visible_dom_only', 'no_production_admission',
            ...(textCollapsed ? ['text_may_be_collapsed'] : []),
            ...(quotedPost?.textCollapsed ? ['quoted_text_may_be_collapsed'] : []),
            ...(quotedPost && !quotedPost.permalink ? ['quoted_identity_unresolved'] : []),
            ...(quotedPost?.mediaExpected.includes('video') || quotedPost?.media.some(m => m.kind === 'video_poster') ? ['quoted_video_stream_not_resolved'] : []),
            ...(mediaExpected.includes('video') ? ['video_stream_not_resolved'] : [])],
        };
        const qualityPolicy = globalThis.AkuCaptureQualityPolicy;
        if (qualityPolicy && typeof qualityPolicy.observeCandidateFacts !== 'function') throw new Error('Shared X candidate quality facts contract is unavailable.');
        if (qualityPolicy?.observeCandidateFacts) post.qualityFacts = {
          schema: 'aku.x.candidate-quality-facts.v1',
          ...qualityPolicy.observeCandidateFacts({container, adapter, candidate: {
            ...post, platformId: `x:status:${id}`, avatarUrl: avatar,
            media: media.map(item => ({...item, kind: item.kind === 'video_poster' ? 'video' : item.kind})),
          }}),
        };
        return [post];
      });
      const loginLink = Boolean(document.querySelector('a[href="/login"], a[href^="/i/flow/login"]'));
      const finalChallenge = primitives.detectXAccessChallenge(document, location);
      if (finalChallenge) return challengeSnapshot(adapter, finalChallenge);
      const visible = element => { const box = element.getBoundingClientRect();
        return box.height > 0 && box.bottom > 0 && box.top < innerHeight; };
      const structural = discovery.readinessCandidates ?? discovery.candidates;
      const loginRequired = adapter.loginRequired() || (!posts.length && location.pathname === '/home' && loginLink);
      const loading = Boolean(document.querySelector('[aria-busy="true"], .artdeco-loader, [data-test-id*="loading" i]'));
      const feedRoot = adapter.feedRootPresent?.() === true;
      const documentReady = document.readyState === 'complete';
      const authenticatedUiObserved = Boolean(document.querySelector('[data-testid="SideNav_AccountSwitcher_Button"]'));
      const url = new URL(location.href);
      const homeFeed = url.origin === 'https://x.com' && url.pathname === '/home' && !url.username && !url.password;
      const homeFeedLoading = homeFeed && (loading || Boolean(document.querySelector('main [data-testid="primaryColumn"] [role="progressbar"]')));
      const xHomeFeed = homeFeed ? { structuralCandidates: structural.length, loading: homeFeedLoading,
        explicitEmpty: documentReady && authenticatedUiObserved && !loginRequired && !homeFeedLoading &&
          feedRoot && !structural.length && !posts.length && explicitHomeFeedEmpty() } : undefined;
      const sharedIdentityActive = typeof globalThis.AkuXDOMShadow?.resolveIdentity === 'function';
      const visibleStructuralCandidateCount = structural.filter(visible).length;
      const baseReadiness = primitives.sourceReadinessState({
        loginRequired,
        visibleCandidateCount: sharedIdentityActive ? posts.length : discovery.candidates.filter(visible).length,
        visibleStructuralCandidateCount,
        loading,
        documentReady, candidateCount: discovery.candidates.length,
        structuralCandidateCount: structural.length, feedRootPresent: feedRoot,
      });
      const sourceReadiness = sharedIdentityActive ? adapter.assessReadiness?.({
        state: baseReadiness, visibleStructuralCandidateCount, feedRootPresent: feedRoot,
        documentReadyState: document.readyState, structuralCandidateCount: structural.length,
      })?.state ?? baseReadiness : baseReadiness;
      return { sourceReadiness, adapterVersion: adapter.version, visibility: document.visibilityState,
        url: location.href, title: document.title, candidateCount: discovery.candidates.length,
        discoveryStrategy: discovery.strategy, rejected, rejectionReasons, posts,
        scroll: { y: scrollY, height: document.scrollingElement?.scrollHeight ?? null, viewportWidth: innerWidth, viewportHeight: innerHeight },
        loginRequired,
        ...xDOMShadow({ adapter, candidates: structural, visible, loading, feedRoot,
          access: loginRequired ? 'login_required' : 'available' }),
        challengeDetected: false, documentReady, authenticatedUiObserved, xHomeFeed,
      };
    },
  };
})();
