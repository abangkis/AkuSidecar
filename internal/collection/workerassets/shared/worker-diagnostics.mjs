import { createDiagnosticStream } from './diagnostic-stream.mjs';
import './vendor/diagnostic-state-core.js';
import './vendor/diagnostic-recorder.js';
import reasonCatalog from './diagnostic-reasons.json' with { type: 'json' };

const reasons = new Set(reasonCatalog);

export function createWorkerDiagnostics(errorOutput) {
  const emit = createDiagnosticStream('quiet_worker', errorOutput, globalThis.AkuDiagnosticRecorder.create);
  return {
    reportIssue(phase, error) {
      emit(phase, () => ({
        level: 'error',
        reason: reasons.has(error?.code) ? error.code : 'worker_error',
      }));
    },
  };
}
