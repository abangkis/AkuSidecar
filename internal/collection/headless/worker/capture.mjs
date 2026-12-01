import { applyQuoteRecovery, probeQuoteNavigation } from './quote-navigation.mjs';
import { canonicalSourceURL, captureError, toObservation, projectSourceReadiness, projectDOMShadow,
  projectLinkedInRecoveryBlockers, projectLinkedInPermalinkRecoveryFailures, projectLinkedInAnchorMismatchPolls,
  projectLinkedInAnchorGeometrySamples } from './observation.mjs';
import { sourceProvenance } from './provenance.mjs';
import { resolveStructuredMedia } from './structured-media.mjs';
import { resolveAdditionalSourceMedia, resolveInstagramNativeTarget, createInstagramVideoRecovery } from './additional-source-media.mjs';
import { photoRecaptureObservation } from './photo-recapture.mjs';
import { createXTextRecovery } from './x-text-recovery.mjs';
import { recoverHeadlessFreshness } from './headless-freshness.mjs';
import { sourceFreshnessContractFor } from './source-freshness-contract.mjs';
import { boundedCapturePolicyFor, xCandidateQualityPolicyFor, instagramCandidateQualityPolicyFor, linkedinCandidateQualityPolicyFor } from './capture-primitives.mjs';
import { finalizeXReplyEvidence, prepareXPassiveEvidence, resolveXPassiveEvidence } from './x-passive-evidence.mjs';
import { navigateSourcePage } from './navigation-diagnostic.mjs';

const MAX_CAPTURE_MS = 90000;
const MAX_SNAPSHOT_BYTES = 4 * 1024 * 1024;
const MAX_POST_EVIDENCE_BYTES = 6 * 1024 * 1024;
const sourceFrontiers = new Map();
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));

// Owner declarations, never request-supplied authority. X's guard covers one
// requested document; quote clicks and detail pages need a different owner proof.
export const NATIVE_CAPTURE_CAPABILITIES = Object.freeze({
  x: Object.freeze({contentExpansion: false, freshnessMutation: false,
    quoteNavigation: false, temporaryDetailPage: false,
    limitation: 'guarded_requested_document_only'}),
  instagram: Object.freeze({contentExpansion: true, freshnessMutation: true,
    quoteNavigation: false, temporaryDetailPage: true,
    limitation: 'attempt_owned_pages_and_pair_verification'}),
});

export function captureCapabilities(browser) {
  const declared = browser.captureCapabilities;
  const supports = key => declared ? declared[key] === true : true;
  return Object.freeze({
    contentExpansion: browser.backend !== 'browser_quiet_hidden' && supports('contentExpansion'),
    freshnessMutation: browser.backend !== 'browser_quiet_hidden' && supports('freshnessMutation'),
    quoteNavigation: supports('quoteNavigation'),
    temporaryDetailPage: supports('temporaryDetailPage') && typeof browser.createTemporaryPage === 'function',
  });
}

export function validateCapture(source, payload = {}) {
  if (!['x','facebook','instagram','linkedin'].includes(source)) throw captureError('unsupported_source', 'no headless collector for this source');
  if (!payload || typeof payload !== 'object' || Array.isArray(payload)) throw captureError('invalid_payload', 'payload must be a JSON object');
  const acquisitionRound = boundedInteger(payload.acquisitionRound ?? payload.round, 1, 1, 2, 'acquisitionRound');
  const home = {x:'https://x.com/home',facebook:'https://www.facebook.com/',instagram:'https://www.instagram.com/',linkedin:'https://www.linkedin.com/feed/'}[source];
  const rawPageUrl = payload.pageUrl;
  let pageUrl = null;
  if (rawPageUrl !== undefined && rawPageUrl !== null && rawPageUrl !== '') {
    if (typeof rawPageUrl !== 'string' || rawPageUrl.length > 2048) throw captureError('invalid_page_url', 'pageUrl must be a native source URL of at most 2048 characters');
    pageUrl = canonicalSourceURL(source, rawPageUrl);
    if (!pageUrl) throw captureError('invalid_page_url', 'pageUrl must be a canonical native X or Facebook post URL');
  }
  const scrolls = boundedInteger(payload.scrolls ?? payload.maxScrolls, 4, 0, 6, 'scrolls');
  const hydrationMs = boundedInteger(payload.sourceHydrationTimeoutMs ?? payload.waitMs, 12000, 1000, 45000, 'sourceHydrationTimeoutMs');
  const captureTimeoutMs = boundedInteger(payload.captureTimeoutMs, 45000, 1000, MAX_CAPTURE_MS, 'captureTimeoutMs');
  const maxBlocksPerSnapshot = boundedInteger(payload.maxBlocksPerSnapshot ?? payload.maxPosts, 20, 1, 20, 'maxBlocksPerSnapshot');
  const scrollFraction = boundedNumber(payload.scrollFraction, 0.75, 0.25, 1, 'scrollFraction');
  const scrollSettleMs = boundedInteger(payload.scrollSettleMs, 900, 100, 5000, 'scrollSettleMs');
  const pendingContentPolicy = payload.pendingContentPolicy ?? (acquisitionRound === 1 ? 'reveal_if_present' : 'detect_only');
  if (!['reveal_if_present', 'detect_only'].includes(pendingContentPolicy)) throw captureError('invalid_payload', 'pendingContentPolicy is unsupported');
  const sourceFreshnessPolicy = payload.sourceFreshnessPolicy ?? (acquisitionRound === 1 ? 'wake_and_reveal' : 'preserve_frontier');
  if (!['wake_and_reveal', 'preserve_frontier', 'preserve_target'].includes(sourceFreshnessPolicy)) throw captureError('invalid_payload', 'sourceFreshnessPolicy is unsupported');
  const sameTabMutationAllowed = payload.sameTabMutationAllowed ?? acquisitionRound === 1;
  if (typeof sameTabMutationAllowed !== 'boolean') throw captureError('invalid_payload', 'sameTabMutationAllowed must be boolean');
  if (payload.restoreScroll !== undefined && typeof payload.restoreScroll !== 'boolean') throw captureError('invalid_payload', 'restoreScroll must be boolean');
  const continuation = payload.continuation ?? null;
  if (acquisitionRound === 2 && (!continuation || typeof continuation !== 'object' || Array.isArray(continuation))) {
    throw captureError('unsupported_continuation', 'round 2 requires a source continuation object');
  }
  if (acquisitionRound === 1 && continuation !== null) throw captureError('unsupported_continuation', 'round 1 cannot consume a continuation');
  if (acquisitionRound === 2 && (!Number.isSafeInteger(continuation.startScrollY) || continuation.startScrollY < 0
      || !Number.isSafeInteger(continuation.settleMs) || continuation.settleMs < 0
      || !Array.isArray(continuation.anchorKeys) || continuation.anchorKeys.length < 1 || continuation.anchorKeys.length > 3
      || continuation.anchorKeys.some(anchor => typeof anchor !== 'string' || !anchor || anchor.length > 512))) {
    throw captureError('unsupported_continuation', 'round 2 continuation must include bounded startScrollY, settleMs, and anchorKeys');
  }
  return {
    source, pageUrl: pageUrl || home, explicitPageUrl: Boolean(pageUrl), acquisitionRound,
    scrolls, hydrationMs, captureTimeoutMs, maxBlocksPerSnapshot, scrollFraction, scrollSettleMs,
    pendingContentPolicy, sourceFreshnessPolicy, sameTabMutationAllowed,
    restoreScroll: payload.restoreScroll ?? true, continuation,
  };
}

