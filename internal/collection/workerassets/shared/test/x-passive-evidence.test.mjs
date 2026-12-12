import { OWNED_CAPTURE_CAPABILITIES, QUIET_CAPTURE_CAPABILITIES } from '../capture-capabilities.mjs';
import test from 'node:test';
import assert from 'node:assert/strict';
import vm from 'node:vm';
import {readFile} from 'node:fs/promises';
import {capturePrimitivesFor} from '../capture-primitives.mjs';
import {finalizeXReplyEvidence, prepareXPassiveEvidence, resolveXPassiveEvidence} from '../x-passive-evidence.mjs';
import {capture} from '../capture.mjs';
import {MAX_SINGLE_POST_BYTES, toObservation} from '../observation.mjs';

const bridge = new URL('../../../../../../AkuBridge/', import.meta.url);
const names = ['x-response-evidence-adapter.js', 'x-media-evidence-runtime.js', 'capture-primitives.js', 'bounded-capture-policy.js', 'capture-quality-policy.js',
  'source-adapter-runtime.js', 'adapters/x-adapter.js', 'shared-dom-engine/browser-runtime.js', 'adapters/x-dom-shadow.js',
  'diagnostics/state-core.js', 'diagnostics/recorder.js', 'diagnostics/x-reply.js'];
const templates = await Promise.all(names.map(async name => ({relative: 'AkuBridge/' + name,
  execute: !name.startsWith('x-') && !name.startsWith('diagnostics/'), content: await readFile(new URL(name, bridge), 'utf8')})));
for (const name of ['x-quote-identity.js', 'x-extract.js']) templates.push({relative: 'worker/vendor/' + name,
  execute: true, content: await readFile(new URL('../vendor/' + name, import.meta.url), 'utf8')});
const ownID = '2106867448746021278', parentID = '2106867448746021279';
const native = `https://x.com/owner/status/${ownID}`;
const poster = 'https://pbs.twimg.com/ext_tw_video_thumb/12345/pu/img/poster.jpg';
const playback = 'https://video.twimg.com/ext_tw_video/12345/pu/vid/720x720/video.mp4';
const avatar = 'https://pbs.twimg.com/profile_images/12345/owner_normal.jpg';
const envelope = candidates => ({type: 'AKU_X_RESPONSE_MEDIA_EVIDENCE', runtimeRevision: 'x-response-evidence-v2', candidates});
const post = (extra = {}) => ({id: ownID, permalink: native, author: 'Owner', text: 'DOM caption',
  avatarEvidenceKeys: [`x:status:${ownID}`, 'x:user:owner'], mediaExpected: ['video'], media: [{kind: 'video_poster', url: poster}], ...extra});
const candidate = (extra = {}) => ({candidateId: `x:status:${ownID}`, media: [{kind: 'video', url: poster,
  posterUrl: poster, playbackUrl: playback}], avatarUrl: avatar, ...extra});
const assets = () => templates.map(value => ({...value}));

async function registered(extra = {}) {
  const value = assets();
  const state = {sends: 0, reads: 0, result: envelope([candidate()])};
  const page = {send: async () => {state.sends++; return {identifier: 'observer'};},
    evaluate: async () => {state.reads++; return state.result;}, ...extra};
  const browser = {backend: 'owned_worker', captureCapabilities: OWNED_CAPTURE_CAPABILITIES};
  assert.equal(await prepareXPassiveEvidence({browser, page, assets: value, deadlineAt: Date.now() + 1000}), 'registered');
  return {browser, page, value, state};
}

test('observer registration is once per owned target and never modifies borrowed pages', async () => {
  const {browser, page, value, state} = await registered();
  assert.equal(await prepareXPassiveEvidence({browser, page, assets: value, deadlineAt: Date.now() + 1000}), 'registered');
  assert.equal(state.sends, 1);
  assert.equal(await prepareXPassiveEvidence({browser: {backend: 'browser_quiet_hidden'}, page,
    assets: value, deadlineAt: Date.now() + 1000}), 'not_applicable');
  assert.equal(state.sends, 1);
});

