import { createContext, runInContext } from 'node:vm';

const cache = new WeakMap();
const sources = new Set(['x', 'linkedin', 'instagram', 'facebook']);

// Evaluate the actual provenance-hashed adapter, using only its pure freshness
// methods in Node. Source URL/identity rules remain in the adapter asset.
export function sourceFreshnessContractFor(assets, source) {
  const disabled = () => Object.freeze({ source, enabled: false });
  if (!sources.has(source) || !Array.isArray(assets)) return disabled();
  let bySource = cache.get(assets);
  if (!bySource) { bySource = new Map(); cache.set(assets, bySource); }
  if (bySource.has(source)) return bySource.get(source);
  const context = createContext({ URL });
  let result = disabled();
  try {
    const feedRoutes = assets.find(entry => entry.relative === 'AkuBridge/source-feed-routes.js');
    if (feedRoutes) runInContext(feedRoutes.content, context, { timeout: 1000, filename: feedRoutes.relative });
    for (const relative of ['AkuBridge/capture-primitives.js', 'AkuBridge/source-adapter-runtime.js',
      `AkuBridge/adapters/${source}-adapter.js`]) {
      const asset = assets.find(entry => entry.relative === relative);
      if (typeof asset?.content !== 'string') throw new Error('Source contract asset unavailable');
      runInContext(asset.content, context, { timeout: 1000, filename: relative });
    }
    const adapter = context.AkuSourceAdapters.get(source);
    const identity = adapter.feedIdentity;
    const contract = adapter.freshness.verification;
    const settled = contract?.mode === 'settled_current';
    const validSettled = settled && Number.isInteger(adapter.freshness.wakeObservationMs)
      && adapter.freshness.wakeObservationMs >= 500 && adapter.freshness.wakeObservationMs <= 4000;
    if (contract?.enabled === true && (adapter.freshness.revealSupported === true || validSettled) &&
        typeof contract.version === 'string' && contract.version &&
        typeof identity?.matchesFeedURL === 'function' && typeof identity.primaryIdentity === 'function') {
      result = Object.freeze({ source, enabled: true, version: contract.version,
        ...(settled ? {mode:'settled_current',settledObservationMs:adapter.freshness.wakeObservationMs} : {}),
        matchesFeedURL: identity.matchesFeedURL, primaryIdentity: identity.primaryIdentity });
    }
  } catch {
    // Missing or invalid capabilities cannot enable source mutations.
  }
  bySource.set(source, result);
  return result;
}
