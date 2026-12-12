import { captureSchemas } from './capture-diagnostics.mjs';
export function sourceProvenance(assets) {
  return {
    schema: captureSchemas.provenance,
    algorithm: 'sha256',
    sources: assets.map(({ relative, sha256 }) => ({ path: relative, sha256 })),
  };
}