function boundedInteger(value, fallback, min, max, name) {
  if (value === undefined || value === null) return fallback;
  if (!Number.isSafeInteger(value) || value < min || value > max) throw captureError('invalid_payload', `${name} must be an integer from ${min} to ${max}`);
  return value;
}

function boundedNumber(value, fallback, min, max, name) {
  if (value === undefined || value === null) return fallback;
  if (typeof value !== 'number' || !Number.isFinite(value) || value < min || value > max) throw captureError('invalid_payload', `${name} must be a number from ${min} to ${max}`);
  return value;
}

export function continuationMatches(state, source, requestedUrl, continuation) {
  if (!state || state.source !== source || state.pageUrl !== pageKey(source, requestedUrl)) return false;
  const start = continuation?.startScrollY;
  const settle = continuation?.settleMs;
  const anchors = continuation?.anchorKeys;
  if (!Number.isSafeInteger(start) || start < 0 || !Number.isSafeInteger(settle) || settle < 0
      || !Array.isArray(anchors) || anchors.length < 1 || anchors.length > 3
      || anchors.some(anchor => typeof anchor !== 'string' || !anchor || anchor.length > 512)) return false;
  const checkpoint = state.frontier.continuationCheckpoint ?? state.frontier;
  return start === checkpoint.scrollY && sameStrings(anchors, checkpoint.anchorKeys);
}

function sameStrings(left, right) {
  return left.length === right.length && left.every((value, index) => value === right[index]);
}

function hasExpectedVideoWithoutPlayback(post) {
  const expected = [
    ...(Array.isArray(post?.mediaExpected) ? post.mediaExpected : []),
    ...(Array.isArray(post?.mediaEvidence?.expected) ? post.mediaEvidence.expected : []),
  ];
  if (!expected.includes('video')) return false;
  return !Array.isArray(post.media) || !post.media.some(item => item?.kind === 'video'
    && typeof item.playbackUrl === 'string' && item.playbackUrl.trim().length > 0);
}

function pageKey(source, url) {
  const canonical = canonicalSourceURL(source, url);
  if (canonical) return canonical;
  try {
    const parsed = new URL(url);
    if (parsed.protocol !== 'https:' || parsed.username || parsed.password || parsed.port) return '';
    const expected = {x:['x.com'],facebook:['www.facebook.com','facebook.com','m.facebook.com'],instagram:['www.instagram.com','instagram.com'],linkedin:['www.linkedin.com']}[source] || [];
    if (!expected.includes(parsed.hostname.toLowerCase())) return '';
    return `${source}://${parsed.hostname.toLowerCase()}${parsed.pathname.replace(/\/$/, '') || '/'}${parsed.search}`;
  } catch { return ''; }
}

export async function capture(browser, assetsBySource, source, payload) {
  return captureScoped(browser,assetsBySource,source,payload,sourceFrontiers);
}

// Private manual attempts cannot reuse another attempt's continuation IDs.
export async function captureIsolated(browser,assetsBySource,source,payload) {
  const frontier=new Map();
  try{return await captureScoped(browser,assetsBySource,source,payload,frontier);}
  finally{frontier.clear();}
}

