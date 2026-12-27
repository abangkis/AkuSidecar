import { boundedTimelineMedia, mediaViewerCanPan, mediaViewerPanPosition, moveTimelineCarouselIndex, normalizeTimelineCarouselIndex, shouldUseTimelineCarousel, timelineCarouselDotIndexes } from "./timeline-media-carousel.js";
import { collectionModeState } from "./collection-mode.js";
import { reserveMediaDimensions } from "./timeline-media-layout.js";
import { attachTimelineHls } from "./timeline-hls-player.js";
import { resolveVideo, currentVideoCandidate, instagramRangeUrl } from "./video-playback-resolver.js";
import { createTimelineVideoQuality } from "./timeline-video-quality.js";
import { createInstagramRecoveryStatus, instagramResumeMs } from "./instagram-recovery-status.js";
import { instagramExpiryHint, observeInstagramPlayback } from "./instagram-playback-diagnostics.js";

export function createTimelineMedia({
  attachHls = attachTimelineHls,
  $, buildMediaRecaptureButton, buildForegroundRecaptureOffer, configureNativePostLink, getPlaybackRecovery, refreshTimeline, recordUIActivity, safeMediaUrl, safePlaybackUrl, safeSourceUrl, showNotice, sourceDescriptor, sourceLabel, state
}) {
  let inlineVideoVisibilityObserver = null;
  const hlsPlaybackSessions = new WeakMap();
  const retiredPlayers = new WeakSet();
  // The refresh replaces the entire card. Keep playback details on the new
  // control only; queued callbacks retain neither the old DOM nor the entry.
  const instagramPosters = new WeakMap();
  let playSequence = 0;
  const selectedAssets = new Map();
  const instagramStatus = createInstagramRecoveryStatus();

  function phaseHandler(key, url, deadline) {
    return (phase, retryAfter) => {
      if (phase === "removed") instagramStatus.clear(key);
      else instagramStatus.set(key, url, phase, retryAfter, Math.max(0, deadline - performance.now()));
    };
  }

  function resumeAfterRefresh(sequence, index, target, deadline) {
    return (id, failedUrl) => {
      const key = id + ":" + (target?.assetRef ?? index);
      const manual = sequence !== playSequence || performance.now() >= deadline || document.hidden
        || state?.bootstrap?.settings?.autoplay === "never";
      // Clear the timer even if the refreshed card has left the Timeline.
      instagramStatus.clear(key);
      // A completed job does not guarantee that the Timeline reload succeeded.
      const media = state?.timelineItems?.find(item => item.id === id)?.evidence?.media;
      const current = target ? media?.find(m => m.videoIdentity?.assetRef === target.assetRef) : media?.[index];
      if ((Array.isArray(state?.timelineItems) && !current) ||
          (target && current?.videoIdentity?.generation !== target.generation + 1)) {
        if (current?.playbackUrl === failedUrl) instagramStatus.set(key, failedUrl, "failed");
        showNotice("The updated video is unavailable. Select the current video to try again.");
        return false;
      }
      const choice = target && resolveVideo(current, media, "instagram", safePlaybackUrl);
      if (target && (!choice.inlinePlaybackUrl || choice.stale || !choice.target?.candidateRef)) {
        showNotice("No current video link is available. Refresh the video or open the native post.");
        return false;
      }
      if (current && (choice?.inlinePlaybackUrl || safePlaybackUrl(current.playbackUrl, "instagram")) === failedUrl) {
        instagramStatus.set(key, failedUrl, "failed");
        showNotice("The new video link is unavailable. Retry or open the native post.");
        return false;
      }
      for (const control of document.querySelectorAll("button.is-video-poster")) {
        const next = instagramPosters.get(control);
        if (next?.entry.id !== id || (target ? next.target?.assetRef !== target.assetRef : next.index !== index)) continue;
        const recovery = next.entry.evidence?.mediaRecovery;
        if (target && (next.target.candidateRef !== choice.target.candidateRef ||
            next.playbackUrl !== choice.inlinePlaybackUrl)) continue;
        if ((target ? next.target.generation !== target.generation + 1 : recovery?.reason !== "playback_error" || recovery.outcome !== "recovered")
          || next.playbackUrl === failedUrl || instagramExpiryHint(next.playbackUrl)) {
          instagramStatus.set(key, next.playbackUrl, "failed");
          return false;
        }
        instagramStatus.set(key, next.playbackUrl, "ready");
        if (manual) return;
        const rect = control.getBoundingClientRect();
        if (!rect.width || !rect.height || rect.bottom <= 0 || rect.top >= window.innerHeight
          || rect.right <= 0 || rect.left >= window.innerWidth) continue;
        showNotice("Starting Instagram video…");
        activateInlineVideo(next.shell, next, true);
        return;
      }
    };
  }

  function buildMedia(values, source, contentKind = "", nativePostUrl = "", entry = null, role = "primary") {
    const raw = Array.isArray(values) ? values : [];
    const isVideo = m => m.kind === "video" || m.kind === "video_poster";
    const ambiguous = role === "quote" || raw.filter(isVideo).length > 1;
    const media = boundedTimelineMedia(raw.map((value, mediaIndex) => ({
      ...value, mediaIndex, role, ambiguous,
      displayUrl: safeMediaUrl(value.posterUrl || value.url),
      ...resolveVideo(value, raw, source, safePlaybackUrl),
    })).filter(value => value.displayUrl), undefined, source);
    if (!media.length) return null;
    const isVideoMedia = value => isVideo(value) || (contentKind === "video" && media.length === 1);
    const imageMedia = media.filter((value) => !isVideoMedia(value));
    if (shouldUseTimelineCarousel(media)) {
      return buildTimelineMediaCarousel({
        media,
        imageMedia,
        isVideoMedia,
        source,
        nativePostUrl,
        entry,
      });
    }
    const gallery = document.createElement("div");
    gallery.className = `source-layout-media media-count-${media.length}`;
    for (const value of media) {
      const isVideo = isVideoMedia(value);
      if (isVideo) {
        gallery.append(buildVideoMedia(value, source, nativePostUrl, entry));
        continue;
      }
      gallery.append(buildImageMediaControl(value, source, imageMedia));
    }
    return gallery;
  }

  function buildTimelineMediaCarousel({ media, imageMedia, isVideoMedia, source, nativePostUrl, entry }) {
    const carousel = document.createElement("section");
    carousel.className = `source-layout-media source-layout-media-carousel media-count-${media.length}`;
    carousel.tabIndex = 0;
    carousel.setAttribute("role", "region");
    carousel.setAttribute("aria-label", `${sourceLabel(source)} post media carousel`);

    const stage = document.createElement("div");
    stage.className = "source-layout-media-carousel-stage";
    const viewport = document.createElement("div");
    viewport.className = "source-layout-media-carousel-viewport";
    const previous = document.createElement("button");
    previous.type = "button";
    previous.className = "source-layout-media-carousel-previous";
    previous.setAttribute("aria-label", "Previous post image");
    previous.textContent = "‹";
    const next = document.createElement("button");
    next.type = "button";
    next.className = "source-layout-media-carousel-next";
    next.setAttribute("aria-label", "Next post image");
    next.textContent = "›";
    stage.append(viewport, previous, next);

    const navigation = document.createElement("div");
    navigation.className = "source-layout-media-carousel-navigation";
    const dots = document.createElement("div");
    dots.className = "source-layout-media-carousel-dots";
    dots.setAttribute("aria-hidden", "true");
    const status = document.createElement("span");
    status.className = "source-layout-media-carousel-status";
    status.setAttribute("aria-live", "polite");
    navigation.append(dots, status);
    carousel.append(stage, navigation);

    const carouselKey = entry?.id ? String(entry.id) + (media[0].role === "quote" ? "|quote" : "") : null;
    const selected = carouselKey && selectedAssets.get(carouselKey);
    const selectedIndex = selected ? media.findIndex(m => m.target?.assetRef === selected) : -1;
    let currentIndex = normalizeTimelineCarouselIndex(
      selectedIndex >= 0 ? selectedIndex : carouselKey ? state.timelineCarouselIndexes.get(carouselKey) : 0,
      media.length,
    );
    let suppressOpenUntil = 0;

    function show(index) {
      if (currentIndex !== index) playSequence++;
      currentIndex = normalizeTimelineCarouselIndex(index, media.length);
      if (carouselKey) state.timelineCarouselIndexes.set(carouselKey, currentIndex);
      const value = media[currentIndex];
      if (carouselKey) {
        selectedAssets.delete(carouselKey);
        if (value.target) selectedAssets.set(carouselKey, value.target.assetRef);
        if (selectedAssets.size > 128) selectedAssets.delete(selectedAssets.keys().next().value);
      }
      stopObservingInlineVideoVisibilityWithin(viewport);
      viewport.replaceChildren(isVideoMedia(value)
        ? buildVideoMedia(value, source, nativePostUrl, entry)
        : buildImageMediaControl(value, source, imageMedia, () => Date.now() >= suppressOpenUntil));
      previous.disabled = currentIndex === 0;
      next.disabled = currentIndex === media.length - 1;
      status.textContent = `${currentIndex + 1} of ${media.length}`;
      dots.replaceChildren(...timelineCarouselDotIndexes(media.length, currentIndex).map((index, offset, indexes) => {
        const dot = document.createElement("span");
        dot.className = "source-layout-media-carousel-dot";
        dot.classList.toggle("is-current", index === currentIndex);
        dot.classList.toggle("is-window-edge", (
          offset === 0 && index > 0 ||
          offset === indexes.length - 1 && index < media.length - 1
        ));
        return dot;
      }));
    }

    function move(delta) {
      playSequence++;
      show(moveTimelineCarouselIndex(currentIndex, delta, media.length));
    }

    previous.addEventListener("click", () => move(-1));
    next.addEventListener("click", () => move(1));
    carousel.addEventListener("keydown", (event) => {
      if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
      event.preventDefault();
      move(event.key === "ArrowLeft" ? -1 : 1);
    });

    let pointerStart = null;
    viewport.addEventListener("pointerdown", (event) => {
      if (!event.isPrimary || event.button !== 0 || event.target.closest("video")) return;
      pointerStart = { id: event.pointerId, x: event.clientX, y: event.clientY, captured: false };
    });
    viewport.addEventListener("pointermove", (event) => {
      if (!pointerStart || pointerStart.id !== event.pointerId || pointerStart.captured) return;
      const deltaX = event.clientX - pointerStart.x;
      const deltaY = event.clientY - pointerStart.y;
      if (Math.abs(deltaX) < 10 && Math.abs(deltaY) < 10) return;
      if (Math.abs(deltaX) <= Math.abs(deltaY)) {
        pointerStart = null;
        return;
      }
      pointerStart.captured = true;
      viewport.setPointerCapture?.(event.pointerId);
    });
    viewport.addEventListener("pointerup", (event) => {
      if (!pointerStart || pointerStart.id !== event.pointerId) return;
      const deltaX = event.clientX - pointerStart.x;
      const deltaY = event.clientY - pointerStart.y;
      pointerStart = null;
      if (Math.abs(deltaX) < 40 || Math.abs(deltaX) <= Math.abs(deltaY)) return;
      suppressOpenUntil = Date.now() + 300;
      event.preventDefault();
      move(deltaX < 0 ? 1 : -1);
    });
    viewport.addEventListener("pointercancel", () => { pointerStart = null; });

    show(currentIndex);
    return carousel;
  }

  function buildImageMediaControl(value, source, imageMedia, canOpen = () => true) {
    const control = document.createElement("button");
    control.type = "button";
    control.className = "source-layout-media-item";
    const imageIndex = imageMedia.indexOf(value);
    control.setAttribute("aria-label", `Open image ${imageIndex + 1} of ${imageMedia.length} in viewer`);
    const image = document.createElement("img");
    reserveMediaDimensions(image, value);
    image.src = value.displayUrl;
    image.alt = value.alt || `${sourceLabel(source)} post media`;
    image.loading = "lazy";
    image.referrerPolicy = "no-referrer";
    control.append(image);
    control.addEventListener("click", () => {
      if (!canOpen()) return;
      openMedia(imageMedia.map((entry) => entry.displayUrl), imageIndex);
    });
    return control;
  }

  function buildVideoMedia(value, source, nativePostUrl, entry = null) {
    const shell = document.createElement("div");
    shell.className = "source-layout-video-shell";
    const hlsPlaylist = value.inlinePlaybackUrl ? null : value.hlsPlaylist;
    const index = value.mediaIndex ?? 0;
    const target = value.target;
    const allowRecovery = !value.videoConflict && Boolean(target || !value.ambiguous && !value.videoIdentity);
    const stale = value.stale && allowRecovery;
    const key = source === "instagram" && entry?.id && value.inlinePlaybackUrl ? entry.id + ":" + (target?.assetRef ?? index) : null;
    const phase = key && instagramStatus.phaseFor(key, value.inlinePlaybackUrl);
    const canPlayInline = Boolean(value.inlinePlaybackUrl || hlsPlaylist) && (!value.stale || stale) && (!phase || phase === "ready");
    const details = {
      width: value.width, height: value.height, playbackUrl: value.inlinePlaybackUrl,
      hlsPlaylist, posterUrl: value.displayUrl, alt: value.alt, source, nativePostUrl, entry,
      index, target, allowRecovery, alternative: value.alternative, videoRecovery: value.videoRecovery,
    };
    const control = buildVideoPosterControl({
      width: value.width,
      height: value.height,
      posterUrl: value.displayUrl,
      alt: value.alt,
      source,
      nativePostUrl,
      stale: stale && canPlayInline, playInline: canPlayInline ? () => activateInlineVideo(shell, details) : null,
      unavailable: !canPlayInline && !phase
        ? value.rejected?.includes("ownership_conflict") ? "Video unverified" : "Video link unavailable"
        : "",
    });
    shell.append(control);
    if (target && entry?.id && !entry.id.startsWith("ad:") && nativePostUrl && buildMediaRecaptureButton) {
      if (state.foregroundRecaptureOffers?.has(entry.id + ":" + target.assetRef)
        && state.bootstrap?.collectionRuntime?.effective !== "headless") {
        shell.append(buildForegroundRecaptureOffer(entry, target));
      } else if (!target.candidateRef) {
        shell.append(buildMediaRecaptureButton(entry, "unresolved_video", target));
      }
    }
    if (key) {
      instagramPosters.set(control, { ...details, shell });
      instagramStatus.bind(shell, key, value.inlinePlaybackUrl, () => activateInlineVideo(shell, details, false, true));
    }
    return shell;
  }

  function buildVideoPosterControl({ posterUrl, alt, source, nativePostUrl, width, height, stale = false, playInline = null, unavailable = "" }) {
    const canPlayInline = typeof playInline === "function";
    const reason = ["x", "instagram", "linkedin"].includes(source) && !canPlayInline ? unavailable : "";
    const control = document.createElement(canPlayInline || !nativePostUrl ? "button" : "a");
    if (control.tagName === "BUTTON") control.type = "button";
    control.className = "source-layout-media-item is-video-poster";
    const image = document.createElement("img");
    reserveMediaDimensions(image, { width, height });
    image.src = posterUrl;
    image.alt = alt || `${sourceLabel(source)} video poster`;
    image.loading = "lazy";
    image.referrerPolicy = "no-referrer";
    control.append(image);

    const cue = document.createElement("span");
    cue.className = "source-layout-video-cue";
    cue.setAttribute("aria-hidden", "true");
    cue.textContent = reason && nativePostUrl ? "↗" : "▶";
    control.append(cue);
    if (!canPlayInline || stale) {
      const label = document.createElement("span");
      label.className = "source-layout-video-label";
      if (reason) label.textContent = nativePostUrl ? reason + " · Open post" : reason;
      else label.textContent = stale ? "Refresh and play" : nativePostUrl ? (source === "instagram" ? "Open native post" : "Play on native post") : "Video preview";
      control.append(label);
    }

    if (canPlayInline) {
      control.setAttribute("aria-label", `${stale ? "Refresh and play" : "Play"} ${sourceLabel(source)} video in AkuBrowser`);
      control.addEventListener("click", playInline);
    } else if (nativePostUrl) {
      control.addEventListener("click", () => { playSequence++; });
      configureNativePostLink(control, nativePostUrl, source);
      control.setAttribute("aria-label", (reason ? reason + ". " : "") + `Open ${sourceLabel(source)} native post to play video`);
    } else {
      control.disabled = true;
      control.setAttribute("aria-label", `${sourceLabel(source)} video preview; native post unavailable`);
    }
    return control;
  }

  function activateInlineVideo(shell, { playbackUrl, hlsPlaylist, posterUrl, alt, source, nativePostUrl, width, height, entry = null, index = 0, target, videoRecovery, allowRecovery = true, alternative, fallbackAttempt = false, rangeAttempt = false, deadline = performance.now() + instagramResumeMs, previousCodecError = false }, automatic = false, retry = false) {
    if (!shell || shell.querySelector("video.source-layout-inline-video")) return;
    if (rangeAttempt && (!target || !state?.timelineItems)) return;
    let rangeUrl;
    if (target && state?.timelineItems) {
      const current = state.timelineItems.find(item => item.id === entry?.id)
        ?? state.timelineAds?.find(item => item.id === entry?.id);
      const media = [...(current?.evidence?.media ?? []), ...(current?.evidence?.quotedPost?.media ?? [])];
      const matches = currentVideoCandidate(media, target);
      const choice = matches && resolveVideo(matches, fallbackAttempt ? [] : media, source, safePlaybackUrl);
      if (source === "instagram" && matches && matches.playbackUrl === choice?.inlinePlaybackUrl) {
        rangeUrl = instagramRangeUrl(current, matches);
      }
      if (!choice || !(choice.inlinePlaybackUrl || choice.hlsPlaylist) || (rangeAttempt && !rangeUrl) ||
          ((fallbackAttempt || rangeAttempt) && choice.target?.candidateRef !== target.candidateRef)) {
        playSequence++;
        showNotice("Video changed. Select the current video to try again.");
        if (!automatic) void refreshTimeline?.({ preserveScroll: true });
        return;
      }
      // Expiry and available variants can change between render and Play.
      playbackUrl = choice.inlinePlaybackUrl;
      hlsPlaylist = choice.hlsPlaylist;
      target = choice.target;
      alternative = fallbackAttempt ? null : choice.alternative;
    }
    const control = shell.querySelector(".source-layout-media-item");
    if (!control) return;
    const key = source === "instagram" && entry?.id ? entry.id + ":" + (target?.assetRef ?? index) : null;
    if (key) instagramStatus.clear(key);
    let sequence = ++playSequence;
    const video = document.createElement("video");
    reserveMediaDimensions(video, { width, height });
    video.className = "source-layout-inline-video";
    video.controls = true;
    video.playsInline = true;
    video.preload = "none";
    video.poster = posterUrl;
    const expired = source === "instagram" && !hlsPlaylist && instagramExpiryHint(playbackUrl);
    const reportRejection = source === "instagram"
      ? observeInstagramPlayback(video, videoRecovery ?? (target ? null : entry?.evidence?.mediaRecovery), {
        expired, automatic,
        onVerified: () => {
          if (shell.querySelector("video.source-layout-inline-video") === video) {
            showNotice("Instagram video playback verified.");
          }
        },
      }) : null;
    video.setAttribute("aria-label", `${sourceLabel(source)} video`);
    video.addEventListener("play", () => {
      if (fallbackUsed || retiredPlayers.has(video) || !video.isConnected || video.paused) return;
      // A resumed native control is a new intent, unlike a queued play
      // event from a superseded player that never actually resumed.
      if (cancelled) {
        sequence = ++playSequence;
        deadline = performance.now() + instagramResumeMs;
        automatic = false;
      } else if (sequence !== playSequence) {
        video.pause();
        return;
      }
      cancelled = false;
      pauseOtherInlineVideos(video);
      recordUIActivity(false);
    });
    video.addEventListener("timeupdate", () => {
      if (!video.paused) recordUIActivity(false);
    });

    let receivedMetadata = false;
    if (rangeUrl) video.addEventListener("loadedmetadata", () => { receivedMetadata = true; }, { once: true });
    let fallbackUsed = false;
    let cancelled = false;
    video.addEventListener("pause", () => { if (!video.error && !fallbackUsed) cancelled = true; });
    let qualityControl;
    const useNativeFallback = (failure) => {
      if (fallbackUsed || cancelled || retiredPlayers.has(video) || sequence !== playSequence || video.error?.code === 1) return;
      const codecError = video.error?.code === 4 || video.error?.code === 3 || failure?.name === "NotSupportedError";
      // A failed initial load can precede metadata. Never replace a player
      // that already progressed, was paused, or belongs to a different card.
      const tryRange = rangeUrl && !rangeAttempt && !fallbackAttempt && !expired && !hlsPlaylist && !receivedMetadata &&
        !document.hidden && performance.now() < deadline && video.readyState === 0 && video.currentTime === 0 &&
        (video.error?.code === 4 || (!video.error && failure?.name === "NotSupportedError"));
      fallbackUsed = true;
      if (!hlsPlaybackSessions.has(video)) qualityControl?.dispose();
      retireInlineVideo(video);
      if (!video.isConnected) return;
      video.replaceWith(buildVideoPosterControl({
        width,
        height,
        posterUrl,
        alt,
        source,
        nativePostUrl,
        unavailable: "Playback failed",
      }));
      if (alternative && !automatic && !fallbackAttempt &&
          alternative.target?.assetRef === target?.assetRef && alternative.target?.generation === target?.generation &&
          (alternative.playbackUrl || alternative.hlsPlaylist?.url) !== (playbackUrl || hlsPlaylist?.url)) {
        activateInlineVideo(shell, { ...alternative, posterUrl, alt, source, nativePostUrl, width, height,
          entry, index, deadline, previousCodecError: codecError, allowRecovery, fallbackAttempt: true });
        return;
      }
      if (tryRange) {
        activateInlineVideo(shell, { playbackUrl, posterUrl, alt, source, nativePostUrl, width, height,
          entry, index, target, videoRecovery, deadline, allowRecovery, rangeAttempt: true }, automatic, retry);
        return;
      }
      if (automatic) {
        instagramStatus.set(key, playbackUrl, "failed");
        showNotice("The updated video could not play. Open the native post to watch it.");
      } else if (allowRecovery && (!hlsPlaylist || target) && !(previousCodecError && codecError)) {
        queueInlinePlaybackRecovery(entry, source, playbackUrl || hlsPlaylist?.url,
          key ? resumeAfterRefresh(sequence, index, target, deadline) : undefined,
          key ? phaseHandler(key, playbackUrl, deadline) : undefined, retry, target);
      }
    };
    video.addEventListener("error", useNativeFallback, { once: true });

    control.replaceWith(video);
    if (expired) {
      // Reuse the native link and serial queue without assigning the stale src.
      useNativeFallback();
      return;
    }
    observeInlineVideoVisibility(video);
    // Assigning src only after the explicit click keeps Timeline rendering from
    // creating a passive request to the source video CDN.
    if (hlsPlaylist) {
      try {
        let session;
        qualityControl = createTimelineVideoQuality(quality => session?.setQuality(quality));
        shell.append(qualityControl.element);
        session = attachHls(video, {
          ...hlsPlaylist,
          onState: playbackState => { if (!fallbackUsed) qualityControl.update(playbackState); },
          onError: useNativeFallback,
        });
        if (fallbackUsed) { session.dispose(); return; }
        hlsPlaybackSessions.set(video, {
          dispose() { qualityControl.dispose(); session.dispose(); },
        });
        session.ready.catch(error => {
          if (error?.name !== "AbortError") useNativeFallback();
        });
      } catch {
        // A synchronous HLS capability or policy failure cannot be fixed
        // by capturing a new URL.
        allowRecovery = false;
        useNativeFallback();
        return;
      }
    } else {
      video.src = rangeAttempt ? rangeUrl : playbackUrl;
    }
    const playback = video.play();
    if (playback?.catch) {
      playback.catch(error => {
        if (retiredPlayers.has(video)) return;
        reportRejection?.(error);
        if (error?.name === "AbortError") { cancelled = true; return; }
        if (error?.name === "NotAllowedError") cancelled = true;
        if (error?.name !== "NotAllowedError" && (video.error || error?.name === "NotSupportedError")) useNativeFallback(error);
        else if (video.isConnected && sequence === playSequence) {
          showNotice("Select Play in the video controls to start playback.");
        }
      });
    }
  }

  function queueInlinePlaybackRecovery(entry, source, playbackUrl, onRecovered, onPhase, retry = false, target) {
    const descriptor = sourceDescriptor(source);
    if (
      descriptor?.playbackRecoveryCapability !== "native_post_recapture" ||
      !entry?.id || !safeSourceUrl(entry.item?.sourceUrl || entry.evidence?.permalink, source) ||
      (!target && !safePlaybackUrl(playbackUrl, source))
    ) return;
    const queued = getPlaybackRecovery().enqueue({ id: entry.id, source, playbackUrl, onRecovered, onPhase, retry, target });
    if (source === "instagram" && !queued) {
      showNotice("Video refresh is pending or limited. Try again later or open the native post.");
    } else if (queued && !playbackRecoveryReady()) {
      showNotice("Video refresh queued. It will run when collection is ready.");
    }
    drainPlaybackRecovery();
  }

  function playbackRecoveryReady() {
    const runtime = state.bootstrap?.collectionRuntime;
    return Boolean(state.bootstrap && !state.bootstrapLoading && !state.bootstrapError && !state.sidecarEpochReloading
      && !state.session && !state.pollInFlight && !state.mediaRecaptureActive && !state.closingNativeReaders
      && !state.bootstrap.calibration?.active && state.bootstrap.onboarding?.status === "completed"
      && !runtime?.nativeReaderOnly && !(runtime?.activeLeases > 0)
      && collectionModeState(runtime, state.bootstrap.bridge?.compatible).canCollect);
  }

  function drainPlaybackRecovery() {
    void getPlaybackRecovery().drain().catch((error) => globalThis.AkuWebDiagnostics?.issue("video_refresh_queue", error));
  }

  function pauseOtherInlineVideos(activeVideo) {
    for (const video of document.querySelectorAll("video.source-layout-inline-video")) {
      if (video !== activeVideo && !video.paused) video.pause();
    }
  }

  function observeInlineVideoVisibility(video) {
    if (!(video instanceof HTMLVideoElement) || !("IntersectionObserver" in window)) return;
    if (!inlineVideoVisibilityObserver) {
      inlineVideoVisibilityObserver = new IntersectionObserver((entries, observer) => {
        for (const entry of entries) {
          const observedVideo = entry.target;
          if (!observedVideo.isConnected) {
            retireInlineVideo(observedVideo);
            continue;
          }
          if (!entry.isIntersecting && !observedVideo.paused) observedVideo.pause();
        }
      }, { threshold: 0 });
    }
    inlineVideoVisibilityObserver.observe(video);
  }

  function stopObservingInlineVideoVisibility(video) {
    retiredPlayers.add(video);
    inlineVideoVisibilityObserver?.unobserve(video);
    hlsPlaybackSessions.get(video)?.dispose();
    hlsPlaybackSessions.delete(video);
  }

  // Retire before resetting the element. A late error or aborted play promise
  // belongs to the old card and must not start recovery on its replacement.
  function retireInlineVideo(video) {
    if (retiredPlayers.has(video)) return;
    stopObservingInlineVideoVisibility(video);
    video.pause();
    video.removeAttribute("src");
    video.load?.();
  }

  function stopObservingInlineVideoVisibilityWithin(root) {
    for (const video of root?.querySelectorAll?.("video.source-layout-inline-video") ?? []) {
      retireInlineVideo(video);
    }
  }

  function openMedia(media, index) {
    state.media = media;
    state.mediaIndex = index;
    state.mediaZoomPreset = "fit";
    state.mediaZoomFactor = 1;
    state.mediaZoomManual = false;
    const viewer = $("#media-viewer");
    viewer.showModal();
    renderMedia();
    viewer.focus({ preventScroll: true });
  }

  function moveMedia(delta) {
    if (!state.media.length) return;
    state.mediaIndex = moveTimelineCarouselIndex(state.mediaIndex, delta, state.media.length);
    renderMedia();
  }

  function renderMedia() {
    endMediaPan();
    state.mediaZoomManual = false;
    const image = $("#media-viewer-image");
    image.removeAttribute("style");
    $("#media-viewer-surface").removeAttribute("style");
    image.src = state.media[state.mediaIndex] ?? "";
    $("#media-viewer-canvas").scrollTo(0, 0);
    syncMediaPanAffordance();
    $("#media-viewer-count").textContent = `${state.mediaIndex + 1} of ${state.media.length}`;
    $("#media-viewer-previous").disabled = state.media.length < 2 || state.mediaIndex === 0;
    $("#media-viewer-next").disabled = state.media.length < 2 || state.mediaIndex === state.media.length - 1;
  }

  function mediaZoomMetrics() {
    const canvas = $("#media-viewer-canvas");
    const image = $("#media-viewer-image");
    if (!canvas.clientWidth || !canvas.clientHeight || !image.naturalWidth || !image.naturalHeight) return null;
    const fitScale = Math.min(canvas.clientWidth / image.naturalWidth, canvas.clientHeight / image.naturalHeight);
    return {
      canvas,
      image,
      surface: $("#media-viewer-surface"),
      fitScale,
      fitWidth: image.naturalWidth * fitScale,
      fitHeight: image.naturalHeight * fitScale,
    };
  }

  function applyMediaZoom(factor, focalPoint = null) {
    const metrics = mediaZoomMetrics();
    if (!metrics) return;
    const { canvas, image, surface, fitScale, fitWidth, fitHeight } = metrics;
    const bounded = Math.min(12, Math.max(0.1, factor));
    const focusX = focalPoint?.x ?? canvas.clientWidth / 2;
    const focusY = focalPoint?.y ?? canvas.clientHeight / 2;
    const oldWidth = Math.max(canvas.scrollWidth, canvas.clientWidth);
    const oldHeight = Math.max(canvas.scrollHeight, canvas.clientHeight);
    const ratioX = (canvas.scrollLeft + focusX) / oldWidth;
    const ratioY = (canvas.scrollTop + focusY) / oldHeight;
    const width = fitWidth * bounded;
    const height = fitHeight * bounded;
    image.style.width = `${width}px`;
    image.style.height = `${height}px`;
    surface.style.width = `${Math.max(canvas.clientWidth, width)}px`;
    surface.style.height = `${Math.max(canvas.clientHeight, height)}px`;
    state.mediaZoomFactor = bounded;
    $("#media-viewer-scale").textContent = `${Math.round(fitScale * bounded * 100)}%`;
    canvas.scrollLeft = ratioX * Math.max(canvas.scrollWidth, canvas.clientWidth) - focusX;
    canvas.scrollTop = ratioY * Math.max(canvas.scrollHeight, canvas.clientHeight) - focusY;
    syncMediaPanAffordance();
  }

  function syncMediaPanAffordance() {
    const canvas = $("#media-viewer-canvas");
    const pannable = mediaViewerCanPan(canvas);
    canvas.classList.toggle("is-pannable", pannable);
    if (!pannable && state.mediaPanPointerId !== null) endMediaPan();
  }

  function mediaPanStartedOnScrollbar(event, canvas) {
    const rect = canvas.getBoundingClientRect();
    const verticalGutter = Math.max(0, canvas.offsetWidth - canvas.clientWidth);
    const horizontalGutter = Math.max(0, canvas.offsetHeight - canvas.clientHeight);
    return (verticalGutter > 0 && event.clientX >= rect.right - verticalGutter)
      || (horizontalGutter > 0 && event.clientY >= rect.bottom - horizontalGutter);
  }

  function beginMediaPan(event) {
    const canvas = $("#media-viewer-canvas");
    if (!$("#media-viewer").open || event.button !== 0 || !event.isPrimary) return;
    if (!mediaViewerCanPan(canvas) || mediaPanStartedOnScrollbar(event, canvas)) return;
    state.mediaPanPointerId = event.pointerId;
    state.mediaPanStartX = event.clientX;
    state.mediaPanStartY = event.clientY;
    state.mediaPanStartLeft = canvas.scrollLeft;
    state.mediaPanStartTop = canvas.scrollTop;
    canvas.classList.add("is-panning");
    canvas.setPointerCapture?.(event.pointerId);
    event.preventDefault();
  }

  function moveMediaPan(event) {
    if (state.mediaPanPointerId !== event.pointerId) return;
    const canvas = $("#media-viewer-canvas");
    const position = mediaViewerPanPosition({
      startLeft: state.mediaPanStartLeft,
      startTop: state.mediaPanStartTop,
      startX: state.mediaPanStartX,
      startY: state.mediaPanStartY,
      x: event.clientX,
      y: event.clientY,
    });
    if (!position) return;
    canvas.scrollLeft = position.left;
    canvas.scrollTop = position.top;
    event.preventDefault();
  }

  function endMediaPan(event = null) {
    if (event && state.mediaPanPointerId !== event.pointerId) return;
    const canvas = $("#media-viewer-canvas");
    const pointerId = state.mediaPanPointerId;
    if (pointerId !== null && canvas.hasPointerCapture?.(pointerId)) {
      canvas.releasePointerCapture?.(pointerId);
    }
    state.mediaPanPointerId = null;
    canvas.classList.remove("is-panning");
  }

  function syncMediaZoomPresetControl() {
    const button = $("#media-viewer-zoom");
    const target = state.mediaZoomPreset === "fit" ? "zoom" : "fit";
    button.textContent = target === "fit" ? "Fit" : "Zoom";
    button.setAttribute("aria-label", target === "fit" ? "Snap image to fit" : "Snap image to actual size");
    button.title = target === "fit" ? "Snap image to fit" : "Snap image to actual size";
  }

  function snapMediaZoom(preset) {
    const metrics = mediaZoomMetrics();
    state.mediaZoomPreset = preset === "zoom" ? "zoom" : "fit";
    state.mediaZoomManual = false;
    syncMediaZoomPresetControl();
    if (!metrics) return;
    const target = state.mediaZoomPreset === "zoom" ? 1 / metrics.fitScale : 1;
    applyMediaZoom(target);
  }

  function adjustMediaZoom(multiplier, focalPoint = null) {
    if (!mediaZoomMetrics()) return;
    state.mediaZoomManual = true;
    applyMediaZoom(state.mediaZoomFactor * multiplier, focalPoint);
  }

  return {
    buildMedia, buildTimelineMediaCarousel, buildImageMediaControl, buildVideoMedia, buildVideoPosterControl, activateInlineVideo, queueInlinePlaybackRecovery, playbackRecoveryReady, drainPlaybackRecovery, pauseOtherInlineVideos, observeInlineVideoVisibility, stopObservingInlineVideoVisibility, stopObservingInlineVideoVisibilityWithin, openMedia, moveMedia, renderMedia, mediaZoomMetrics, applyMediaZoom, syncMediaPanAffordance, mediaPanStartedOnScrollbar, beginMediaPan, moveMediaPan, endMediaPan, syncMediaZoomPresetControl, snapMediaZoom, adjustMediaZoom
  };
}
