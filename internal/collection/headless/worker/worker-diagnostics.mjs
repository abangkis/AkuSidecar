import { Console } from 'node:console';
import './vendor/diagnostic-state-core.js';
import './vendor/diagnostic-recorder.js';

import reasonCatalog from './diagnostic-reasons.json' with { type: 'json' };

const reasons = new Set(reasonCatalog);

export function createWorkerDiagnostics(errorOutput) {
  let recorder;
  let sink;
  const report = (phase, level, error, browserLifecycleID) => {
    try {
      if (!errorOutput || errorOutput.destroyed || errorOutput.writableNeedDrain) return;
      recorder ??= globalThis.AkuDiagnosticRecorder.create('headless_worker');
      recorder.advance(phase);
      const { location, sequence } = recorder.snapshot();
      const event = { ...location, sequence, level };
      if (level === 'error') event.reason = reasons.has(error?.code) ? error.code : 'worker_error';
      if (browserLifecycleID) event.browser_lifecycle_id = browserLifecycleID;
      sink ??= new Console({ stdout: errorOutput, stderr: errorOutput, ignoreErrors: true });
      sink.error(JSON.stringify(event));
    } catch { /* Diagnostics are best-effort and must never enter the RPC stream. */ }
  };
  return {
    reportIssue: (phase, error) => report(phase, 'error', error),
    reportIdleRelease(browserLifecycleID, verified, error) {
      if (!verified || browserLifecycleID) {
        report('idle_close', verified ? 'info' : 'error', error, browserLifecycleID);
      }
    },
  };
}