test('new-document media cache can validate the poster and playback URL before page capture starts', async () => {
  const context = vm.createContext({URL});
  await registered({send: async (_method, {source}) => {
    vm.runInContext(source, context);
    return {identifier: 'observer'};
  }});
  const cache = context.AkuXMediaEvidence.createCache();
  const evidence = candidate();
  cache.put(evidence.candidateId, evidence.media, 'x_response_graphql');
  assert.equal(cache.get(evidence.candidateId)[0]?.playbackUrl, playback);
});

test('hanging registration is bounded, failure-soft and cannot create duplicate late hooks', async () => {
  let sends = 0, finish;
  const page = {send: () => {sends++; return new Promise(resolve => {finish = resolve;});}};
  const parameters = {browser: {backend: 'owned_worker', captureCapabilities: OWNED_CAPTURE_CAPABILITIES}, page, assets: assets(), deadlineAt: Date.now() + 25};
  assert.equal(await prepareXPassiveEvidence(parameters), 'unavailable');
  assert.equal(await prepareXPassiveEvidence({...parameters, deadlineAt: Date.now() + 500}), 'unavailable');
  assert.equal(sends, 1);
  finish({identifier: 'late-observer'}); await Promise.resolve(); await Promise.resolve();
  assert.equal(await prepareXPassiveEvidence({...parameters, deadlineAt: Date.now() + 500}), 'registered');
});

test('passive video uses existing exact-owner, DOM-poster and MP4 admission', async () => {
  const {browser, page, value, state} = await registered();
  const input = post();
  const result = await resolveXPassiveEvidence({browser, page, assets: value, posts: [input], deadlineAt: Date.now() + 1000});
  assert.equal(result[0].media[0].playbackUrl, playback);
  assert.equal(result[0].avatar, avatar);
  assert.equal(result[0].media[0].provenance, 'x_response_graphql');
  assert.equal(result[0].mediaEvidence.passiveResponse.playbackUrlRecovered, true);
  assert.equal(input.media[0].kind, 'video_poster');
  state.result = envelope([]);
  const cached = await resolveXPassiveEvidence({browser, page, assets: value, posts: [post()], deadlineAt: Date.now() + 1000});
  assert.equal(cached[0].media[0].playbackUrl, playback);
  assert.equal(cached[0].mediaEvidence.passiveResponse.evidenceSource, 'worker_session_cache');
  const another = post({id: '2106867448746021280', permalink: 'https://x.com/owner/status/2106867448746021280', media: []});
  const next = await resolveXPassiveEvidence({browser, page, assets: value, posts: [another], deadlineAt: Date.now() + 1000});
  assert.equal(next[0].avatar, avatar, 'shared exact author key permits session avatar fallback');
});

test('foreign, duplicate, mismatched, unsafe and ambiguous passive evidence cannot upgrade media', async () => {
  for (const values of [
    [candidate({candidateId: `x:status:${parentID}`})],
    [candidate(), candidate()],
    [candidate({media: [{kind: 'video', posterUrl: 'https://pbs.twimg.com/ext_tw_video_thumb/999/pu/img/foreign.jpg', playbackUrl: playback}]})],
    [candidate({media: [{kind: 'video', posterUrl: poster, playbackUrl: 'https://video.twimg.com.evil.example/clip.mp4'}]})],
    [candidate({media: [{kind: 'video', posterUrl: poster, playbackUrl: 'https://video.twimg.com/ext_tw_video/12345/stream.m3u8'}]})],
  ]) {
    const {browser, page, value, state} = await registered(); state.result = envelope(values);
    const result = await resolveXPassiveEvidence({browser, page, assets: value, posts: [post()], deadlineAt: Date.now() + 1000});
    assert.equal(result[0].media[0].kind, 'video_poster');
    assert.equal(result[0].media[0].playbackUrl, undefined);
  }
  const {browser, page, value} = await registered();
  const result = await resolveXPassiveEvidence({browser, page, assets: value, posts: [post(), post()], deadlineAt: Date.now() + 1000});
  assert.ok(result.every(value => value.media[0].kind === 'video_poster'));
});

