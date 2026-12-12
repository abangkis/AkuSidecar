import {fileURLToPath} from 'node:url';
import { launchChrome } from './chrome.mjs';
import { parseWindowedIdentity, validateIdentitySources } from './windowed-identity.mjs';
import { isAbsolutePath, loadSourceAssets, requestError, runWorkerProtocol, runWorkerWhenMain } from '../../workerassets/shared/worker-runtime.mjs';

export { createSourceConcurrentAdapter } from './source-concurrent-adapter.mjs';
export { GLOBAL_RPC_IDLE_TIMEOUT_MS, PROTOCOL_VERSION, WORKER_VERSION, responseFor, validateBorrowedInit, validateRequest } from '../../workerassets/shared/worker-runtime.mjs';

export function sourceAssets(bridgePath, source) {
  return loadSourceAssets(bridgePath, source, ['worker.mjs', 'chrome.mjs', 'windowed-identity.mjs', 'source-concurrent-adapter.mjs'], import.meta.dirname, [
    {relative: 'worker/owned-chrome.mjs', path: fileURLToPath(new URL('../../workerassets/owned/chrome.mjs', import.meta.url)), execute: false},
  ]);
}

export function runWorker({launchChromeImpl = launchChrome, sourceAssetsImpl = sourceAssets, ...options} = {}) {
  return runWorkerProtocol({...options, launchChromeImpl, validateOwnedInit: validateInit, sourceAssetsImpl});
}

export function validateInit(request) {
  const value = request.chrome ? request : {};
  for (const key of ['chrome', 'profile', 'bridgePath']) {
    if (typeof value[key] !== 'string' || !value[key] || !isAbsolutePath(value[key])) {
      throw requestError('invalid_init', `${key} must be an explicit absolute path`);
    }
  }
  if (value.profileDirectory !== undefined && (typeof value.profileDirectory !== 'string'
      || !/^[A-Za-z0-9 _-]{1,64}$/.test(value.profileDirectory))) {
    throw requestError('invalid_init', 'profileDirectory must be a simple Chrome profile name');
  }
  const sources = validateIdentitySources(value.windowedIdentitySources);
  return {
    chromePath: value.chrome, profilePath: value.profile, bridgePath: value.bridgePath,
    profileDirectory: value.profileDirectory,
    ...(sources.length ? { windowedIdentitySources: sources, windowedIdentity: parseWindowedIdentity(value.windowedIdentity) } : {}),
  };
}

runWorkerWhenMain(import.meta.url, runWorker);
