import test from 'node:test';
import assert from 'node:assert/strict';
import vm from 'node:vm';
import { readFile } from 'node:fs/promises';
import { capturePrimitivesFor } from '../capture-primitives.mjs';

const shared = await readFile(new URL('../../../../../../AkuBridge/capture-primitives.js', import.meta.url), 'utf8');
const mediaPolicy = await readFile(new URL('../../../../../../AkuBridge/bounded-capture-policy.js', import.meta.url), 'utf8');
const extractor = await readFile(new URL('../vendor/x-extract.js', import.meta.url), 'utf8');
const quoteResolver = await readFile(new URL('../vendor/x-quote-identity.js', import.meta.url), 'utf8');

function fixture({ detail = true, replaceRoute = false, pageNodes = [], challengeDom = false,
  loginRequired = false, emptyFeed = false, rejectCandidate = false, authenticated = false,
  homeEmptyText, markerVisible = true, busy = false, readyState = 'complete' } = {}) {
  const permalink = 'https://x.com/owner/status/2106867448746021278';
  const location = { href: detail ? permalink : 'https://x.com/home', hostname: 'x.com', pathname: detail ? '/owner/status/2106867448746021278' : '/home' };
  const textNode = text => ({ nodeType: 1, tagName: 'DIV', childNodes: [{ nodeType: 3, nodeValue: text }], innerText: text,
    querySelectorAll: () => [] });
  let root = textNode('Short excerpt'), more = true, clicks = 0;
  const button = { innerText: '… Show more', textContent: '… Show more', click() {
    clicks++; root = textNode('Full captured text. '.repeat(25)); more = false;
    if (replaceRoute) location.href = 'https://x.com/other/status/2106867448746021279';
  } };
  const time = { dateTime: '2026-10-05T00:00:00Z', closest: () => ({ href: permalink }) };
  const container = { querySelector: selector => selector === 'text' ? root : null,
    querySelectorAll: selector => selector === 'text' ? [root] : selector === 'time' ? [time] : selector === 'more' && more ? [button] : [],
    getBoundingClientRect: () => ({ top: 0, bottom: 200, height: 200 }) };
  let discoveries = 0;
  const adapter = { version: 'fixture', discoverCandidates: () => {
    discoveries++;
    return { candidates: emptyFeed ? [] : [container] };
  }, findQuotedRoot: () => null,
    findAuthor: () => rejectCandidate ? null : 'Owner', findAvatar: () => null, contentRootSelector: 'text',
    extractText: (_, helpers) => helpers.structuredText(root), extractSemantics: () => ({}), extractQuotedPost: () => null,
    contentExpansion: { buttonSelector: 'more', attempts: 2, intervalMs: 1, restorable: false },
    imageSelector: 'img', mediaHosts: [], mediaAcquisition: { detectExpectedKinds: () => [] }, loginRequired: () => loginRequired,
    feedRootPresent: () => !detail };
  const pageElement = (tagName, attributes = {}, children = []) => ({
    nodeType: 1, tagName: tagName.toUpperCase(), childNodes: children,
    getAttribute: name => attributes[name] ?? null,
    matches: selector => selector === 'article[data-testid="tweet"]'
      ? tagName.toLowerCase() === 'article' && attributes['data-testid'] === 'tweet'
      : selector === '[data-testid="tweetText"]' ? attributes['data-testid'] === 'tweetText'
      : selector === '[data-testid="quoteTweet"]' ? attributes['data-testid'] === 'quoteTweet' : false,
  });
  const body = pageElement('body', {}, pageNodes);
  const emptyMarker = homeEmptyText && {
    innerText: homeEmptyText, checkVisibility: () => markerVisible,
    getBoundingClientRect: () => ({ top: 20, bottom: 80, left: 20, right: 250, width: 230, height: 60 }),
  };
  const context = vm.createContext({ URL, setTimeout, location, AkuSourceAdapters: { get: () => adapter },
    innerHeight: 900, innerWidth: 1200, scrollY: 0,
    document: { querySelector: selector => {
      if (challengeDom && selector === '#challenge-running') return {};
      if (authenticated && selector === '[data-testid="SideNav_AccountSwitcher_Button"]') return {};
      if (busy && selector === 'main [data-testid="primaryColumn"] [role="progressbar"]') return {};
      if (selector === 'main [data-testid="primaryColumn"] [data-testid="emptyState"]') return emptyMarker ?? null;
      return null;
    }, body, readyState, visibilityState: 'visible', title: 'Fixture', scrollingElement: { scrollHeight: 1000 } } });
  vm.runInContext(shared + '\n' + mediaPolicy + '\n' + quoteResolver + '\n' + extractor, context);
  return { context, clicks: () => clicks, discoveries: () => discoveries };
}

test('X Home requires a visible explicit empty marker on a ready, signed-in feed with no candidates', async () => {
  const home = { detail: false, emptyFeed: true, authenticated: true, homeEmptyText: 'No posts yet' };
  for (const [name, overrides, expected] of [
    ['explicit empty state', {}, true],
    ['zero without a marker', { homeEmptyText: undefined }, false],
    ['unrelated empty-state copy', { homeEmptyText: 'Something went wrong. Try reloading.' }, false],
    ['hidden marker', { markerVisible: false }, false],
    ['loading feed', { busy: true }, false],
    ['incomplete document', { readyState: 'interactive' }, false],
    ['missing account UI', { authenticated: false }, false],
    ['post route', { detail: true }, undefined],
    ['rejected structural candidate', { emptyFeed: false, rejectCandidate: true }, false],
  ]) {
    const { context } = fixture({ ...home, ...overrides });
    const snapshot = await context.AkuWorkerExtractor.collect();
    assert.equal(snapshot.xHomeFeed?.explicitEmpty, expected, name);
    if (overrides.rejectCandidate) {
      assert.equal(snapshot.posts.length, 0);
      assert.equal(snapshot.xHomeFeed.structuralCandidates, 1);
      assert.equal(snapshot.rejected, 1);
    }
  }
});

