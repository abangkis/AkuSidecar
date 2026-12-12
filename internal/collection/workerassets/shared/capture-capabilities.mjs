// Only the transport owner supplies these frozen declarations. Capture payloads
// and serialized copies cannot enable page interactions.
export const OWNED_CAPTURE_CAPABILITIES = Object.freeze({
  mode: 'owned_worker', contentExpansion: true, freshnessProbe: true, freshnessMutation: true,
  quoteNavigation: true, temporaryDetailPage: true, navigationDiagnostics: true,
  passiveEvidence: true, retainedFeed: true, photoNavigation: true, permalinkRecovery: true, hoverEvidence: true,
});

export const QUIET_CAPTURE_CAPABILITIES = Object.freeze({
  mode: 'browser_quiet_hidden', hoverEvidence: true,
});

export const NATIVE_CAPTURE_CAPABILITIES = Object.freeze({
  x: Object.freeze({mode: 'native_pilot', source: 'x', freshnessProbe: true,
    navigationDiagnostics: true, passiveEvidence: true, limitation: 'guarded_requested_document_only'}),
  instagram: Object.freeze({mode: 'native_pilot', source: 'instagram', contentExpansion: true,
    freshnessProbe: true, freshnessMutation: true, temporaryDetailPage: true, navigationDiagnostics: true,
    limitation: 'attempt_owned_pages_and_pair_verification'}),
});

const owners = new Set([OWNED_CAPTURE_CAPABILITIES, QUIET_CAPTURE_CAPABILITIES, ...Object.values(NATIVE_CAPTURE_CAPABILITIES)]);

export function captureCapabilities(browser, source = browser?.captureCapabilities?.source) {
  const owner = browser?.captureCapabilities;
  const valid = owners.has(owner) && ['x', 'instagram', 'facebook', 'linkedin'].includes(source)
    && (owner !== QUIET_CAPTURE_CAPABILITIES || source === 'x' || source === 'facebook')
    && (!owner.source || owner.source === source)
    && (!browser.backend || browser.backend === owner.mode);
  const allows = key => valid && owner[key] === true;
  return Object.freeze({
    mode: valid ? owner.mode : 'unavailable',
    contentExpansion: allows('contentExpansion'),
    freshnessProbe: allows('freshnessProbe'),
    freshnessMutation: allows('freshnessMutation'),
    quoteNavigation: source === 'x' && allows('quoteNavigation'),
    temporaryDetailPage: (source === 'x' || source === 'instagram') &&
      allows('temporaryDetailPage') && typeof browser.createTemporaryPage === 'function',
    navigationDiagnostics: allows('navigationDiagnostics'),
    passiveEvidence: source === 'x' && allows('passiveEvidence'),
    retainedFeed: allows('retainedFeed'),
    photoNavigation: source === 'facebook' && allows('photoNavigation'),
    permalinkRecovery: source === 'linkedin' && allows('permalinkRecovery'),
    hoverEvidence: source === 'facebook' && allows('hoverEvidence'),
  });
}
