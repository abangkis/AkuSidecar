export function navigationResult(navigation, responses) {
  const document = navigation.loaderId && responses.findLast(response =>
    response.loaderId === navigation.loaderId && response.frameId === navigation.frameId);
  const httpStatus = document?.status ?? null;
  const state = httpStatus === 401 || httpStatus === 403 ? 'denied'
    : navigation.errorText || httpStatus >= 400 ? 'failed' : 'committed';
  return { state, httpStatus };
}

export function summarizeCapture(report) {
  const samples = report.samples.filter(sample => typeof sample.authenticatedUiObserved === 'boolean');
  return { status: report.status, posts: report.posts.length, durationMs: report.durationMs,
    navigation: report.navigation, extraction: report.extraction,
    authenticatedUiObserved: samples.length ? samples.some(sample => sample.authenticatedUiObserved) : null,
    sampleCount: report.samples.length, browser: report.browser?.product,
    documentResponses: report.documentResponses, error: report.error, shutdownError: report.shutdownError };
}

export function restoreVerified(service, bridge, owners, executable) {
  const owner = owners?.length === 1 && owners[0];
  return service?.lifecycle === 'running' && service.health === 'healthy' &&
    bridge?.state === 'healthy' && bridge.compatible === true && Boolean(owner) &&
    owner.executable?.toLowerCase() === executable.toLowerCase() && service.ownedPids?.includes(owner.pid) === true;
}

export function receiptPassed(receipt) {
  return receipt.restored === true && !receipt.restoreError && !receipt.error &&
    receipt.capture?.status === 'captured_partial' && !receipt.capture.error && !receipt.capture.shutdownError;
}