test('same response media-entity tuple can pair a generic poster without inventing its asset ID', async () => {
  const {browser, page, value, state} = await registered();
  const generic = 'https://pbs.twimg.com/media/generic-poster.jpg?name=large';
  state.result = envelope([candidate({media: [{kind: 'video', posterUrl: generic, playbackUrl: playback}]})]);
  const input = post({media: [{kind: 'video_poster', url: generic}]});
  const result = await resolveXPassiveEvidence({browser, page, assets: value, posts: [input], deadlineAt: Date.now() + 1000});
  assert.equal(result[0].media[0].playbackUrl, playback);
  assert.equal(result[0].media[0].pairing, 'same_video_media_entity');
  const unrelated = await resolveXPassiveEvidence({browser, page, assets: value,
    posts: [post({media: [{kind: 'video_poster', url: 'https://pbs.twimg.com/media/unrelated.jpg'}]})], deadlineAt: Date.now() + 1000});
  assert.equal(unrelated[0].media[0].kind, 'video_poster');
});

test('an existing inline video is not attributed to passive recovery of another unresolved poster', async () => {
  const {browser, page, value} = await registered();
  const original = {kind: 'video', playbackUrl: playback, provenance: 'x_main_structured_state'};
  const input = post({media: [original, {kind: 'video_poster', url: 'https://pbs.twimg.com/ext_tw_video_thumb/other/img/missing.jpg'}]});
  const result = await resolveXPassiveEvidence({browser, page, assets: value, posts: [input], deadlineAt: Date.now() + 1000});
  assert.equal(result[0].media[0].provenance, original.provenance);
  assert.equal(result[0].media[1].kind, 'video_poster');
  assert.equal(result[0].mediaEvidence.passiveResponse.playbackUrlRecovered, false);
});

test('expired deadline and borrowed backend cannot perform a passive evidence read', async () => {
  const {browser, page, value, state} = await registered();
  const input = [post()];
  await resolveXPassiveEvidence({browser, page, assets: value, posts: input, deadlineAt: Date.now() - 1});
  assert.equal(state.reads, 0);
  assert.equal(await resolveXPassiveEvidence({browser: {backend: 'browser_quiet_hidden'}, page, assets: value,
    posts: input, deadlineAt: Date.now() + 1000}), input);
  assert.equal(state.reads, 0);
});

test('late exact reply evidence is added to the requested post and serialized with its quote context', async () => {
  const quoteID = '2106867448746021280';
  const quote = {kind: 'quotes', provenance: 'observed_dom', capturedAt: '2026-10-12T00:00:00.000Z',
    target: {kind: 'post', id: quoteID, permalink: `https://x.com/i/status/${quoteID}`, text: 'Quoted text',
      author: 'Quoted author', hasMedia: false, availability: 'captured'}};
  const {browser, page, value, state} = await registered();
  state.result = envelope([candidate({media: [], avatarUrl: undefined, replyToId: parentID})]);
  const quoteParent = `https://x.com/i/status/${quoteID}`;
  const input = post({media: [], mediaExpected: [], relationshipType: 'quote', parentPermalink: quoteParent,
    directContext: [quote]});
  const [merged] = await resolveXPassiveEvidence({browser, page, assets: value, posts: [input], deadlineAt: Date.now() + 1000});
  assert.equal(merged.relationshipType, 'quote');
  assert.equal(merged.parentPermalink, quoteParent, 'reply enrichment must preserve the quote legacy edge');
  assert.deepEqual(Array.from(merged.directContext, relation => relation.kind), ['quotes', 'replies_to']);
  assert.equal(merged.directContext[0].target.id, quoteID);
  assert.deepEqual(structuredClone(merged.directContext[1]), {
    kind: 'replies_to', provenance: 'observed_response', capturedAt: merged.directContext[1].capturedAt,
    target: {kind: 'post', id: parentID, permalink: `https://x.com/i/status/${parentID}`,
      text: '', author: '', availability: 'reference_only'},
  });
  assert.equal(Number.isNaN(Date.parse(merged.directContext[1].capturedAt)), false);
  const observation = toObservation({source: 'x', requestedUrl: 'https://x.com/home',
    snapshots: [{posts: [merged]}], provenance: {}, capturedAt: '2026-10-12T00:00:00.000Z'});
  const block = observation.snapshots[0].blocks[0];
  assert.deepEqual(block.directContext.map(relation => relation.kind), ['quotes', 'replies_to']);
  assert.equal(block.directContext[1].target.id, parentID);
  assert.equal(block.directContext[1].target.availability, 'reference_only');
  assert.equal(JSON.stringify(observation).includes('PRIVATE_GRAPHQL_BODY'), false);

  state.result = envelope([]);
  const [uncached] = await resolveXPassiveEvidence({browser, page, assets: value,
    posts: [post({media: [], mediaExpected: []})], deadlineAt: Date.now() + 1000});
  assert.equal(uncached.directContext?.some(relation => relation.kind === 'replies_to') ?? false, false,
    'reply identity must not be learned into the Sidecar session cache');
});

