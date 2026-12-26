import { captureSchemas } from './capture-diagnostics.mjs';
import { createHash } from 'node:crypto';
import { projectLinkedInRecoveryBlockers, projectLinkedInPermalinkRecoveryFailures,
  projectLinkedInAnchorMismatchPolls, projectLinkedInAnchorGeometrySamples } from './linkedin-recovery-diagnostics.mjs';

export { projectLinkedInRecoveryBlockers, projectLinkedInPermalinkRecoveryFailures,
  projectLinkedInAnchorMismatchPolls, projectLinkedInAnchorGeometrySamples };

const SOURCE_READINESS_STATES = new Set(['source_unavailable', 'login_required',
  'feed_ready', 'feed_empty', 'feed_hydrating', 'loading', 'feed_not_visible', 'selector_mismatch', 'page_shell']);
const INSTAGRAM_READINESS_DIAGNOSES = new Set(['source_unavailable', 'login_required',
  'navigation_incomplete', 'post_outside_capture_viewport', 'post_permalink_unhydrated',
  'dom_contract_mismatch', 'feed_state_unverified', 'readiness_observed']);
const ownValue = (object, key) => object && typeof object === 'object'
  ? Object.getOwnPropertyDescriptor(object, key)?.value : undefined;

function projectInstagramReadinessAssessment(snapshot, state) {
  if (ownValue(snapshot, 'source') !== 'instagram') return {};
  const assessment = ownValue(snapshot, 'sourceReadinessAssessment');
  const diagnosis = ownValue(assessment, 'diagnosis');
  if (ownValue(assessment, 'state') !== state || !INSTAGRAM_READINESS_DIAGNOSES.has(diagnosis)) return {};
  let recovery = null;
  const hint = ownValue(assessment, 'recovery');
  if (hint != null) {
    const inPageAction = ownValue(hint, 'inPageAction');
    const expectedAction = diagnosis === 'post_outside_capture_viewport' ? 'align_first_candidate'
      : diagnosis === 'post_permalink_unhydrated' ? 'reset_feed_top' : null;
    if (!expectedAction || inPageAction !== expectedAction ||
        ownValue(hint, 'action') !== 'recreate_managed_surface' ||
        ownValue(hint, 'reason') !== diagnosis || ownValue(hint, 'maxAttempts') !== 1) return {};
    recovery = { action: 'recreate_managed_surface', inPageAction, reason: diagnosis, maxAttempts: 1 };
  }
  // Passive diagnostic data only; this grants no recovery or native authority.
  return { sourceReadinessAssessment: { state, diagnosis, recovery } };
}

// Observational base classification, not sourceReadiness/account/empty proof.
// Omit absent or unknown values, preserving the older serialized contract.
export function projectSourceReadiness(snapshot) {
  const state = snapshot && typeof snapshot === 'object'
    ? Object.getOwnPropertyDescriptor(snapshot, 'sourceReadiness')?.value : undefined;
  return typeof state === 'string' && SOURCE_READINESS_STATES.has(state)
    ? {sourceReadinessState: state, ...projectInstagramReadinessAssessment(snapshot, state)} : {};
}

const DOM_SHADOW_CODES = new Set([
  'ready', 'hydrating', 'empty_observed', 'dom_contract_suspected', 'inconclusive',
  'incomplete_sample', 'offscreen', 'no_valid_candidates', 'empty_unverified',
  'invalid_evidence', 'unsupported_schema', 'probe_failed', 'unknown', 'wrong_route',
  'login_required', 'challenge_required', 'unavailable', 'navigation_failed',
]);
const DOM_SHADOW_REJECTIONS = [
  'candidate_probe_failed', 'missing_identity', 'identity_conflict', 'unexpected_identity',
  'ownership_conflict', 'unknown_layout', 'missing_required_field', 'missing_content',
];

