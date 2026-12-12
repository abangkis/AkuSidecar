import test from 'node:test';
import assert from 'node:assert/strict';
import {
  captureCapabilities, OWNED_CAPTURE_CAPABILITIES as owned,
  QUIET_CAPTURE_CAPABILITIES as quiet, NATIVE_CAPTURE_CAPABILITIES as native,
} from '../capture-capabilities.mjs';
import {captureIsolated} from '../capture.mjs';
import {captureSchemas, readCaptureDiagnostics} from '../capture-diagnostics.mjs';

const common = ['contentExpansion', 'freshnessProbe', 'freshnessMutation', 'navigationDiagnostics', 'retainedFeed'];
const matrix = [
  [owned, {
    x: [...common, 'quoteNavigation', 'temporaryDetailPage', 'passiveEvidence'],
    instagram: [...common, 'temporaryDetailPage'],
    linkedin: [...common, 'permalinkRecovery'],
    facebook: [...common, 'hoverEvidence', 'photoNavigation'],
  }],
  [quiet, {x: [], facebook: ['hoverEvidence']}],
  [native.x, {x: ['freshnessProbe', 'navigationDiagnostics', 'passiveEvidence']}],
  [native.instagram, {instagram: ['contentExpansion', 'freshnessProbe', 'freshnessMutation',
    'navigationDiagnostics', 'temporaryDetailPage']}],
];
const actions = policy => Object.keys(policy).filter(key => policy[key] === true).sort();

for (const [owner, sources] of matrix) {
  for (const source of ['x', 'instagram', 'linkedin', 'facebook']) {
    test([owner.mode, owner.source, 'permissions for', source].filter(Boolean).join(' '), () => {
      const policy = captureCapabilities({backend: owner.mode, captureCapabilities: owner, createTemporaryPage() {}}, source);
      assert.ok(Object.isFrozen(owner) && Object.isFrozen(policy));
      assert.equal(policy.mode, sources[source] ? owner.mode : 'unavailable');
      assert.deepEqual(actions(policy), [...(sources[source] ?? [])].sort());
    });
  }
}

test('a temporary page requires both the grant and a real primitive', () => {
  for (const owner of [owned, native.instagram]) {
    assert.equal(captureCapabilities({captureCapabilities: owner}, 'instagram').temporaryDetailPage, false);
  }
});

test('absent, copied, mismatched or payload declarations cannot grant permissions', async () => {
  for (const browser of [{backend: owned.mode}, {captureCapabilities: {...owned}},
    {backend: quiet.mode, captureCapabilities: owned}, {captureCapabilities: native.instagram}]) {
    assert.deepEqual(actions(captureCapabilities(browser, 'x')), []);
    await assert.rejects(captureIsolated(browser, {x: []}, 'x', {captureCapabilities: owned}), {code: 'worker_not_ready'});
  }
  assert.equal(captureCapabilities({captureCapabilities: owned}, 'unknown').mode, 'unavailable');
});

test('Quiet does not navigate to resolve an X quote even when the payload requests interaction', async () => {
  const id = '2106867448746021278';
  const pageUrl = 'https://x.com/owner/status/' + id;
  const post = {id, permalink: pageUrl, author: 'Owner', text: 'Caption', media: [],
    quotedPost: {author: 'Other', text: 'Quoted text'}};
  const navigations = [], calls = [];
  let policy;
  const page = {
    async navigate(url) { navigations.push(url); return {}; },
    async send(method) { calls.push(method); },
    async evaluate(expression) {
      if (expression.includes('clickQuote')) calls.push('quote');
      if (expression.startsWith('globalThis.AkuWorkerCapturePolicy=')) policy = expression;
      if (expression === 'location.href') return pageUrl;
      if (expression.includes('AkuWorkerExtractor.collect()')) return JSON.stringify({posts: [post], documentReady: true});
      return null;
    },
  };
  const browser = {backend: quiet.mode, captureCapabilities: quiet, forSource: async () => page,
    async createTemporaryPage() { calls.push('temporary'); }};
  const result = await captureIsolated(browser, {x: [{execute: false}, {execute: false}, {execute: false}]}, 'x',
    {pageUrl, scrolls: 0, captureTimeoutMs: 2000, sourceHydrationTimeoutMs: 1000,
      sameTabMutationAllowed: true, captureCapabilities: owned});
  assert.deepEqual(navigations, [pageUrl]);
  assert.deepEqual(calls, []);
  assert.match(policy, /allowContentExpansion:false/);
  assert.match(policy, /allowPermalinkRecovery:false/);
  assert.equal(result.coverage.captureMode, quiet.mode);
  assert.equal(result.coverage.quoteIdentityProbe.status, 'unsupported');
  assert.equal(result.coverage.workerNavigation, undefined);
  assert.equal(result.snapshots[0].qualityReports[0].mode, 'quiet_dom_observation');
});

test('diagnostics accept both schema generations without rewriting stored reports', () => {
  for (const legacy of [true, false]) {
    const report = {};
    for (const [name, schema] of Object.entries(captureSchemas)) {
      report[name] = Object.freeze({schema: legacy ? schema.replace('aku.capture-', 'aku.headless-') : schema,
        ...(name === 'provenance' ? {sources: []} : {})});
    }
    const nav = Object.freeze({status: 'verified'});
    report[legacy ? 'headlessNavigation' : 'workerNavigation'] = nav;
    const result = readCaptureDiagnostics(Object.freeze(report));
    assert.equal(result.workerNavigation, nav);
    for (const name of Object.keys(captureSchemas)) assert.equal(result[name], report[name]);
  }
  const early = {sources: []};
  assert.equal(readCaptureDiagnostics({provenance: early}).provenance, early);
  assert.deepEqual(readCaptureDiagnostics({provenance: {schema: captureSchemas.provenance, sources: 'bad'},
    structuredMediaResolution: [], freshness: {schema: 'unknown'}, headlessNavigation: 'bad'}), {});
});