test('foreign, duplicate, conflicting, self, unsafe and malformed reply identities are rejected safely', async () => {
  const otherID = '2106867448746021280';
  const reply = candidate({media: [], avatarUrl: undefined, replyToId: parentID});
  const cases = [
    {name: 'foreign owner', values: [candidate({candidateId: `x:status:${otherID}`, media: [], avatarUrl: undefined, replyToId: parentID})]},
    {name: 'mismatched requested post identity', values: [reply], input: post({id: otherID, media: [], mediaExpected: []})},
    {name: 'duplicate owner evidence', values: [reply, reply]},
    {name: 'self identity', values: [candidate({media: [], avatarUrl: undefined, replyToId: ownID})]},
    {name: 'unsafe permalink-shaped identity', values: [candidate({media: [], avatarUrl: undefined, replyToId: `https://x.com/i/status/${parentID}`})]},
    {name: 'malformed short identity', values: [candidate({media: [], avatarUrl: undefined, replyToId: '1234'})]},
    {name: 'no observed identity', values: []},
  ];
  for (const item of cases) {
    const {browser, page, value, state} = await registered();
    state.result = envelope(item.values);
    const [result] = await resolveXPassiveEvidence({browser, page, assets: value,
      posts: [item.input || post({media: [], mediaExpected: []})], deadlineAt: Date.now() + 1000});
    assert.equal(result.directContext?.some(relation => relation.kind === 'replies_to') ?? false, false, item.name);
  }

  const {browser: duplicateBrowser, page: duplicatePage, value: duplicateAssets, state: duplicateState} = await registered();
  duplicateState.result = envelope([
    candidate({media: [], avatarUrl: undefined, replyToId: parentID}),
    candidate({media: [], avatarUrl: undefined, replyToId: otherID}),
  ]);
  const [duplicateConflict] = await resolveXPassiveEvidence({browser: duplicateBrowser, page: duplicatePage,
    assets: duplicateAssets, posts: [post({media: [], mediaExpected: []})], deadlineAt: Date.now() + 1000});
  assert.equal(duplicateConflict.directContext?.some(relation => relation.kind === 'replies_to') ?? false, false);
  assert.equal(duplicateConflict.presentation.directContextStatus, 'ambiguous');

  const conflictingReply = {kind: 'replies_to', provenance: 'observed_dom', capturedAt: '2026-10-12T00:00:00.000Z',
    observedText: 'Replying to @parent', target: {kind: 'post', id: otherID,
      permalink: `https://x.com/owner/status/${otherID}`, text: 'Conflicting DOM parent', author: 'Parent', availability: 'captured'}};
  const quote = {kind: 'quotes', provenance: 'observed_dom', capturedAt: '2026-10-12T00:00:00.000Z',
    target: {kind: 'post', id: '2106867448746021281', permalink: 'https://x.com/owner/status/2106867448746021281',
      text: '', author: '', availability: 'reference_only'}};
  const {browser, page, value, state} = await registered();
  state.result = envelope([reply]);
  const [conflicted] = await resolveXPassiveEvidence({browser, page, assets: value,
    posts: [post({media: [], mediaExpected: [], directContext: [quote, conflictingReply]})], deadlineAt: Date.now() + 1000});
  assert.deepEqual(conflicted.directContext.map(relation => relation.kind), ['quotes']);
  assert.equal(conflicted.presentation.directContextStatus, 'ambiguous');

  const {browser: parentBrowser, page: parentPage, value: parentAssets, state: parentState} = await registered();
  parentState.result = envelope([reply]);
  const [parentConflict] = await resolveXPassiveEvidence({browser: parentBrowser, page: parentPage,
    assets: parentAssets, posts: [post({media: [], mediaExpected: [], relationshipType: 'reply',
      parentPermalink: `https://x.com/owner/status/${otherID}`, directContext: []})], deadlineAt: Date.now() + 1000});
  assert.deepEqual(parentConflict.directContext, []);
  assert.equal(parentConflict.parentPermalink, '', 'ambiguous evidence must not retain a selected reply parent');
  assert.equal(parentConflict.presentation.directContextStatus, 'ambiguous');
});