export function projectDOMShadow(snapshot) {
  const value = snapshot?.sharedDOMShadow;
  if (!DOM_SHADOW_CODES.has(value?.code)) return {};
  const isCount = count => Number.isSafeInteger(count) && count >= 0 && count <= 64;
  const counts = {};
  for (const key of ['candidates', 'visibleStructural', 'accepted', 'rejected', 'offscreen']) {
    if (!isCount(value.counts?.[key])) return {};
    counts[key] = value.counts[key];
  }
  const rejections = {};
  for (const key of DOM_SHADOW_REJECTIONS) {
    if (isCount(value.rejections?.[key])) rejections[key] = value.rejections[key];
  }
  return { sharedDOMShadow: { code: value.code, counts, rejections } };
}

const X_POST = /^\/([^/]+)\/status\/(\d+)(?:\/.*)?$/;
const MAX_STRUCTURED_MEDIA_DIAGNOSTIC_SNAPSHOTS = 8;
export const MAX_SINGLE_POST_BYTES = 96 * 1024;
const STRUCTURED_MEDIA_DIAGNOSTIC_COUNTS = [
  'requestedCandidates', 'eligibleCandidates', 'returnedCandidates',
  'resolverCandidateCount', 'returnedExactCandidateCount', 'noExactReturnedCandidateCount',
  'resolverNoSafePairCandidateCount', 'resolverDomVideoPosterPathMismatchCount', 'resolverDomImagePathNoMatchCount',
  'resolverPairWithoutDomPosterCount',
  'resolverAmbiguousCandidateCount', 'resolverTraversedNodeCount', 'resolverMatchedStructuredNodeCount',
  'resolverMatchedMediaObjectCount', 'ownSafePairCount', 'domVideoPosterCount', 'domImageCount',
  'matchedPosterPathCount', 'enrichedVideoCount', 'unmatchedVideoPosterCount', 'resolvedPosts', 'unresolvedPosts',
  'additionalMediaAttemptedPostCount', 'additionalMediaSkippedPostCount', 'additionalMediaErrorPostCount',
  'additionalMediaRetryCandidateCount', 'additionalMediaRetryAttemptCount', 'additionalMediaRetryRecoveredCount',
  'additionalMediaRetryNoMatchCount', 'additionalMediaRetryErrorCount', 'additionalMediaRetrySkippedDeadlineCount',
  'additionalMediaRetrySkippedCandidateCapCount', 'additionalMediaOwnedUrlCount',
  'additionalMediaResolverBoundedAttemptCount', 'additionalMediaResolverCandidateCount',
  'additionalMediaReturnedCandidateCount', 'additionalMediaExactCandidateCount',
  'additionalMediaInspectedScriptCount', 'additionalMediaParsedScriptCount', 'additionalMediaRejectedScriptCount',
  'additionalMediaInspectedBytes', 'additionalMediaTraversedNodeCount', 'additionalMediaMatchedMediaObjectCount',
  'additionalMediaPlayerRootCount', 'additionalMediaResolvedPlayerCount', 'additionalMediaDirectPlaybackURLCount',
  'additionalMediaRejectedAdaptiveURLCount', 'additionalMediaCandidateURNCount', 'additionalMediaAssignedCandidateCount',
  'nativeVideoFallbackCandidateCount', 'nativeVideoFallbackAttemptCount', 'nativeVideoFallbackRecoveredCount', 'nativeVideoFallbackSkippedCount',
];

