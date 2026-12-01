import assert from 'node:assert/strict';
import test from 'node:test';
import { requireIdleRuntime, stopIdleRuntime } from './runtime-preflight.mjs';

const idle = { ready: true, reason: 'idle', instanceEpoch: 'fixture-epoch' };
const newReceipt = () => ({ preflight: {}, stopIssued: false });
const signal = new AbortController().signal;
const reply = data => async url => {
  assert.equal(url, 'http://127.0.0.1:11122/api/runtime/update-readiness');
  return Response.json(data);
};

test('dispatches stop once after an explicit idle reading and records the epoch', async () => {
  const receipt = newReceipt();
  let calls = 0;
  await stopIdleRuntime(receipt, () => {
    assert.equal(receipt.stopIssued, true);
    assert.equal(receipt.preflight.beforeStop.instanceEpoch, idle.instanceEpoch);
    calls++;
  }, signal, reply(idle));
  assert.equal(calls, 1);
  assert.equal(receipt.preflight.beforeStop.ready, true);
});

test('work that starts during target selection blocks the final stop', async () => {
  for (const reason of ['active_session', 'active_calibration', 'active_media_recapture', 'background_work', 'shutdown_in_progress']) {
    const receipt = newReceipt();
    await requireIdleRuntime(receipt, 'beforeTargetSelection', reply(idle));
    await assert.rejects(stopIdleRuntime(receipt, assert.fail, signal, reply({ ...idle, ready: false, reason })), new RegExp(reason));
    assert.equal(receipt.preflight.beforeTargetSelection.ready, true);
    assert.equal(receipt.preflight.beforeStop.reason, reason);
    assert.equal(receipt.stopIssued, false);
  }
});

test('malformed, inconsistent and unavailable readiness never authorizes stop', async () => {
  for (const fetchImpl of [reply(null), reply({ ...idle, ready: 'true' }), reply({ ...idle, ready: false }),
    reply({ ...idle, reason: 'background_work' }), reply({ ready: true, reason: 'idle' }),
    async () => new Response(null, { status: 503 }), async () => new Response('invalid JSON'),
    async () => { throw new Error('connection failed'); }]) {
    const receipt = newReceipt();
    let dispatched = false;
    await assert.rejects(stopIdleRuntime(receipt, () => { dispatched = true; }, signal, fetchImpl));
    assert.equal(dispatched, false);
    assert.equal(receipt.stopIssued, false);
    assert.ok(receipt.preflight.beforeStop.checkedAt);
  }
});

test('interrupt during readiness leaves the service running', async () => {
  const receipt = newReceipt();
  const interruption = new AbortController();
  await assert.rejects(stopIdleRuntime(receipt, assert.fail, interruption.signal, async () => {
    interruption.abort(new Error('interrupted'));
    return Response.json(idle);
  }), /interrupted/);
  assert.equal(receipt.stopIssued, false);
});