test('malformed optional reply evidence cannot erase a valid existing edge', () => {
  const capturedAt = '2026-10-12T00:00:00.000Z';
  const existing = {kind: 'replies_to', provenance: 'observed_dom', capturedAt,
    target: {kind: 'post', id: parentID, permalink: `https://x.com/owner/status/${parentID}`,
      text: 'Verified parent body', author: 'Parent', availability: 'captured'}};
  const malformed = {...existing, provenance: 'observed_response', target: {...existing.target,
    permalink: `https://x.com/owner/status/${ownID}`}};
  const original = post({relationshipType: 'reply', parentPermalink: existing.target.permalink,
    directContext: [existing]});
  for (const incoming of [[malformed], [existing, malformed]]) {
    const merged = capturePrimitivesFor(templates).mergeXReplyDirectContext(original, incoming);
    assert.deepEqual(merged, original);
    assert.equal(merged.directContext[0].target.id, parentID);
    assert.equal(merged.parentPermalink, existing.target.permalink);
  }
});

test('reply enrichment respects the eight-relation observation cap', async () => {
  const existing = Array.from({length: 8}, (_, index) => {
    const id = String(2106867448746021300 + index);
    return {kind: 'quotes', provenance: 'observed_dom', capturedAt: '2026-10-12T00:00:00.000Z',
      target: {kind: 'post', id, permalink: `https://x.com/owner/status/${id}`, text: '', author: '', availability: 'reference_only'}};
  });
  const {browser, page, value, state} = await registered();
  state.result = envelope([candidate({media: [], avatarUrl: undefined, replyToId: parentID})]);
  const [result] = await resolveXPassiveEvidence({browser, page, assets: value,
    posts: [post({media: [], mediaExpected: [], directContext: existing})], deadlineAt: Date.now() + 1000});
  assert.equal(result.directContext.length, 8);
  assert.ok(result.directContext.every(relation => relation.kind === 'quotes'));
});

test('capture grants expansion only to an owned round-one mutation-authorized page', async () => {
  for (const [backend, options, expected] of [
    ['owned_worker', {}, true], ['browser_quiet_hidden', {}, false],
    ['owned_worker', {sameTabMutationAllowed: false}, false],
    ['owned_worker', {pendingContentPolicy: 'detect_only'}, false],
  ]) {
    let policy;
    const page = {navigate: async () => ({}), evaluate: async expression => {
      if (expression.startsWith('globalThis.AkuWorkerCapturePolicy=')) policy = expression;
      if (expression === 'location.href') return 'https://x.com/home';
      if (expression.includes('AkuWorkerExtractor.collect()')) return JSON.stringify({posts: [post({media: [], mediaExpected: []})], documentReady: true});
      return null;
    }};
    await capture({backend, captureCapabilities: backend === 'browser_quiet_hidden' ? QUIET_CAPTURE_CAPABILITIES : OWNED_CAPTURE_CAPABILITIES,  forSource: async () => page}, {x: [{execute: false}, {execute: false}, {execute: false}]},
      'x', {scrolls: 0, captureTimeoutMs: 2000, sourceHydrationTimeoutMs: 1000, ...options});
    assert.ok(policy.includes(`allowContentExpansion:${expected}`));
  }
});

function domArticle() {
  const text = {nodeType: 1, tagName: 'DIV', innerText: 'DOM caption', childNodes: [{nodeType: 3, nodeValue: 'DOM caption'}],
    getAttribute: name => name === 'data-testid' ? 'tweetText' : null,
    querySelector: () => null, querySelectorAll: () => [], closest: () => null};
  const time = {dateTime: '2026-10-12T00:00:00Z', closest: () => ({href: native})};
  const author = {innerText: 'Owner'};
  return {innerText: 'DOM caption', getClientRects: () => [{}], getBoundingClientRect: () => ({height: 200, top: 0, bottom: 200}),
    querySelector: selector => selector === '[data-testid="User-Name"]' ? author : selector.includes('tweetText') ? text : null,
    querySelectorAll(selector) {
      if (selector === 'time') return [time];
      if (selector === '[data-testid="tweetText"]') return [text];
      if (selector === '[data-testid="User-Name"]') return [author];
      return [];
    }};
}