export function canonicalSourceURL(source, raw) {
  if (typeof raw !== 'string' || raw.length > 4096) return null;
  let url;
  try { url = new URL(raw.trim()); } catch { return null; }
  if (url.protocol !== 'https:' || url.username || url.password || url.port) return null;
  const host = url.hostname.toLowerCase();
  if (source === 'x' && host === 'x.com') {
    const match = url.pathname.match(X_POST);
    if (!match) return null;
    url.pathname = `/${match[1]}/status/${match[2]}`;
    url.search = '';
    url.hash = '';
    return url.href;
  }
  if (source === 'instagram' && ['www.instagram.com','instagram.com'].includes(host)) {
    const match=url.pathname.match(/^\/(p|reel|tv)\/([A-Za-z0-9_-]+)\/?$/);
    if (!match) return null;
    return `https://www.instagram.com/${match[1]}/${match[2]}/`;
  }
  if (source === 'linkedin' && host === 'www.linkedin.com') {
    const match=url.pathname.match(/^\/feed\/update\/urn:li:(activity|ugcPost|share):(\d{5,30})\/?$/i)
      || url.pathname.match(/^\/posts\/[^/]*-(activity|ugcpost|share)-(\d{5,30})(?:-[A-Za-z0-9_-]+)?\/?$/i);
    if (!match) return null;
    const kind=match[1].toLowerCase()==='ugcpost'?'ugcPost':match[1].toLowerCase();
    return `https://www.linkedin.com/feed/update/urn:li:${kind}:${match[2]}/`;
  }
  if (source !== 'facebook' || !['www.facebook.com', 'facebook.com', 'm.facebook.com'].includes(host)) return null;
  const path = url.pathname.toLowerCase();
  if (/^\/(?:watch\/|video\.php)$/.test(path)) {
    const videoId = url.searchParams.get('v');
    if (url.searchParams.getAll('v').length !== 1 || !/^\d{1,32}$/.test(videoId || '')) return null;
    return `https://www.facebook.com/watch/?v=${videoId}`;
  }
  const native = path.includes('/posts/') || path.includes('/permalink/')
    || (path.includes('/story.php') && Boolean(url.searchParams.get('story_fbid')))
    || (path.includes('/photo') && Boolean(url.searchParams.get('fbid') || url.searchParams.get('photo_id')))
    || path.includes('/videos/') || /^\/reel\/\d+\/?$/.test(path);
  return native ? url.href : null;
}

export function evidenceKey(source, platformId, permalink, author, text) {
  let identity = typeof platformId === 'string' ? platformId.trim() : '';
  if (!identity) identity = typeof permalink === 'string' ? permalink.trim() : '';
  if (!identity) identity = `${String(author || '').trim().toLowerCase().replace(/\s+/g, ' ')}\0${String(text || '').trim().toLowerCase().replace(/\s+/g, ' ')}`;
  if (!identity || identity === '\0') return '';
  const digest = createHash('sha256').update(`${source}\0${identity}`, 'utf8').digest('hex').slice(0, 24);
  return `${source}:${digest}`;
}

function preserveMap(value) {
  return value && typeof value === 'object' && !Array.isArray(value) ? structuredClone(value) : {};
}

function validatePost(source, post) {
  if (!post || typeof post !== 'object' || Array.isArray(post)) throw captureError('invalid_observation', 'extractor returned an invalid post record');
  if (typeof post.id !== 'string' || !post.id || post.id.length > 128) throw captureError('invalid_observation', 'post identity is missing or too long');
  if (typeof post.permalink !== 'string' || !canonicalSourceURL(source, post.permalink)) {
    throw captureError('invalid_observation', 'post permalink is outside the native source URL contract');
  }
  let platformId = post.id;
  if (source === 'x') {
    const statusId = new URL(post.permalink).pathname.match(X_POST)?.[2];
    const observedId = /^x:status:(\d+)$/.exec(post.id)?.[1] || post.id;
    if (!statusId || !/^\d+$/.test(observedId) || statusId !== observedId) {
      throw captureError('invalid_observation', 'X post identity does not match its native permalink');
    }
    platformId = `x:status:${statusId}`;
  } else if (source === 'instagram' || source === 'linkedin') {
    const parsed=new URL(canonicalSourceURL(source,post.permalink));
    const match=source==='instagram'?parsed.pathname.match(/^\/(p|reel|tv)\/([A-Za-z0-9_-]+)\/$/)
      :parsed.pathname.match(/urn:li:(activity|ugcPost|share):(\d{5,30})/i);
    const expected=`${source}:${match[1].toLowerCase()}:${match[2]}`;
    if (post.id !== expected) throw captureError('invalid_observation','post identity does not match its native permalink');
    platformId=expected;
  } else if (!/^facebook:post:(?:pfbid[A-Za-z0-9]+|\d+)$/i.test(post.id)) {
    throw captureError('invalid_observation', 'Facebook post identity is not canonical');
  } else {
    const canonical = canonicalSourceURL(source, post.permalink);
    const parsed = canonical ? new URL(canonical) : null;
    if (parsed?.pathname.toLowerCase() === '/watch/') {
      const videoId = parsed.searchParams.get('v');
      if (post.id !== `facebook:post:${videoId}`) {
        throw captureError('invalid_observation', 'Facebook video identity does not match its native permalink');
      }
    }
  }
  if (typeof post.author !== 'string' || post.author.length > 1200 || typeof post.text !== 'string') {
    throw captureError('invalid_observation', 'post author or text has an invalid shape');
  }
  if (Array.from(post.text).length > 4000) throw captureError('evidence_too_large', 'post text exceeds the 4000 character observation limit');
  const encodedSize = Buffer.byteLength(JSON.stringify(post), 'utf8');
  if (encodedSize > MAX_SINGLE_POST_BYTES) throw captureError('evidence_too_large', 'post evidence exceeds the 96 KiB observation limit');
  return platformId;
}

