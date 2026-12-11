import { loadSourceAssets, runWorkerProtocol, runWorkerWhenMain } from './worker-runtime.mjs';

function runQuietWorker() {
  return runWorkerProtocol({
    sourceAssetsImpl: (bridgePath, source) => loadSourceAssets(bridgePath, source, ['quiet-worker.mjs']),
  });
}

runWorkerWhenMain(import.meta.url, runQuietWorker);