test('X detail requires an explicit grant before expanding text', async () => {
  const detail = fixture();
  await detail.context.AkuWorkerExtractor.collect();
  assert.equal(detail.clicks(), 0);
});

test('worker uses shared expansion with replacement DOM and preserves feed click policy', async () => {
  const detail = fixture();
  detail.context.AkuWorkerCapturePolicy = {allowContentExpansion: true};
  const expanded = (await detail.context.AkuWorkerExtractor.collect()).posts[0];
  assert.equal(detail.clicks(), 1);
  assert.equal(expanded.textStatus, 'expanded');
  assert.equal(expanded.textCompleteness, 'expanded');
  assert.ok(expanded.text.length > 400);
  assert.equal(expanded.identityComparison.agrees, true);
  const feed = fixture({ detail: false });
  feed.context.AkuWorkerCapturePolicy = {allowContentExpansion: true};
  const partial = (await feed.context.AkuWorkerExtractor.collect()).posts[0];
  assert.equal(feed.clicks(), 0);
  assert.equal(partial.textStatus, 'requires_permalink_capture');
  assert.equal(partial.textCompleteness, 'partial');
});

test('worker route change remains unresolved instead of declaring text recovery verified', async () => {
  const fixtureValue = fixture({ replaceRoute: true });
  fixtureValue.context.AkuWorkerCapturePolicy = {allowContentExpansion: true};
  const post = (await fixtureValue.context.AkuWorkerExtractor.collect()).posts[0];
  assert.equal(post.textStatus, 'navigation_changed');
  assert.notEqual(post.textCompleteness, 'recovery_verified');
});

test('Node recovery consumes the identical shared asset and fails closed when missing', () => {
  const assets = [{ relative: 'AkuBridge/capture-primitives.js', content: shared }];
  const primitives = capturePrimitivesFor(assets);
  assert.equal(primitives, capturePrimitivesFor(assets));
  assert.equal(primitives.evaluateTextReplacement({ originalText: 'short', recoveredText: 'longer text', identityMatches: false, resolved: true }), false);
  assert.equal(primitives.canonicalizeXPermalink('https://user@x.com/a/status/12345'), null);
  assert.throws(() => capturePrimitivesFor([]), /asset is required/);
});

test('headless X collector stops before candidate discovery or expansion on either challenge screen', async () => {
  const xPage = fixture({ pageNodes: [
    { nodeType: 3, nodeValue: "Let's confirm you are a human. Open the X app on your phone to continue." },
  ], loginRequired: true });
  const xResult = await xPage.context.AkuWorkerExtractor.collect();
  assert.equal(xResult.challengeDetected, true);
  assert.equal(xResult.challengeCategory, 'x_human_verification');
  assert.equal(xResult.loginRequired, false);
  assert.equal(xPage.discoveries(), 0);
  assert.equal(xPage.clicks(), 0);

  const cloudflare = fixture({ challengeDom: true });
  const cfResult = await cloudflare.context.AkuWorkerExtractor.collect();
  assert.equal(cfResult.challengeDetected, true);
  assert.equal(cfResult.challengeCategory, 'cloudflare');
  assert.equal(cloudflare.discoveries(), 0);
  assert.equal(cloudflare.clicks(), 0);
});

test('quoted tweet challenge phrases do not classify the page as an access challenge', async () => {
  const quotedPost = {
    nodeType: 1, tagName: 'ARTICLE', childNodes: [{
      nodeType: 1, tagName: 'DIV', childNodes: [{
        nodeType: 3, nodeValue: "Let's confirm you are a human. Open the X app on your phone to continue.",
      }],
      getAttribute: name => name === 'data-testid' ? 'quoteTweet' : null,
      matches: selector => selector === '[data-testid="quoteTweet"]',
    }],
    getAttribute: name => name === 'data-testid' ? 'tweet' : null,
    matches: selector => selector === 'article[data-testid="tweet"]',
  };
  const post = fixture({ pageNodes: [quotedPost] });
  const snapshot = await post.context.AkuWorkerExtractor.collect();
  assert.equal(snapshot.challengeDetected, false);
  assert.equal(snapshot.posts.length, 1);
  assert.ok(post.discoveries() > 0);
});

test('login-only X page remains a login state and is not promoted to a challenge', async () => {
  const page = fixture({
    pageNodes: [{ nodeType: 1, tagName: 'MAIN', childNodes: [{ nodeType: 3, nodeValue: 'Sign in to X. Email or username. Password.' }],
      getAttribute: () => null, matches: () => false }],
    loginRequired: true,
    emptyFeed: true,
  });
  const snapshot = await page.context.AkuWorkerExtractor.collect();
  assert.equal(snapshot.challengeDetected, false);
  assert.equal(snapshot.loginRequired, true);
});
