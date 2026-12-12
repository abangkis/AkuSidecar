// Read both persisted generations without modifying stored observations. Unknown
// schemas never count as evidence. Older comparison reports omit the schema.
export const captureSchemas = Object.freeze({
  freshness: 'aku.capture-source-freshness.v1',
  provenance: 'aku.capture-source-provenance.v1',
  structuredMediaResolution: 'aku.capture-structured-media-diagnostics.v1',
});

const legacy = Object.freeze({
  freshness: 'aku.headless-source-freshness.v1',
  provenance: 'aku.headless-source-provenance.v1',
  structuredMediaResolution: 'aku.headless-structured-media-diagnostics.v1',
});

export function readCaptureDiagnostics(coverage) {
  const result = {};
  for (const [key, schema] of Object.entries(captureSchemas)) {
    const item = coverage?.[key];
    if (!item || typeof item !== 'object' || Array.isArray(item)) continue;
    if (key === 'provenance' && !Array.isArray(item.sources)) continue;
    if (item.schema === schema || item.schema === legacy[key] ||
        (key === 'provenance' && item.schema === undefined)) {
      result[key] = item;
    }
  }
  const navigation = coverage?.workerNavigation ?? coverage?.headlessNavigation;
  if (navigation && typeof navigation === 'object' && !Array.isArray(navigation)) result.workerNavigation = navigation;
  return Object.freeze(result);
}
