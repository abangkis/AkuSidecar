export const MAX_TIMELINE_MEDIA = 20;
export const TIMELINE_CAROUSEL_THRESHOLD = 5;

export function boundedTimelineMedia(values, maximum = MAX_TIMELINE_MEDIA, source = "") {
  const limit = Number.isFinite(Number(maximum))
    ? Math.max(1, Math.min(MAX_TIMELINE_MEDIA, Math.trunc(Number(maximum))))
    : MAX_TIMELINE_MEDIA;
  const media = [];
  const seen = new Map();
  for (const value of Array.isArray(values) ? values : []) {
    const identity = timelineMediaIdentity(value, source);
    const previousIndex = identity ? seen.get(identity) : undefined;
    if (previousIndex !== undefined) {
      const previous = media[previousIndex];
      const priority = playbackRank(value) - playbackRank(previous);
      if (priority > 0 || (!priority && mediaArea(value) > mediaArea(previous))) media[previousIndex] = value;
      continue;
    }
    if (identity) seen.set(identity, media.length);
    media.push(value);
    if (media.length >= limit) break;
  }
  return media;
}

// Only use playback candidates already admitted by the Timeline URL policies.
function playbackRank(value) {
  return value.inlinePlaybackUrl ? 2 : value.hlsPlaylist ? 1 : 0;
}

function timelineMediaIdentity(value, source) {
  const rawURL = value?.displayUrl || value?.posterUrl || value?.url;
  if (typeof rawURL !== "string" || source !== "x") return null;
  try {
    const url = new URL(rawURL);
    if (url.hostname.toLowerCase() !== "pbs.twimg.com") return null;
    if (url.origin === "https://pbs.twimg.com" && !url.username && !url.password && !/%2f|%5c/i.test(url.pathname)) {
      const video = /^\/(amplify_video|ext_tw_video)_thumb\/(\d{1,30})\//.exec(url.pathname);
      if (video) return "x-video:" + video[1] + ":" + video[2];
      const tweet = /^\/tweet_video_thumb\/([\w-]+)(?:\.(?:jpe?g|png|webp))?$/i.exec(url.pathname);
      if (tweet) return "x-video:tweet_video:" + tweet[1];
    }
    const match = url.pathname.match(/^\/media\/([^/]+?)(?:\.(?:jpe?g|png|gif|webp|avif))?$/i);
    return match ? `x:pbs-media:${match[1]}` : null;
  } catch {
    return null;
  }
}

function mediaArea(value) {
  const width = Number(value?.width) || 0;
  const height = Number(value?.height) || 0;
  return width * height;
}

export function shouldUseTimelineCarousel(values) {
  return Array.isArray(values) && values.length >= TIMELINE_CAROUSEL_THRESHOLD;
}

export function normalizeTimelineCarouselIndex(index, count) {
  const total = Math.max(0, Math.trunc(Number(count) || 0));
  if (total === 0) return 0;
  return Math.max(0, Math.min(total - 1, Math.trunc(Number(index) || 0)));
}

export function moveTimelineCarouselIndex(index, delta, count) {
  return normalizeTimelineCarouselIndex(
    normalizeTimelineCarouselIndex(index, count) + Math.trunc(Number(delta) || 0),
    count,
  );
}

export function timelineCarouselDotIndexes(count, index, maximumVisible = 7) {
  const total = Math.max(0, Math.trunc(Number(count) || 0));
  if (total === 0) return [];
  const visible = Math.max(1, Math.min(total, Math.trunc(Number(maximumVisible) || 7)));
  const current = normalizeTimelineCarouselIndex(index, total);
  const start = Math.max(0, Math.min(total - visible, current - Math.floor(visible / 2)));
  return Array.from({ length: visible }, (_, offset) => start + offset);
}

export function mediaViewerCanPan({ scrollWidth = 0, scrollHeight = 0, clientWidth = 0, clientHeight = 0 } = {}) {
  const values = [scrollWidth, scrollHeight, clientWidth, clientHeight].map(Number);
  if (values.some((value) => !Number.isFinite(value))) return false;
  const [width, height, viewportWidth, viewportHeight] = values;
  return width > viewportWidth + 1 || height > viewportHeight + 1;
}

export function mediaViewerPanPosition({ startLeft = 0, startTop = 0, startX = 0, startY = 0, x = 0, y = 0 } = {}) {
  const values = [startLeft, startTop, startX, startY, x, y].map(Number);
  if (values.some((value) => !Number.isFinite(value))) return null;
  const [left, top, originX, originY, currentX, currentY] = values;
  return {
    left: left - (currentX - originX),
    top: top - (currentY - originY),
  };
}