function projectXPlayback(media, policy) {
  return media.map(item => {
    if (!item || (item.kind !== 'video_poster' && item.kind !== 'video')) return item;
    const {playbackAlternatives, ...base} = item;
    if (!item.playbackUrl || !policy?.xPlaybackUrl) return base;
    const playbackUrl = policy.xPlaybackUrl(item.posterUrl || item.url, item.playbackUrl);
    if (!playbackUrl) return {...base, playbackUrl: null, playbackMode: 'native'};
    const projected = {...base, kind: 'video', posterUrl: item.posterUrl || item.url, playbackUrl, playbackMode: 'inline'};
    return policy.withXAlternative?.(projected, {playbackAlternatives}) ?? projected;
  });
}

function toBlock(source, post, feedPosition, captureMode = 'owned_worker', xMediaPolicy = null, xCandidateQualityPolicy = null, instagramCandidateQualityPolicy = null, linkedinCandidateQualityPolicy = null) {
  const platformId = validatePost(source, post);
  const originalMedia = Array.isArray(post.media) ? structuredClone(post.media.slice(0, 20)) : [];
  const media = source === 'x' ? projectXPlayback(originalMedia, xMediaPolicy) : originalMedia;
  const expected = Array.isArray(post.mediaExpected) ? post.mediaExpected.slice(0, 12) : [];
  const limitations = Array.isArray(post.limitations) ? post.limitations.slice(0, 24) : [];
  const expectsVideo = expected.includes('video') || media.some(item => item?.kind === 'video_poster');
  const structuredResolution = post.mediaEvidence?.structuredMediaResolution;
  const verifiedStructuredVideos = media.filter(item => isVerifiedStructuredVideo(source, item));
  const structuredResolved = expectsVideo
    && structuredResolution?.status === 'resolved'
    && structuredResolution.resolverVersion === (source === 'x' ? 'x-main-world-structured-v1' : 'facebook-structured-video-v1')
    && Number.isSafeInteger(structuredResolution.ownVideoPosterCount)
    && structuredResolution.ownVideoPosterCount > 0
    && structuredResolution.accountedPosterCount === structuredResolution.ownVideoPosterCount
    && structuredResolution.verifiedVideoCount === structuredResolution.ownVideoPosterCount
    && verifiedStructuredVideos.length >= structuredResolution.verifiedVideoCount
    && !media.some(item => item?.kind === 'video_poster');
  const unresolvedVideo = expectsVideo && !structuredResolved;
  const additionalOwnedVideo=['instagram','linkedin'].includes(source)
    && post.mediaEvidence?.additionalStructuredMedia?.status==='observed_owned_urls'
    && media.some(item=>item?.kind==='video' && typeof item.playbackUrl==='string');
  const ownedXPlayback = source === 'x' && media.some((item, index) =>
    originalMedia[index]?.kind === 'video_poster' && item.kind === 'video' && item.playbackUrl);
  const ownedLinkedInDOMPlayback = source === 'linkedin' && linkedinCandidateQualityPolicy?.hasObservedPlayback(post) === true;
  if ((ownedXPlayback || ownedLinkedInDOMPlayback) && !media.some(item => item?.kind === 'video_poster') &&
      !post.mediaEvidence?.expectedWithoutUrl?.includes('video')) {
    const unresolved = limitations.indexOf('video_stream_not_resolved');
    if (unresolved >= 0) limitations[unresolved] = 'video_playback_unverified';
  }
  const incompleteCarousel = source === 'instagram' && media.some(m => m.kind === 'video' && !m.playbackUrl);
  const observedPlayback = !incompleteCarousel && (additionalOwnedVideo || ownedXPlayback || ownedLinkedInDOMPlayback);
  if (incompleteCarousel && !limitations.includes('video_stream_not_resolved')) limitations.push('video_stream_not_resolved');
  const recovery = {
    status: structuredResolved ? 'resolved' : unresolvedVideo ? 'partial' : post.mediaEvidence?.status || 'unverified',
    outcome: structuredResolved ? 'verified_owned_playback' : observedPlayback ? 'owned_playback_url_observed' : unresolvedVideo ? 'unresolved'
      : source==='instagram' && post.evidenceMode==='native_target_structured_observation' ? 'observed_native_target_structured' : 'observed_dom_only',
    expected,
    evidence: preserveMap(post.mediaEvidence),
    ...(unresolvedVideo ? observedPlayback
      ? {unknownVideo:'playback_unverified',limitation:'video_playback_unverified'}
      : { unknownVideo: 'unresolved', limitation: 'video_stream_not_resolved' } : {}),
  };
  const presentation = preserveMap(post.presentation);
  if (post.timestampSource) presentation.timestampSource = post.timestampSource;
  if (typeof post.timestampEstimated === 'boolean') presentation.timestampEstimated = post.timestampEstimated;
  if (typeof post.timestampText === 'string' && post.timestampText) presentation.timestampText = post.timestampText;
  if (post.timestampEvidence && typeof post.timestampEvidence === 'object') presentation.timestampEvidence = structuredClone(post.timestampEvidence);
  const quality = {
    status: 'unverified',
    mode: source==='instagram' && post.evidenceMode==='native_target_structured_observation' ? post.evidenceMode
      : captureMode === 'browser_quiet_hidden' ? 'quiet_dom_observation' : 'worker_dom_observation',
    workerSourceId: post.id,
    limitations,
    textStatus: typeof post.textStatus === 'string' ? post.textStatus : 'unverified',
    ...(post.textRecovery ? { textRecovery: structuredClone(post.textRecovery) } : {}),
    ...(post.textCompleteness ? { textCompleteness: post.textCompleteness } : {}),
    ...(post.identityComparison ? { identityComparison: structuredClone(post.identityComparison) } : {}),
    ...(post.permalinkProvenance ? { permalinkProvenance: post.permalinkProvenance } : {}),
  };
  const block = {
    evidenceKey: evidenceKey(source, platformId, post.permalink, post.author, post.text),
    author: post.author,
    avatarUrl: typeof post.avatar === 'string' ? post.avatar : '',
    text: post.text,
    permalink: post.permalink,
    publishedAt: typeof post.publishedAt === 'string' && post.publishedAt ? post.publishedAt : null,
    platformId,
    contentKind: typeof post.contentKind === 'string' ? post.contentKind : 'post',
    relationshipType: typeof post.relationshipType === 'string' ? post.relationshipType : 'original',
    parentPermalink: typeof post.parentPermalink === 'string' ? post.parentPermalink : '',
    quotedPost: source === 'x' && Array.isArray(post.quotedPost?.media)
      ? {...preserveMap(post.quotedPost), media: projectXPlayback(structuredClone(post.quotedPost.media.slice(0, 20)), xMediaPolicy)}
      : preserveMap(post.quotedPost),
    ...(Array.isArray(post.directContext)
      ? {directContext:structuredClone(post.directContext.slice(0,source==='x' ? 8 : 12))} : {}),
    engagement: preserveMap(post.engagement),
    presentation,
    attachments: ['instagram','linkedin'].includes(source) && Array.isArray(post.attachments) ? structuredClone(post.attachments.slice(0,20)) : [],
    media,
    links: ['x','facebook','instagram','linkedin'].includes(source) && Array.isArray(post.links) ? structuredClone(post.links.slice(0,20)) : [],
    mediaRecovery: recovery,
    captureQuality: quality,
    feedPosition,
  };
  const candidateQualityPolicy = source === 'x' ? xCandidateQualityPolicy
    : source === 'instagram' ? instagramCandidateQualityPolicy : source === 'linkedin' ? linkedinCandidateQualityPolicy : null;
  if (candidateQualityPolicy) {
    const assessment = candidateQualityPolicy.assess(block,
      Object.getOwnPropertyDescriptor(post, 'qualityFacts')?.value, post.textCompleteness, expected);
    if (assessment) {
      quality.assessment = assessment;
      if (assessment.issues.some(issue => issue.code === 'video_stream_not_resolved')) {
        recovery.status = 'partial';
        recovery.outcome = 'unresolved';
        recovery.unknownVideo = 'unresolved';
        recovery.limitation = 'video_stream_not_resolved';
        quality.limitations = [...new Set([...limitations.filter(code => code !== 'video_playback_unverified'),
          'video_stream_not_resolved'])];
      }
    }
  }
  return block;
}

