import { Console } from 'node:console';

// The adapter supplies bounded fields. Output failures must never affect the operation.
export function createDiagnosticStream(operation, errorOutput, createRecorder) {
  let recorder;
  let sink;
  return (phase, detail) => {
    try {
      if (!errorOutput || errorOutput.destroyed || errorOutput.writableNeedDrain) return;
      recorder ??= createRecorder(operation);
      recorder.advance(phase);
      const { location, sequence } = recorder.snapshot();
      const event = { ...detail(), ...location, sequence };
      sink ??= new Console({ stdout: errorOutput, stderr: errorOutput, ignoreErrors: true });
      sink.error(JSON.stringify(event));
    } catch { /* Diagnostics are best-effort and must never enter the RPC stream. */ }
  };
}