async function captureScoped(browser, assetsBySource, source, payload, sourceFrontiers) {
  const options = validateCapture(source, payload);
  const capabilities = captureCapabilities(browser);
  if (!capabilities.freshnessMutation) {
    options.pendingContentPolicy = 'detect_only';
    options.sourceFreshnessPolicy = 'preserve_frontier';
    options.sameTabMutationAllowed = false;
  }
  const deadline = Date.now() + options.captureTimeoutMs;
  const page = typeof browser.forSource === 'function' ? await browser.forSource(source) : browser;
  const assets = assetsBySource?.[source];
  if (!Array.isArray(assets) || assets.length < 3) throw captureError('worker_not_ready', 'source assets are unavailable');
  const diagnoseXHomeFeed = source === 'x' && browser.backend === 'headless_worker' &&
    options.acquisitionRound === 1 && !options.explicitPageUrl;
  let headlessNavigation;
  let xFeedEvidence;
  const collectSourceSnapshot = async (at, index) => {
    const sample = await collect(page, source, at, index);
    if (diagnoseXHomeFeed) xFeedEvidence = xHomeFeedEvidence(sample, headlessNavigation);
    return sample;
  };
  const freshnessContract = sourceFreshnessContractFor(assets, source);
  const provenance = sourceProvenance(assets);
  const startedAt = Date.now();
  const capturedAt = new Date(startedAt).toISOString();
  let requestedUrl = options.pageUrl;
  const emptyCaptureError = (message, snapshots) => Object.assign(captureError('empty_unverified', message), {
    diagnostics: emptyCaptureDiagnostics(snapshots),
    ...(diagnoseXHomeFeed ? { xFeedEvidence: xFeedEvidence ?? {} } : {}),
  });
  let resumeScrollY = 0;
  let retainedFeedKey = null;
  const assertRetainedFeed = url => {
    if (retainedFeedKey && (freshnessContract.matchesFeedURL?.(url) !== true || pageKey(source, url) !== retainedFeedKey)) {
      throw captureError('source_frontier_unavailable', 'the retained source tab navigated away from its frontier');
    }
  };
  const xObserverRegistration = source === 'x'
    ? await prepareXPassiveEvidence({browser, page, assets, deadlineAt: deadline})
    : null;

  if (options.acquisitionRound === 1) {
    // Any fresh navigation invalidates the prior source checkpoint, including failed captures.
    sourceFrontiers.delete(source);
    headlessNavigation = await navigateSourcePage(browser, page, requestedUrl, timeLeft(deadline),
      'Chrome could not navigate to the requested source page',
      {collectRequestMetadata: source === 'x' && !options.explicitPageUrl});
  } else {
    const state = sourceFrontiers.get(source);
    if (!state) throw captureError('source_frontier_unavailable', 'the source tab has no retained round-1 frontier');
    if (options.explicitPageUrl && pageKey(source, options.pageUrl) !== state.pageUrl) {
      throw captureError('source_frontier_unavailable', 'round-2 page URL does not match the retained source frontier');
    }
    requestedUrl = state.requestedUrl;
    if (!continuationMatches(state, source, requestedUrl, options.continuation)) {
      throw captureError('unsupported_continuation', 'continuation does not match the retained source page frontier');
    }
    const actualUrl = await page.evaluate('location.href', timeLeft(deadline));
    retainedFeedKey = state.retainedFeedKey;
    assertRetainedFeed(actualUrl);
    if (!retainedFeedKey && pageKey(source, actualUrl) !== state.pageUrl) {
      throw captureError('source_frontier_unavailable', 'the retained source tab navigated away from its frontier');
    }
    resumeScrollY = options.continuation.startScrollY;
    if (source === 'x') {
      await inject(page, assets, deadline);
      await assertNoXAccessChallenge(page, deadline);
    }
    await page.evaluate(`globalThis.XHeadlessPoC?.scrollSourceTo ? globalThis.XHeadlessPoC.scrollSourceTo(${resumeScrollY}) : window.scrollTo({top:${resumeScrollY},behavior:'instant'})`, timeLeft(deadline));
    await sleep(Math.min(options.continuation.settleMs, timeLeft(deadline)));
  }

  await page.evaluate(`globalThis.AkuHeadlessCapturePolicy={allowContentExpansion:${Boolean(capabilities.contentExpansion && options.acquisitionRound === 1 && options.pendingContentPolicy === 'reveal_if_present' && options.sameTabMutationAllowed)},deadlineAt:${deadline}}`, timeLeft(deadline));
  let readinessDeadline = Math.min(deadline, Date.now() + options.hydrationMs);
  let photoResolution = null;
  let mediaSettleDeadline = null;
  let snapshot = null;
  while (Date.now() < readinessDeadline) {
    ensureTime(deadline);
    if (options.acquisitionRound === 1 || snapshot?.posts.length) await sleep(Math.min(300, Math.max(25, readinessDeadline - Date.now())));
    try {
      await inject(page, assets, deadline);
      snapshot = await collectSourceSnapshot(deadline);
    } catch (error) {
      xFeedEvidence = undefined;
      if (isTransientContextError(error)) continue;
      throw error;
    }
    if (snapshot.loginRequired || snapshot.challengeDetected || snapshot.sourceUnavailable) break;
    if (payload?.mode === 'recapture_media' && payload.reason === 'missing_media'
        && source === 'facebook' && options.acquisitionRound === 1
        && options.explicitPageUrl && browser.backend !== 'browser_quiet_hidden') {
      const actualUrl=await page.evaluate('location.href',timeLeft(deadline));
      const photo=photoRecaptureObservation(snapshot.photoEvidence,requestedUrl,actualUrl,capturedAt,provenance);
      if(photo)return photo;
    }
    if (!photoResolution && source === 'facebook' && options.acquisitionRound === 1
        && options.explicitPageUrl && browser.backend !== 'browser_quiet_hidden') {
      const parent=verifiedPhotoParent(snapshot.photoEvidence, requestedUrl);
      if(parent){
        photoResolution={...parent,photoUrl:requestedUrl};
        requestedUrl=parent.url;
        await navigateSourcePage(browser, page, requestedUrl, timeLeft(deadline), 'Chrome could not navigate to the verified parent');
        snapshot=null;
        readinessDeadline=Math.min(deadline,Date.now()+options.hydrationMs);
        continue;
      }
    }
    if (snapshot.posts.length) {
      // Post text can render before its attachment shell hydrates. Re-sample
      // only missing expected URLs, within both source readiness and a 3s bound.
      const pendingMedia = ['x','instagram','linkedin'].includes(source) && snapshot.posts.some(post =>
        (Array.isArray(post.mediaEvidence?.expectedWithoutUrl) && post.mediaEvidence.expectedWithoutUrl.length > 0)
        || (['instagram','linkedin'].includes(source) && hasExpectedVideoWithoutPlayback(post)));
      if (!pendingMedia) break;
      mediaSettleDeadline ??= Math.min(readinessDeadline, Date.now() + 3000);
      if (Date.now() >= mediaSettleDeadline) break;
    }
  }
  if (!snapshot) throw emptyCaptureError('source page produced no verifiable snapshot before the readiness deadline', []);
  if(source==='instagram' && options.explicitPageUrl && snapshot.posts.length===0) {
    snapshot=await resolveInstagramNativeTarget({page,requestedUrl,snapshot,resolver:assets?.structuredFeedResolver,deadlineAt:deadline});
  }
  const stateError = sourceStateError(snapshot);
  if (stateError) throw stateError;
  if (source === 'facebook' && options.explicitPageUrl && snapshot.posts.length === 0) {
    // A saved feed post can later open an unavailable native page. Keep this
    // distinct from an empty extractor and from an account-wide source outage.
    const actualUrl = await page.evaluate('location.href', timeLeft(deadline));
    if (canonicalSourceURL(source, actualUrl) === requestedUrl
        && await page.evaluate(`(${facebookTargetUnavailable.toString()})()`, timeLeft(deadline))) {
      throw captureError('target_unavailable', 'Facebook reports that this post is unavailable in the current session');
    }
  }
  if (options.acquisitionRound === 2) {
    assertRetainedFeed(snapshot.url);
    const visible = new Set(snapshot.posts.map(post => canonicalPostId(source, post)));
    if (!options.continuation.anchorKeys.some(anchor => visible.has(anchor))) {
      throw captureError('source_frontier_unavailable', 'retained source page did not show a continuation anchor after restoration');
    }
  }

  let freshness;
  {
    const recovered = await recoverHeadlessFreshness({source, contract: freshnessContract,
      page, snapshot, options, deadlineAt: deadline,
      backend: browser.backend, collectSnapshot: async (phaseDeadline) => {
        xFeedEvidence = undefined;
        await inject(page, assets, phaseDeadline);
        return collectSourceSnapshot(phaseDeadline);
      }});
    snapshot = recovered.snapshot;
    freshness = recovered.freshness;
    const freshnessStateError = sourceStateError(snapshot);
    if (freshnessStateError) throw freshnessStateError;
  }

  let quoteRecovery = null;
  let quoteIdentityProbe = null;
  if (source === 'x' && !capabilities.quoteNavigation && options.explicitPageUrl) {
    const primary = snapshot.posts.find(post => post.permalink === requestedUrl);
    if (primary?.quotedPost && !primary.quotedPost.permalink) {
      quoteIdentityProbe = {primaryId: primary.id, status: 'unsupported', restored: false,
        reason: 'owner_quote_navigation_unsupported'};
    }
  }
  if (source === 'x' && options.acquisitionRound === 1 && capabilities.quoteNavigation) {
    const resolution = await probeQuoteNavigation(page, snapshot, { url: requestedUrl, deadlineAt: deadline }, async () => {
      ensureTime(deadline);
      await inject(page, assets, deadline);
      return collect(page, source, deadline);
    });
    quoteRecovery = resolution?.recovery || null;
    quoteIdentityProbe = resolution?.probe || null;
  }
  snapshot = applyQuoteRecovery(snapshot, quoteRecovery);
  snapshot = await resolveSnapshotStructuredMedia(page, source, snapshot, assets, deadline, browser);

  if(photoResolution) snapshot=await bindPhotoParentSnapshot(page,snapshot,photoResolution,deadline);

  const snapshots = [];
  const seenIds = new Set();
  let postEvidenceBytes = 0;
  let lastNewCandidateCount = 0;
  let unchangedRounds = 0;
  let stopReason = options.scrolls === 0 ? 'scrolls_zero' : 'scroll_limit';
  let performedScrolls = 0;
  let performedScrollsKnown = true;
  let scrollStopReason = options.scrolls === 0 ? 'not_requested' : 'budget_exhausted';
  const originalScrollY = options.acquisitionRound === 1 ? 0 : resumeScrollY;
  const textRecovery = source === 'x' ? createXTextRecovery({ browser, assets, deadlineAt: deadline }) : null;
  const videoRecovery = source === 'instagram' && !options.explicitPageUrl ? createInstagramVideoRecovery({
    browser, resolver: assets.structuredMediaResolver, feedResolver: assets.structuredFeedResolver, deadlineAt: deadline,
    inspectSnapshot: async (targetPage, at) => {
      await inject(targetPage, assets, at);
      return collect(targetPage, source, at);
    },
  }) : null;
  try {
    for (let scroll = 0; scroll <= options.scrolls; scroll++) {
      if (scroll > 0 && Date.now() >= deadline) { scrollStopReason = 'deadline'; break; }
      ensureTime(deadline);
      let noMovement = false;
      let movementUnknown = false;
      if (scroll > 0) {
        if (source === 'x') await assertNoXAccessChallenge(page, deadline);
        const previousScrollY = Number.isFinite(snapshot?.scroll?.y) ? Math.trunc(snapshot.scroll.y) : null;
        await page.evaluate(`globalThis.XHeadlessPoC?.scrollSourceBy ? globalThis.XHeadlessPoC.scrollSourceBy(${options.scrollFraction}) : window.scrollBy(0,Math.round(innerHeight*${options.scrollFraction}))`, timeLeft(deadline));
        await sleep(Math.min(options.scrollSettleMs, timeLeft(deadline)));
        snapshot = await collectSourceSnapshot(deadline, scroll);
        snapshot = applyQuoteRecovery(snapshot, quoteRecovery);
        const nextError = sourceStateError(snapshot);
        if (nextError) throw nextError;
        assertRetainedFeed(snapshot.url);
        snapshot = await resolveSnapshotStructuredMedia(page, source, snapshot, assets, deadline, browser);
        if(photoResolution) snapshot=await bindPhotoParentSnapshot(page,snapshot,photoResolution,deadline);
        const currentScrollY = Number.isFinite(snapshot?.scroll?.y) ? Math.trunc(snapshot.scroll.y) : null;
        if (previousScrollY === null || currentScrollY === null) {
          movementUnknown = true;
          performedScrollsKnown = false;
          scrollStopReason = 'scroll_position_unavailable';
        } else if (Math.abs(currentScrollY - previousScrollY) < 2) {
          noMovement = true;
          scrollStopReason = 'no_movement';
        } else {
          performedScrolls++;
        }
      }
      if (textRecovery) snapshot = await textRecovery.recoverSnapshot(snapshot);
      if (videoRecovery) snapshot = await videoRecovery.recoverSnapshot(snapshot);
      const previousCount = seenIds.size;
      const posts = [];
      let evidenceLimitReached = false;
      for (const post of snapshot.posts.slice(0, options.maxBlocksPerSnapshot)) {
        const bytes = Buffer.byteLength(JSON.stringify(post), 'utf8');
        if (postEvidenceBytes + bytes > MAX_POST_EVIDENCE_BYTES) { evidenceLimitReached = true; break; }
        posts.push(post);
        postEvidenceBytes += bytes;
      }
      if (evidenceLimitReached && posts.length === 0) { stopReason = 'evidence_size_limit'; scrollStopReason = 'evidence_size_limit'; break; }
      for (const post of posts) seenIds.add(post.id);
      lastNewCandidateCount = seenIds.size - previousCount;
      snapshots.push({ ...snapshot, posts, capturedAt: new Date().toISOString(),
        ...(xObserverRegistration ? { xObserverRegistration } : {}),
        ...(scroll === 0 && quoteIdentityProbe ? { quoteIdentityProbe } : {}) });
      unchangedRounds = seenIds.size === previousCount ? unchangedRounds + 1 : 0;
      if (evidenceLimitReached) { stopReason = 'evidence_size_limit'; scrollStopReason = 'evidence_size_limit'; break; }
      if (noMovement || movementUnknown) break;
      if (unchangedRounds >= 3) {
        stopReason = 'three_rounds_without_new_identity';
        if (scroll < options.scrolls) scrollStopReason = 'no_new_candidates';
        break;
      }
    }
  } finally {
    await textRecovery?.close();
    await videoRecovery?.close();
  }
  if (!seenIds.size) throw emptyCaptureError('no source post evidence was captured', snapshots);
  const last = snapshots.at(-1);
  const anchorKeys = [...new Set(last.posts.map(post => canonicalPostId(source, post)).filter(Boolean))].slice(0, 3);
  const scrollPositionRecorded = Number.isFinite(last.scroll?.y);
  const scrollY = scrollPositionRecorded ? Math.max(0, Math.trunc(last.scroll.y)) : resumeScrollY;
  const height = Number.isFinite(last.scroll?.height) && last.scroll.height >= 0 ? Math.trunc(last.scroll.height) : null;
  const viewport = Number.isFinite(last.scroll?.viewportHeight) && last.scroll.viewportHeight > 0 ? Math.trunc(last.scroll.viewportHeight) : null;
  const hasMoreCandidateSignal = height !== null && viewport !== null && scrollPositionRecorded
    ? height > scrollY + viewport : null;
  const continuationReady = !anchorKeys.length ? false : scrollPositionRecorded ? true : null;
  const frontier = { scrollY, anchorKeys, newCandidateCount: lastNewCandidateCount,
    hasMoreCandidateSignal, continuationReady };
  if (continuationReady === true) {
    const pageUrl = pageKey(source, requestedUrl);
    const landedKey = browser.backend === 'headless_worker' && !options.explicitPageUrl &&
      freshnessContract.matchesFeedURL?.(requestedUrl) && freshnessContract.matchesFeedURL(last.url)
      ? pageKey(source, last.url) : null;
    if (source === 'linkedin' && landedKey) {
      // Resume from a captured overlap on the retained feed, keeping the last
      // snapshot's frontier metrics available for acquisition planning.
      for (let index = snapshots.length - 2; index >= 0; index--) {
        const earlier = snapshots[index];
        if (!Number.isFinite(earlier.scroll?.y) || !freshnessContract.matchesFeedURL(earlier.url) ||
            pageKey(source, earlier.url) !== landedKey) continue;
        const anchors = [...new Set(earlier.posts.map(post => canonicalPostId(source, post)).filter(Boolean))].slice(0, 3);
        if (!anchors.length) continue;
        frontier.continuationCheckpoint = { scrollY: Math.max(0, Math.trunc(earlier.scroll.y)), anchorKeys: anchors };
        break;
      }
    }
    // Keep the request binding distinct from the route the owned tab retained.
    const needsFeedCheck = source === 'linkedin' || landedKey !== pageUrl;
    sourceFrontiers.set(source, { source, requestedUrl, pageUrl, frontier,
      retainedFeedKey: needsFeedCheck ? landedKey : null });
  } else sourceFrontiers.delete(source);
  if (options.restoreScroll) await page.evaluate(`globalThis.XHeadlessPoC?.scrollSourceTo ? globalThis.XHeadlessPoC.scrollSourceTo(${originalScrollY}) : window.scrollTo({top:${originalScrollY},behavior:'instant'})`, timeLeft(deadline)).catch(() => {});
  try {
    const xReplyDiagnostics = source === 'x' ? await finalizeXReplyEvidence({browser, page, assets, snapshots,
      deadlineAt: deadline, remainingBytes: MAX_POST_EVIDENCE_BYTES - postEvidenceBytes}) : null;
    const observation=toObservation({
      source, requestedUrl, snapshots, provenance, capturedAt, stopReason,
      performedScrolls: performedScrollsKnown ? performedScrolls : undefined, scrollStopReason,
      captureMode: browser.backend === 'browser_quiet_hidden' ? 'browser_quiet_hidden' : 'headless_worker',
      frontier,
      freshness,
      xMediaPolicy: source === 'x' && assets.some(asset => asset.relative === 'AkuBridge/bounded-capture-policy.js')
        ? boundedCapturePolicyFor(assets) : null,
      xCandidateQualityPolicy: source === 'x' && assets.some(asset => asset.relative === 'AkuBridge/adapters/x-adapter.js')
        ? xCandidateQualityPolicyFor(assets) : null,
      instagramCandidateQualityPolicy: source === 'instagram' && assets.some(asset => asset.relative === 'AkuBridge/capture-quality-policy.js')
        ? instagramCandidateQualityPolicyFor(assets) : null,
      linkedinCandidateQualityPolicy: source === 'linkedin' && assets.some(asset => asset.relative === 'AkuBridge/capture-quality-policy.js')
        ? linkedinCandidateQualityPolicyFor(assets) : null,
    });
    if (headlessNavigation) observation.coverage.headlessNavigation = headlessNavigation;
    if (xReplyDiagnostics) observation.coverage.xReplyDiagnostics = xReplyDiagnostics;
    if(photoResolution) observation.coverage.photoParentResolution={status:'verified',photoId:photoResolution.photoId,
      parentPlatformId:photoResolution.nativeId,provenance:'structured_photo_parent_and_matching_native_post'};
    return observation;
  } catch (error) {
    if (error?.code === 'invalid_observation') error.diagnostics = emptyCaptureDiagnostics(snapshots);
    throw error;
  }
}