function isVerifiedStructuredVideo(source, item) {
  if (!item || item.kind !== 'video' || typeof item.posterUrl !== 'string' || typeof item.playbackUrl !== 'string') return false;
  try {
    const poster = new URL(item.posterUrl);
    const playback = new URL(item.playbackUrl);
    if ([poster, playback].some(url => url.protocol !== 'https:' || url.username || url.password || url.port)) return false;
    if (source === 'x') {
      const imageFormat = /\.(?:avif|gif|jpe?g|png|webp)$/i.test(poster.pathname)
        || /^(?:avif|gif|jpe?g|png|webp)$/i.test(poster.searchParams.get('format') || '');
      const supportedPoster = /^\/(?:ext_tw_video_thumb|amplify_video_thumb|tweet_video_thumb)\//i.test(poster.pathname)
        && /\.(?:avif|gif|jpe?g|png|webp)$/i.test(poster.pathname)
        || /^\/media\//i.test(poster.pathname) && imageFormat && item.pairing === 'same_video_media_entity';
      return poster.hostname === 'pbs.twimg.com'
        && supportedPoster
        && playback.hostname === 'video.twimg.com'
        && /^\/(?:amplify_video|ext_tw_video|tweet_video)\//i.test(playback.pathname)
        && /\.mp4$/i.test(playback.pathname);
    }
    const allowed = host => ['fbcdn.net', 'fbsbx.com'].some(suffix => host === suffix || host.endsWith(`.${suffix}`));
    return allowed(poster.hostname.toLowerCase())
      && /\.(?:avif|gif|jpe?g|png|webp)$/i.test(poster.pathname)
      && allowed(playback.hostname.toLowerCase())
      && /\.mp4$/i.test(playback.pathname);
  } catch { return false; }
}

