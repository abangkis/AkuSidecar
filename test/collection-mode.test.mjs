import test from 'node:test';
import { readFileSync } from 'node:fs';
import { createCaptureUi } from '../internal/httpapi/web/capture-ui.js';
import { createSettingsFeature } from '../internal/httpapi/web/settings-feature.js';
import assert from 'node:assert/strict';
import { collectionModeState } from '../internal/httpapi/web/collection-mode.js';
test('unmanaged browser keeps existing readiness',()=>{
 assert.equal(collectionModeState(null,true).canCollect,true);
 assert.equal(collectionModeState(null,false).canCollect,false);
});
test('requested headless is not active while draining',()=>{
 const view=collectionModeState({available:true,requested:'headless',effective:'browser',pending:true,state:'ready',headlessAvailable:true},true);
 assert.equal(view.canCollect,false);assert.match(view.detail,/Requested: headless. Active: browser/);
});
test('headless readiness uses worker and reports failure',()=>{
 assert.equal(collectionModeState({available:true,effective:'headless',state:'ready'},false).canCollect,true);
 const view=collectionModeState({available:true,effective:'',state:'failed',failure:'worker disconnected'},true);
 assert.equal(view.canCollect,false);assert.match(view.detail,/worker disconnected/);
});

test('Facebook collection hold reports automatic return rather than asking to close its source',()=>{
 const runtime={available:true,requested:'headless',effective:'browser',pending:true,state:'ready',headlessAvailable:true,collectionBorrowSource:'facebook'};
 const view=collectionModeState(runtime,true);
 assert.equal(view.canCollect,false);
 assert.match(view.detail,/Facebook is collecting through Browser/);
 assert.match(view.detail,/returns to your selected mode/);
 assert.doesNotMatch(view.detail,/open source windows/);
 const failed=collectionModeState({...runtime,state:'blocked',failure:'profile release unverified'},true);
 assert.equal(failed.canCollect,false);
 assert.match(failed.detail,/unavailable.*profile release unverified/);
});
test('unconfirmed cleanup blocks collection and exposes the reason instead of claiming capture is running',()=>{
 const view=collectionModeState({available:true,requested:'headless',effective:'browser',state:'ready',pending:true,
   collectionBorrowSource:'facebook',collectionBorrowFailure:'cleanup acknowledgement timed out'},true);
 assert.equal(view.canCollect,false);
 assert.match(view.detail,/cleanup is unconfirmed: cleanup acknowledgement timed out/);
 assert.match(view.detail,/Collection remains paused/);
 assert.doesNotMatch(view.detail,/Facebook is collecting/);
});

test('Settings offers capture visibility without a legacy collector selector', (t) => {
  const html = readFileSync(new URL('../internal/httpapi/web/index.html', import.meta.url), 'utf8');
  assert.doesNotMatch(html, /id="collection-mode"|value="headless"|Headless \(opt-in\)/i);
  assert.match(html, /id="capture-visibility-policy"/);
  const original = globalThis.document;
  t.after(() => {
    if (original === undefined) delete globalThis.document;
    else globalThis.document = original;
  });
  globalThis.document = {
    querySelector: () => null,
    querySelectorAll: selector => selector.startsWith('#settings-source-options') ? [{value: 'x'}] : [],
  };
  const elements = new Map();
  function $(selector) {
    assert.notEqual(selector, '#collection-mode');
    if (!elements.has(selector)) elements.set(selector, {value: '', dataset: {}, querySelector: $});
    return elements.get(selector);
  }
  const runtime = { available: true, effective: 'browser', state: 'ready', quietAvailable: true };
  const state = { bootstrap: { collectionRuntime: runtime, settings: { collectionMode: 'browser' } } };
  const ui = createCaptureUi({ $, state, renderCaptureJournalBanner() {} });
  const settings = createSettingsFeature({ $, state, LOAD_PROFILE_PRESETS: {}, RELEASE_REASONING_DEFAULTS: {} });
  const visibility = $('#capture-visibility-policy');
  for (const policy of ['quiet', 'quiet_multi_window', 'adaptive_fidelity']) {
    visibility.value = policy;
    ui.renderCollectionRuntime();
    const draft = settings.readSettingsDraft();
    assert.equal(draft.collectionMode, 'browser');
    assert.equal(draft.captureVisibility, policy);
    assert.deepEqual(draft.activeSources, ['x']);
  }
  assert.match($('#collection-runtime-status').textContent, /Active: browser/);
  assert.match($('#capture-visibility-description').textContent, /X and Facebook/);
  runtime.quietAvailable = false;
  ui.renderCollectionRuntime();
  assert.doesNotMatch($('#capture-visibility-description').textContent, /X and Facebook/);
  assert.equal(settings.readSettingsDraft({}).collectionMode, 'browser');
  // Manual development sessions choose their own driver outside Settings.
  assert.equal(settings.readSettingsDraft({collectionMode: 'headless'}).collectionMode, 'headless');
});