async function captureGraphQLReply(afterSnapshotRead) {
  const value = assets(), article = domArticle(), listeners = [], events = [];
  let context, boot, responseSent = false;
  const graphURL = 'https://x.com/i/api/graphql/query/HomeTimeline';
  const payload = {data: {tweet: {__typename: 'Tweet', rest_id: ownID,
    legacy: {full_text: 'PRIVATE_GRAPHQL_BODY', in_reply_to_status_id_str: parentID},
    core: {user_results: {result: {avatar: {image_url: avatar}, core: {screen_name: 'Owner'}}}}}}};
  const page = {
    async send(method, parameters) {assert.equal(method, 'Page.addScriptToEvaluateOnNewDocument'); boot = parameters.source; events.push('register'); return {identifier: 'observer'};},
    async navigate(url) {
      events.push('navigate'); assert.ok(boot, 'observer must precede source navigation');
      context = vm.createContext({URL, Response, Headers, ReadableStream, ReadableStreamDefaultReader,
        TextDecoder, Uint8Array, setTimeout, clearTimeout, queueMicrotask, location: new URL(url),
        innerHeight: 900, innerWidth: 1200, scrollY: 0,
        MutationObserver: class {observe() {} disconnect() {}},
        document: {visibilityState: 'visible', readyState: 'complete', title: 'Fixture', scrollingElement: {scrollHeight: 1000},
          body: {innerText: ''}, querySelector: () => null,
          querySelectorAll: selector => selector === 'article[data-testid="tweet"]' || selector === 'main article' ? [article] : []},
        fetch: async () => {const response = new Response(JSON.stringify(payload), {headers: {'content-type': 'application/json'}});
          Object.defineProperty(response, 'url', {value: graphURL}); return response;},
        addEventListener: (type, handler) => {if (type === 'message') listeners.push(handler);}, removeEventListener: () => {},
        postMessage(data) {for (const listener of [...listeners]) listener({source: this, origin: 'https://x.com', data});},
      });
      context.window = context;
      vm.runInContext(boot, context);
      return {};
    },
    async evaluate(expression) {
      const evaluated = await vm.runInContext(expression, context);
      if (expression.includes('AkuWorkerExtractor.collect()')) {
        const beforeResponse = JSON.parse(evaluated);
        assert.equal(beforeResponse.posts[0].directContext.some(relation => relation.kind === 'replies_to'), false,
          'the DOM snapshot must be collected before the response edge arrives');
        events.push('collect');
      }
      if (expression.includes('readXPassiveEvidenceInPage')) events.push('snapshot read');
      if (expression.includes('readFinalXReplyIdsInPage')) events.push('final read');
      if (!responseSent && expression.includes(afterSnapshotRead ? 'readXPassiveEvidenceInPage' : 'AkuWorkerExtractor.collect()')) {
        responseSent = true;
        await vm.runInContext(`fetch(${JSON.stringify(graphURL)})`, context);
        await new Promise(resolve => setTimeout(resolve, 30));
        assert.equal(vm.runInContext(`AkuXMediaEvidenceRuntime.lookupReplyTo('x:status:${ownID}')`, context), parentID,
          JSON.stringify(vm.runInContext('AkuXMediaEvidenceRuntime.responseDiagnostics()', context)));
        events.push('response');
      }
      return JSON.parse(JSON.stringify(evaluated ?? null));
    },
  };
  const browser = {backend: 'owned_worker', captureCapabilities: OWNED_CAPTURE_CAPABILITIES, forSource: async () => page};
  const output = await capture(browser, {x: value}, 'x', {scrolls: 0, captureTimeoutMs: 3000, sourceHydrationTimeoutMs: 1000});
  const block = output.snapshots[0].blocks[0];
  const observer = output.coverage.xResponseObserver;
  assert.equal(observer.registration, 'registered');
  assert.equal(observer.diagnostics.observerReady, true);
  assert.equal(observer.diagnostics.fetchHookActive, true);
  assert.equal(observer.diagnostics.parsedResponseCount, afterSnapshotRead ? 0 : 1);
  assert.deepEqual(events, afterSnapshotRead
    ? ['register', 'navigate', 'collect', 'snapshot read', 'response', 'final read']
    : ['register', 'navigate', 'collect', 'response', 'snapshot read', 'final read']);
  assert.equal(block.directContext.length, 1);
  assert.equal(block.directContext[0].target.id, parentID);
  assert.equal(block.directContext[0].provenance, 'observed_response');
  assert.equal(block.directContext[0].target.availability, 'reference_only');
  assert.equal(block.relationshipType, 'reply');
  assert.equal(block.parentPermalink, `https://x.com/i/status/${parentID}`);
  assert.deepEqual(JSON.parse(JSON.stringify(output.coverage.xReplyDiagnostics)), {
    schema: 'aku.x.reply-diagnostics.v1', complete: true,
    candidates: [{ snapshotIndex: 0, candidateId: `x:status:${ownID}`, dom: 'missing', lookup: 'hit', merge: 'retained_response' }],
  });
  assert.equal(Object.hasOwn(block, 'replyDOM'), false);
  if (!afterSnapshotRead) assert.equal(block.avatarUrl, avatar);
  assert.equal(block.text, 'DOM caption');
  assert.equal(JSON.stringify(output).includes('PRIVATE_GRAPHQL_BODY'), false);
}