// These counts describe assessed blocks only. They grant no admission authority.
function terminalAssessmentCounts(blocks) {
  const reports = blocks.map(block => block.captureQuality?.assessment).filter(Boolean);
  if (!reports.length) return {};
  return {terminalAssessmentCounts: {
    assessed: reports.length,
    complete: reports.filter(report => report.verdict === 'complete').length,
    unresolvedVideo: reports.filter(report => report.issues.some(issue => issue.code === 'video_stream_not_resolved')).length,
  }};
}

export function toObservation({ source, requestedUrl, snapshots, provenance, capturedAt, stopReason, performedScrolls, scrollStopReason, frontier, freshness, captureMode = 'owned_worker', xMediaPolicy = null, xCandidateQualityPolicy = null, instagramCandidateQualityPolicy = null, linkedinCandidateQualityPolicy = null }) {
  const first = snapshots[0] || {};
  const hasPosts = snapshots.some(snapshot => (snapshot.posts || []).length > 0);
  const linkedinPermalinkRecoveryFailures = source === 'linkedin'
    ? snapshots.flatMap((snapshot, index) =>
      projectLinkedInPermalinkRecoveryFailures(snapshot, index).linkedinPermalinkRecoveryFailures ?? []).slice(0, 8) : [];
  const linkedinAnchorMismatchPolls = source === 'linkedin'
    ? snapshots.flatMap((snapshot, index) =>
      projectLinkedInAnchorMismatchPolls(snapshot, index).linkedinAnchorMismatchPolls ?? []).slice(0, 8) : [];
  const linkedinAnchorGeometrySamples = source === 'linkedin'
    ? snapshots.flatMap((snapshot, index) =>
      projectLinkedInAnchorGeometrySamples(snapshot, index).linkedinAnchorGeometrySamples ?? []).slice(0, 8) : [];
  const domainSnapshots = snapshots.map((snapshot, index) => {
    const previousIds = new Set(snapshots.slice(0, index).flatMap(value => (value.posts || []).map(post => post.id)));
    // Suppress exact replays only. A new observation can enrich an earlier post.
    const bounded = Array.isArray(snapshot.posts) ? snapshot.posts.slice(0, 20) : [];
    const posts = [...new Map(bounded.map(post => [JSON.stringify(post), post])).values()];
    const uniqueIds = new Set(posts.map(post => post.id));
    const counts = { candidates: Number.isInteger(snapshot.candidateCount) ? snapshot.candidateCount : posts.length };
    const candidateDiagnostics = snapshot.candidateDiagnostics && typeof snapshot.candidateDiagnostics === 'object'
      ? structuredClone(snapshot.candidateDiagnostics) : undefined;
    const blocks = posts.map((post, position) => toBlock(source, post, position, captureMode, xMediaPolicy,
      xCandidateQualityPolicy, instagramCandidateQualityPolicy, linkedinCandidateQualityPolicy));
    const qualityReports = [{ ...terminalAssessmentCounts(blocks), status: 'unverified', mode: captureMode === 'browser_quiet_hidden' ? 'quiet_dom_observation' : 'worker_dom_observation', candidateCount: counts.candidates,
      observedPostCount: posts.length, rejected: Number.isInteger(snapshot.rejected) ? snapshot.rejected : 0,
      rejectionReasons: preserveMap(snapshot.rejectionReasons) }];
    return {
      index,
      adapterVersion: typeof snapshot.adapterVersion === 'string' ? snapshot.adapterVersion : 'unknown',
      selectorStrategy: typeof snapshot.discoveryStrategy === 'string' ? snapshot.discoveryStrategy : 'worker_visible_dom',
      selectorCounts: counts,
      selectorCandidateCount: counts.candidates,
      structuralCandidateCount: candidateDiagnostics?.structuralCandidates || 0,
      visibleContainerCount: posts.length,
      ...(candidateDiagnostics ? { candidateDiagnostics } : {}),
      capturedAt: snapshot.capturedAt || capturedAt,
      scrollY: Number.isFinite(snapshot.scroll?.y) ? Math.trunc(snapshot.scroll.y) : 0,
      viewportHeight: Number.isFinite(snapshot.scroll?.viewportHeight) ? Math.trunc(snapshot.scroll.viewportHeight) : 0,
      newCandidateCount: [...uniqueIds].filter(id => !previousIds.has(id)).length,
      blocks,
      qualityReports,
    };
  });
  const last = snapshots.at(-1) || first;
  const status = hasPosts ? 'partial' : 'unverified';
  const structuredMediaResolution = {
    schema: captureSchemas.structuredMediaResolution,
    snapshotCount: boundedDiagnosticCount(snapshots.length),
    includedSnapshotCount: Math.min(snapshots.length, MAX_STRUCTURED_MEDIA_DIAGNOSTIC_SNAPSHOTS),
    truncated: snapshots.length > MAX_STRUCTURED_MEDIA_DIAGNOSTIC_SNAPSHOTS,
    snapshots: snapshots.slice(0, MAX_STRUCTURED_MEDIA_DIAGNOSTIC_SNAPSHOTS)
      .map((snapshot, index) => structuredMediaDiagnosticSnapshot(snapshot?.structuredMediaResolution, index)),
  };
  return {
    source,
    pageUrl: requestedUrl,
    pageTitle: typeof last.title === 'string' ? last.title.slice(0, 1000) : '',
    capturedAt,
    snapshots: domainSnapshots,
    coverage: {
      status,
      captureMode,
      captureStatus: 'captured_partial',
      stopReason,
      ...(Number.isSafeInteger(performedScrolls) && performedScrolls >= 0 ? { performedScrolls } : {}),
      ...(typeof scrollStopReason === 'string' && scrollStopReason ? { scrollStopReason } : {}),
      ...terminalAssessmentCounts(domainSnapshots.flatMap(snapshot => snapshot.blocks)),
      observedBlockCount: domainSnapshots.reduce((sum, snapshot) => sum + snapshot.blocks.length, 0),
      observedUniqueIdCount: new Set(snapshots.flatMap(snapshot => (snapshot.posts || []).map(post => post.id))).size,
      loginRequired: last.loginRequired === true,
      challengeDetected: last.challengeDetected === true,
      sourceUnavailable: last.sourceUnavailable === true,
      authenticatedUiObserved: last.authenticatedUiObserved === true,
      documentReady: last.documentReady === true,
      ...projectSourceReadiness(last),
      ...(['x','instagram','linkedin'].includes(source) ? projectDOMShadow(last) : {}),
      ...(source === 'linkedin' && snapshots.some(snapshot => projectLinkedInRecoveryBlockers(snapshot).linkedinRecoveryBlockers?.length)
        ? { linkedinRecoveryBlockers: snapshots.flatMap((snapshot, index) => projectLinkedInRecoveryBlockers(snapshot, index).linkedinRecoveryBlockers ?? []).slice(0, 8) } : {}),
      ...(linkedinPermalinkRecoveryFailures.length ? { linkedinPermalinkRecoveryFailures } : {}),
      ...(linkedinAnchorMismatchPolls.length ? { linkedinAnchorMismatchPolls } : {}),
      ...(linkedinAnchorGeometrySamples.length ? { linkedinAnchorGeometrySamples } : {}),
      ...(source === 'x' && last.xObserverRegistration ? { xResponseObserver: {
        registration: last.xObserverRegistration,
        diagnostics: last.xResponseObserver ?? null,
      } } : {}),
      structuredMediaResolution,
      ...(first.quoteIdentityProbe ? { quoteIdentityProbe: structuredClone(first.quoteIdentityProbe) } : {}),
      ...(frontier ? { frontier: structuredClone(frontier) } : {}),
      ...(freshness ? { freshness: structuredClone(freshness) } : {}),
      provenance,
    },
  };
}

function structuredMediaDiagnosticSnapshot(summary, index) {
  const value = summary && typeof summary === 'object' && !Array.isArray(summary) ? summary : {};
  const allowedStatuses = new Set(['not_needed', 'unavailable', 'bounded', 'observed', 'unresolved']);
  return {
    snapshotIndex: index,
    status: allowedStatuses.has(value.status) ? value.status : 'not_recorded',
    available: typeof value.available === 'boolean' ? value.available : null,
    bounded: typeof value.bounded === 'boolean' ? value.bounded : null,
    resolverBounded: typeof value.resolverBounded === 'boolean' ? value.resolverBounded : null,
    ...Object.fromEntries(STRUCTURED_MEDIA_DIAGNOSTIC_COUNTS.map(key => [key,
      boundedDiagnosticCount(value[key], key === 'additionalMediaInspectedBytes' ? 32_000_000 : 1_000_000)])),
  };
}

function boundedDiagnosticCount(value, maximum = 1_000_000) {
  return Number.isSafeInteger(value) && value >= 0 && value <= maximum ? value : null;
}

export function captureError(code, message) {
  return Object.assign(new Error(message), { code });
}
