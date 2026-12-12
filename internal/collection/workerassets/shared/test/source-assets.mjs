import { loadSourceAssets } from '../worker-runtime.mjs';

// Match Quiet's executable adapter bundle and worker provenance in offline fixtures.
export function sourceAssets(bridgePath, source) {
  return loadSourceAssets(bridgePath, source, ['quiet-worker.mjs']);
}