export function verifiedPhotoParent(evidence, requestedUrl) {
  if(evidence?.status!=='verified_photo_media'||evidence.identityKind!=='photo'||!evidence.parent)return null;
  try{
    const photo=new URL(requestedUrl),p=evidence.parent,u=new URL(p.url);
    const ids=[...photo.searchParams.getAll('fbid'),...photo.searchParams.getAll('photo_id')];
    if(photo.origin!=='https://www.facebook.com'||!/^\/photo(?:\.php|\/)?$/.test(photo.pathname)
      ||!ids.length||!ids.every(id=>/^\d+$/.test(id)&&id===evidence.photoId))return null;
    const native=u.pathname.match(/^\/[^/]+\/posts\/(pfbid[A-Za-z0-9]+|\d+)\/?$/)?.[1];
    if(u.origin!=='https://www.facebook.com'||u.username||u.password||u.search||u.hash||!native
      ||p.nativeId!==`facebook:post:${native}`||typeof p.author!=='string'||!p.author.trim()||p.author.length>1200
      ||typeof p.text!=='string'||p.text.length>4000)return null;
    const media=new URL(evidence.media?.url);
    if(media.protocol!=='https:'||media.username||media.password||media.port||!/(^|\.)fbcdn\.net$/.test(media.hostname))return null;
    return {...p,photoId:evidence.photoId,mediaPath:media.origin+media.pathname};
  }catch{return null;}
}