test('real GraphQL observer carries a reply that arrives after DOM collection through capture', () => captureGraphQLReply(false));
test('final serialized observation carries a reply that arrived after the last per-snapshot read', () => captureGraphQLReply(true));

test('final reread respects snapshot identity, earlier conflicting evidence, and the output byte budget', async () => {
  const {browser, page, value, state} = await registered();
  const existing = capturePrimitivesFor(value).mergeXResponseReply(post(), '33333');
  const duplicate = post();
  const snapshots = [
    {posts: [post()]}, {posts: [post()]}, {posts: [duplicate, post()]}, {posts: [existing]},
    {posts: [post({presentation: {directContextStatus: 'ambiguous'}})]},
  ];
  state.result = [[ownID, parentID]];
  const finalize = (changes = {}) => finalizeXReplyEvidence({browser, page, assets: value, snapshots,
    deadlineAt: Date.now() + 1000, remainingBytes: 8000, ...changes});
  const borrowedReport = await finalize({browser: {backend: 'browser_quiet_hidden'}});
  const expiredReport = await finalize({deadlineAt: Date.now() - 1});
  assert.equal(borrowedReport.candidates[0].lookup, 'unavailable');
  assert.equal(expiredReport.candidates[0].lookup, 'deadline');
  assert.equal(state.reads, 0);
  const budgetReport = await finalize({remainingBytes: 0});
  assert.equal(budgetReport.candidates[0].merge, 'budget_skipped');
  assert.ok(snapshots.slice(0, 2).every(snapshot => !snapshot.posts[0].directContext));
  assert.equal(snapshots[3].posts[0].presentation.directContextStatus, 'ambiguous');
  await finalize();
  for (const {posts} of snapshots.slice(0, 2)) {
    assert.equal(posts[0].directContext.length, 1);
    assert.equal(posts[0].directContext[0].target.id, parentID);
  }
  assert.ok(snapshots[2].posts.every(value => !value.directContext));
  assert.ok(snapshots.slice(3).every(snapshot => !snapshot.posts[0].directContext?.length));
  assert.equal(snapshots[3].posts[0].parentPermalink, '');
  assert.equal(state.reads, 2);
  const fullPost = post({padding: ''});
  fullPost.padding = 'x'.repeat(MAX_SINGLE_POST_BYTES - Buffer.byteLength(JSON.stringify(fullPost)));
  const fullSnapshot = {posts: [fullPost]};
  await finalize({snapshots: [fullSnapshot]});
  assert.equal(fullSnapshot.posts[0], fullPost, 'optional evidence must fit the individual serialized post');
  const output = toObservation({source: 'x', requestedUrl: 'https://x.com/home',
    snapshots: [fullSnapshot], provenance: {}, capturedAt: '2026-10-12T00:00:00.000Z'});
  assert.equal(output.snapshots[0].blocks[0].platformId, 'x:status:' + ownID);
  await finalize({page: Object.assign(page, {evaluate: async () => {throw Error('CDP unavailable');}})});
  assert.equal(snapshots[0].posts[0].directContext.length, 1);
});
