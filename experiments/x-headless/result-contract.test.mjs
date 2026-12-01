import assert from 'node:assert/strict';
import test from 'node:test';
import { navigationResult, receiptPassed, restoreVerified, summarizeCapture } from './result-contract.mjs';

test('only the initial main document can report HTTP denial', () => {
  const navigation = { frameId: 'main', loaderId: 'initial' };
  const denied = { ...navigation, status: 403 };
  assert.deepEqual(navigationResult(navigation, [denied]), { state: 'denied', httpStatus: 403 });
  const others = [{ ...denied, frameId: 'child' }, { ...denied, loaderId: 'later' }];
  assert.deepEqual(navigationResult({ ...navigation, errorText: 'net::ERR_FAILED' }, others),
    { state: 'failed', httpStatus: null });
  assert.deepEqual(navigationResult(navigation, [{ ...navigation, status: 200 }, ...others]),
    { state: 'committed', httpStatus: 200 });
});

test('an absent account observation survives JSON serialization', () => {
  const report = { status: 'error', posts: [], samples: [], navigation: { state: 'denied', httpStatus: 403 },
    extraction: 'not_started' };
  const result = JSON.parse(JSON.stringify(summarizeCapture(report)));
  assert.equal(result.authenticatedUiObserved, null);
  assert.equal(result.extraction, 'not_started');
  assert.equal(result.sampleCount, 0);
  report.samples.push({});
  assert.equal(summarizeCapture(report).authenticatedUiObserved, null);
  report.samples.push({ authenticatedUiObserved: false });
  assert.equal(summarizeCapture(report).authenticatedUiObserved, false);
  report.samples.push({ authenticatedUiObserved: true });
  assert.equal(summarizeCapture(report).authenticatedUiObserved, true);
});

test('restore requires live service, compatible healthy Bridge and its single configured owner', () => {
  const service = { lifecycle: 'running', health: 'healthy', ownedPids: [42] };
  const bridge = { state: 'healthy', compatible: true };
  const owner = { pid: 42, executable: 'Chrome.exe' };
  const verified = (s, b, o) => restoreVerified(s, b, o, 'chrome.exe');
  assert.ok(verified(service, bridge, [owner]));
  for (const owners of [null, [], [owner, owner], [{ ...owner, pid: 12 }], [{ ...owner, executable: 'other' }]]) {
    assert.equal(verified(service, bridge, owners), false);
  }
  for (const b of [null, { ...bridge, state: 'degraded' }, { ...bridge, compatible: false }]) {
    assert.equal(verified(service, b, [owner]), false);
  }
  assert.equal(verified({ ...service, health: 'degraded' }, bridge, [owner]), false);
});

test('cleanup and restore errors fail a successful capture independently', () => {
  const receipt = { restored: true, capture: { status: 'captured_partial' } };
  assert.ok(receiptPassed(receipt));
  for (const override of [{ restored: false }, { restoreError: 'owners unavailable' }, { error: 'interrupted' },
    { capture: { ...receipt.capture, shutdownError: 'not stopped' } }, { capture: { status: 'empty_unverified' } }]) {
    assert.equal(receiptPassed({ ...receipt, ...override }), false);
  }
});
