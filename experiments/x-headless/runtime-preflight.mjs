const readinessURL = 'http://127.0.0.1:11122/api/runtime/update-readiness';

export async function requireIdleRuntime(receipt, phase, fetchImpl = fetch) {
  const check = { checkedAt: new Date().toISOString(), ready: null, reason: 'readiness_unavailable' };
  receipt.preflight[phase] = check;
  const response = await fetchImpl(readinessURL, { signal: AbortSignal.timeout(5000), redirect: 'error' });
  if (!response.ok) throw new Error(`Runtime readiness request failed (HTTP ${response.status}). Nothing stopped.`);
  const status = await response.json();
  if (typeof status?.ready !== 'boolean' || typeof status.reason !== 'string' || !status.reason ||
      typeof status.instanceEpoch !== 'string' || !status.instanceEpoch) {
    throw new Error('Invalid runtime readiness response. Nothing stopped.');
  }
  Object.assign(check, { ready: status.ready, reason: status.reason, instanceEpoch: status.instanceEpoch });
  if (!check.ready || check.reason !== 'idle') {
    throw new Error(`Runtime is not ready for stop (${check.reason}). Nothing stopped.`);
  }
}

export async function stopIdleRuntime(receipt, stop, signal, fetchImpl = fetch) {
  await requireIdleRuntime(receipt, 'beforeStop', fetchImpl);
  signal.throwIfAborted();
  receipt.stopIssued = true;
  await stop();
}