async function bindPhotoParentSnapshot(page,snapshot,parent,deadline) {
  const actual=await page.evaluate('location.href',timeLeft(deadline));
  const norm=s=>String(s||'').replace(/\s+/g,' ').trim();
  const posts=snapshot.posts.filter(p=>p.id===parent.nativeId);
  const matches=p=>norm(p.author)===norm(parent.author)&&norm(p.text)===norm(parent.text)
    &&p.media?.some(m=>{try{const u=new URL(m.url);return m.kind==='image'&&u.origin+u.pathname===parent.mediaPath;}catch{return false;}});
  const routeMatches=canonicalSourceURL('facebook',actual)===parent.url;
  if(!routeMatches||!posts.length||posts.some(p=>!matches(p)))
    throw Object.assign(captureError('photo_parent_unverified','Parent post did not corroborate the photo metadata'),{
      diagnostics:{stage:'photo_parent_corroboration',routeMatches,
        candidateCount:Math.min(snapshot.posts.length,1_000_000),
        nativeIdentityCandidateCount:Math.min(posts.length,1_000_000),
        authorMatchCount:Math.min(posts.filter(p=>norm(p.author)===norm(parent.author)).length,1_000_000),
        textMatchCount:Math.min(posts.filter(p=>norm(p.text)===norm(parent.text)).length,1_000_000),
        imagePathMatchCount:Math.min(posts.filter(p=>p.media?.some(m=>{try{const u=new URL(m.url);return m.kind==='image'&&u.origin+u.pathname===parent.mediaPath;}catch{return false;}})).length,1_000_000),
        corroboratedCandidateCount:Math.min(posts.filter(matches).length,1_000_000)}
    });
  return {...snapshot,posts};
}

