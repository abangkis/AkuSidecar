import { createDiagnosticStream } from './diagnostic-stream.mjs';
import './vendor/diagnostic-state-core.js';
import './vendor/diagnostic-recorder.js';
import reasonCatalog from './diagnostic-reasons.json' with { type: 'json' };

const reasons = new Set(reasonCatalog);

export function createWorkerDiagnostics(errorOutput) {
  const emit = createDiagnosticStream('headless_worker', errorOutput, globalThis.AkuDiagnosticRecorder.create);
  const report = (phase, level, error, browserLifecycleID) => emit(phase, () => {
    const detail = { level };
    if (level === 'error') detail.reason = reasons.has(error?.code) ? error.code : 'worker_error';
    if (browserLifecycleID) detail.browser_lifecycle_id = browserLifecycleID;
    return detail;
  });
  return {
    reportIssue: (phase, error) => report(phase, 'error', error),
    reportIdleRelease(browserLifecycleID, verified, error) {
      if (!verified || browserLifecycleID) {
        report('idle_close', verified ? 'info' : 'error', error, browserLifecycleID);
      }
    },
  };
}
