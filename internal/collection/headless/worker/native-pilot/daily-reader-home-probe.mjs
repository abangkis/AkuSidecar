import {performance} from 'node:perf_hooks';
import {createBatchBootstrap} from './shared/x-batch-bootstrap.mjs';
import {READER_HOME_SAMPLE_EXPRESSION} from './shared/x-native-observation-policy.mjs';
import {readerHomeTimeout, waitForDailyReaderHome} from './daily-reader-home.mjs';

// Runs once at the deadline, on the probe-owned tab. Only a fixed label leaves the page.
function inspectRenderedHome() {
  if (document.documentURI?.startsWith('chrome-error://')) return 'browser_error';
  if (location.origin !== 'https://x.com') return 'other_origin';
  if (['/i/flow/login','/login'].includes(location.pathname)) return 'sign_in_route';
  if (location.pathname !== '/home') return 'other_x_page';
  const visible = el => {
    const style = getComputedStyle(el);
    const box = el.getBoundingClientRect();
    return style.visibility === 'visible' && style.display !== 'none' && box.width > 0 &&
      box.height > 0 && box.top < innerHeight && box.left < innerWidth && box.bottom > 0 && box.right > 0;
  };
  const has = selector => Array.from(document.querySelectorAll(selector)).some(visible);
  if (has('article[data-testid="tweet"], main [data-testid="tweetText"]')) return 'timeline_post';
  const listPermalinks = document.querySelectorAll('main section[aria-labelledby] li [role="link"] a[href*="/status/"]');
  if (Array.from(listPermalinks).some(link => /^\/[\w]+\/status\/\d+\/?$/.test(link.getAttribute('href')) && visible(link))) return 'timeline_post';
  if (has('input[autocomplete="username"], input[autocomplete="current-password"]')) return 'sign_in_form';
  if (has('[data-testid="error-detail"], [data-testid="errorRetry"]')) return 'error';
  // Visible page text is inspected locally only when no post is in view.
  const body = (document.body?.innerText ?? '').trim().slice(0, 4096);
  if (/verify (?:that )?you are human|verif(?:y|ying) you are human|checking your browser/i.test(body)) return 'verification_prompt';
  if (/something went wrong|try reloading|browser is no longer supported|ada yang salah|terjadi kesalahan/i.test(body)) return 'error';
  if (has('a[href="/login"], a[href^="/i/flow/login"], [data-testid="loginButton"]')) return 'sign_in_prompt';
  if (has('main [data-testid="emptyState"]')) return 'empty_state';
  if (has('[role="progressbar"], [aria-busy="true"], #placeholder, #react-root > svg')) return 'loading_indicator';
  if (body) return 'other_visible_text';
  return has('img, svg, canvas, iframe, video') ? 'graphics_only' : 'no_recognized_content';
}

export const READER_HOME_SURFACE_EXPRESSION = '(' + inspectRenderedHome.toString() + ')()';
const surfaceStates = new Set(['browser_error','other_origin','sign_in_route','other_x_page','timeline_post','sign_in_form',
  'error','verification_prompt','sign_in_prompt','empty_state','loading_indicator','other_visible_text','graphics_only','no_recognized_content']);

// Only the new Home tab is attached. No collector or network observer is created.
export async function probeDailyReaderHome(transport) {
  const tab = createBatchBootstrap({
    call:(method, params, ms) => transport.call(method, params, '', ms ?? 5000),
    reserveTarget:id => transport.reserveTarget(id),
    releaseTarget:id => transport.releaseTarget(id),
  });
  const result = {outcome:'probe_failed', cleanup:'uncertain', pageState:'unknown', phase:'create', polls:0, elapsedMS:0,
    homeSamples:0, accountSwitcherVisibleSamples:0, profileLinkVisibleSamples:0, timeoutSurface:'unobserved'};
  let session, start;
  try {
    const targetId = await tab.begin();
    result.phase = 'attach';
    const attached = await transport.call('Target.attachToTarget', {targetId, flatten:true}, '', 5000);
    if (typeof attached.sessionId !== 'string' || !attached.sessionId) throw new Error('attach_failed');
    session = attached.sessionId;
    transport.reserveSession(session);
    result.phase = 'enable';
    await transport.call('Page.enable', {}, session, 5000);
    result.phase = 'sample';
    start = performance.now();
    await waitForDailyReaderHome(async () => {
      result.polls++;
      const response = await transport.call('Runtime.evaluate', {
        expression:READER_HOME_SAMPLE_EXPRESSION, returnByValue:true, awaitPromise:false, userGesture:false,
      }, session, 5000);
      const sample = response.result?.value;
      if (response.exceptionDetails) throw new Error('sample_failed');
      if (['both','account_only','profile_only','neither'].includes(sample)) {
        result.pageState = 'home';
        result.homeSamples++;
        if (sample === 'both' || sample === 'account_only') result.accountSwitcherVisibleSamples++;
        if (sample === 'both' || sample === 'profile_only') result.profileLinkVisibleSamples++;
      } else if (['sign_in','other_x_page','other_origin'].includes(sample)) {
        result.pageState = sample;
      } else {
        throw new Error('sample_failed');
      }
      return {ready:sample === 'both'};
    }, () => { if (!transport.alive()) throw new Error('reader_closed'); });
    result.outcome = 'ready';
  } catch (error) {
    if (error === readerHomeTimeout) {
      result.outcome = 'reader_home_timeout';
      result.elapsedMS = Math.round(performance.now() - start);
      try {
        const snapshot = await transport.call('Runtime.evaluate', {
          expression:READER_HOME_SURFACE_EXPRESSION, returnByValue:true, awaitPromise:false, userGesture:false,
        }, session, 2000);
        if (!snapshot.exceptionDetails && surfaceStates.has(snapshot.result?.value)) result.timeoutSurface = snapshot.result.value;
      } catch { /* Preserve the original timeout and continue with tab cleanup. */ }
    }
  } finally {
    if (start !== undefined && result.outcome !== 'reader_home_timeout') result.elapsedMS = Math.round(performance.now() - start);
    try {
      await tab.close();
      if (session) transport.releaseSession(session);
      result.cleanup = 'verified';
    } catch { /* Keep the reservation when close could not be verified. */ }
  }
  return result;
}