// Error diagnostics contain bounded structural counts, never page text, URLs or IDs.
// Runs in the page. Only recognize a standalone native-page notice, never
// matching words inside a feed post, quote, or caption. No page text is returned.
export function facebookTargetUnavailable() {
  if (document.readyState !== 'complete') return false;
  if (document.querySelector('[role="article"], [role="feed"], [aria-posinset], [data-ad-preview="message"], [data-ad-comet-preview="message"]')) return false;
  const root = document.querySelector('[role="main"], main');
  if (!root) return false;
  const text = String(root.innerText || '');
  if (text.length > 8000) return false;
  return text.split(/\r?\n/).some(line => /^(?:this content (?:isn['’]t|is not) available(?: right now)?|content not found|konten ini tidak tersedia)[.!]?$/i.test(line.trim()));
}

const diagnosticCount = value => Number.isSafeInteger(value) && value >= 0 && value <= 1_000_000 ? value : null;
const diagnosticFlag = value => typeof value === 'boolean' ? value : null;

export function emptyCaptureDiagnostics(snapshots) {
  const count = diagnosticCount, flag = diagnosticFlag;
  const records = value => Array.isArray(value) ? value.filter(item=>item && typeof item==='object' && !Array.isArray(item)) : [];
  const selected = Array.isArray(snapshots) ? snapshots.map((snapshot, snapshotIndex) => ({ snapshot, snapshotIndex }))
    .filter(({snapshot}) => snapshot && typeof snapshot === 'object' && !Array.isArray(snapshot)).slice(-2) : [];
  return {sampleCount:snapshots.length,samples:selected.map(({snapshot,snapshotIndex})=>({
    ...projectSourceReadiness(snapshot),
    ...projectDOMShadow(snapshot),
    ...projectLinkedInRecoveryBlockers(snapshot, snapshotIndex),
    ...projectLinkedInPermalinkRecoveryFailures(snapshot, snapshotIndex),
    ...projectLinkedInAnchorMismatchPolls(snapshot, snapshotIndex),
    ...projectLinkedInAnchorGeometrySamples(snapshot, snapshotIndex),
    candidateCount:count(snapshot.candidateCount), rejected:count(snapshot.rejected),
    photoEvidence:{status:['not_photo_route','evidence_limit','photo_metadata_missing','conflicting_photo_binding','photo_owner_missing','photo_image_not_visible','verified_photo_media'].includes(snapshot.photoEvidence?.status)?snapshot.photoEvidence.status:null,
      postBinding:snapshot.photoEvidence?.postBinding==='unverified'?'unverified':null},
    dialogScope:{status:['page','ambiguous_dialog','dialog_pending_identity','native_post_dialog'].includes(snapshot.dialogScope?.status)?snapshot.dialogScope.status:null,
      candidateCount:count(snapshot.dialogScope?.candidateCount)},
    discovery:{
      structuralCandidates:count(snapshot.candidateDiagnostics?.structuralCandidates),
      eligibleCandidates:count(snapshot.candidateDiagnostics?.eligibleCandidates),
      actionAnchoredCandidates:count(snapshot.candidateDiagnostics?.actionAnchoredCandidates),
    },
    authenticatedUiObserved:flag(snapshot.authenticatedUiObserved),documentReady:flag(snapshot.documentReady),
    loginRequired:flag(snapshot.loginRequired),challengeDetected:flag(snapshot.challengeDetected),
    scrollY:count(snapshot.scroll?.y),
    rejectionReasons:Object.fromEntries(Object.entries(snapshot.rejectionReasons || {}).slice(0,16)
      .filter(([key,value])=>/^[a-z_]{1,64}$/.test(key) && count(value) !== null)),
    boundaries:records(snapshot.boundaryDiagnostics).slice(0,6).map(boundary=>({
      positionWrapper:flag(boundary.positionWrapper),narrowed:flag(boundary.narrowed),
      nestedPostBoundaries:count(boundary.nestedPostBoundaries),
      allActions:count(boundary.allActions),ownActions:count(boundary.ownActions),
      allBodies:count(boundary.allBodies),ownBodies:count(boundary.ownBodies),
      allAnchors:count(boundary.allAnchors),ownAnchors:count(boundary.ownAnchors),
    })),
    hover:records(snapshot.identityDiagnostics).slice(0,4).map(identity=>({
      eligibleHoverAnchors:count(identity.eligibleHoverAnchors),
      attempted:flag(identity.hovered?.attempted),
      permalinkRecovered:flag(identity.hovered?.permalinkRecoveredByHover),
    })),
  }))};
}

function xHomeFeedEvidence(snapshot, navigation) {
  if (snapshot.xHomeFeed == null || typeof snapshot.url !== 'string' || snapshot.url.length > 2048) return undefined;
  const url = URL.parse(snapshot.url);
  if (url?.origin !== 'https://x.com' || url.pathname !== '/home' || url.username || url.password) return undefined;
  const { structuralCandidates, loading, explicitEmpty } = snapshot.xHomeFeed;
  return { documentReady: diagnosticFlag(snapshot.documentReady), loading: diagnosticFlag(loading),
    structuralCandidates: diagnosticCount(structuralCandidates), rejected: diagnosticCount(snapshot.rejected),
    explicitEmpty: explicitEmpty === true && navigation?.state === 'matched' &&
      !(navigation.httpStatus >= 400) && snapshot.authenticatedUiObserved === true &&
      snapshot.candidateCount === 0 && snapshot.posts.length === 0 };
}

function canonicalPostId(source, post) {
  if (!post || typeof post.id !== 'string') return '';
  if (source === 'x' && /^\d+$/.test(post.id)) return `x:status:${post.id}`;
  return post.id;
}

async function inject(page, assets, deadline) {
  for (const asset of assets) if (asset.execute) await page.evaluate(asset.content, timeLeft(deadline));
}

async function collect(page, source, deadline, snapshotIndex = 0) {
  ensureTime(deadline);
  // Freshness qualification may provide a shorter phase deadline. In-page
  // expansion must stop at that boundary as well as the overall capture limit.
  const diagnosticIndex = source === 'linkedin' ? `;if(globalThis.AkuHeadlessCapturePolicy)globalThis.AkuHeadlessCapturePolicy.diagnosticSnapshotIndex=${snapshotIndex}` : '';
  await page.evaluate(`if(globalThis.AkuHeadlessCapturePolicy)globalThis.AkuHeadlessCapturePolicy.deadlineAt=${deadline}${diagnosticIndex}`, timeLeft(deadline));
  const targets = await page.evaluate('globalThis.XHeadlessPoC?.prepareEvidenceTargets?.() || []', timeLeft(deadline));
  if (Array.isArray(targets)) {
    for (const target of targets.slice(0, 4)) {
      ensureTime(deadline);
      if (!target || !Number.isFinite(target.x) || !Number.isFinite(target.y) || typeof target.token !== 'string') continue;
      await page.send('Input.dispatchMouseEvent', { type: 'mouseMoved', x: Math.trunc(target.x), y: Math.trunc(target.y) }, timeLeft(deadline));
      await sleep(Math.min(650, timeLeft(deadline)));
      await page.evaluate(`globalThis.XHeadlessPoC.recordHoverEvidence(${JSON.stringify(target.token)})`, timeLeft(deadline));
    }
    if (targets.length) await page.send('Input.dispatchMouseEvent', { type: 'mouseMoved', x: 0, y: 0 }, timeLeft(deadline));
  }
  ensureTime(deadline);
  const encoded = await page.evaluate('(async () => JSON.stringify(await globalThis.XHeadlessPoC.collect()))()', timeLeft(deadline));
  if (typeof encoded !== 'string' || Buffer.byteLength(encoded, 'utf8') > MAX_SNAPSHOT_BYTES) throw captureError('evidence_too_large', 'page snapshot exceeds the 4 MiB limit');
  let snapshot;
  try { snapshot = JSON.parse(encoded); } catch { throw captureError('invalid_observation', 'source extractor returned invalid JSON'); }
  if (!snapshot || !Array.isArray(snapshot.posts)) throw captureError('invalid_observation', 'source extractor returned no posts array');
  return snapshot;
}

async function resolveSnapshotStructuredMedia(page, source, snapshot, assets, deadline, browser) {
  const resolveMedia=source==='instagram' || source==='linkedin' ? resolveAdditionalSourceMedia : resolveStructuredMedia;
  const resolution = await resolveMedia({
    page,
    source,
    posts: snapshot.posts,
    resolver: assets?.structuredMediaResolver,
    feedResolver: assets?.structuredFeedResolver,
    deadlineAt: deadline,
  });
  let xResponseObserver = null;
  const posts = source === 'x' ? await resolveXPassiveEvidence({browser, page, assets,
    posts: resolution.posts, deadlineAt: deadline, onDiagnostics: value => { xResponseObserver = value; },
  }) : resolution.posts;
  return { ...snapshot, posts, structuredMediaResolution: resolution.summary, xResponseObserver };
}

function sourceStateError(snapshot) {
  if (snapshot.challengeDetected === true) return Object.assign(captureError('challenge_required', 'source presented an access challenge'),
    { challengeCategory: ['cloudflare','x_human_verification'].includes(snapshot.challengeCategory) ? snapshot.challengeCategory : undefined });
  if (snapshot.loginRequired === true) return captureError('login_required', 'source requires an authenticated login');
  if (snapshot.sourceUnavailable) return captureError('source_unavailable', 'source reports that content is unavailable');
  return null;
}

async function assertNoXAccessChallenge(page, deadline) {
  const challenge = await page.evaluate('globalThis.AkuCapturePrimitives?.detectXAccessChallenge(document, location) || null', timeLeft(deadline));
  if (challenge?.code === 'challenge_required') throw sourceStateError({ challengeDetected: true, challengeCategory: challenge.category });
}

function ensureTime(deadline) {
  if (Date.now() >= deadline) throw captureError('capture_timeout', 'capture exceeded its configured worker limit');
}

function timeLeft(deadline) {
  ensureTime(deadline);
  return Math.max(1, deadline - Date.now());
}

function isTransientContextError(error) {
  return /context.*destroyed|cannot find context/i.test(String(error?.message || error));
}
