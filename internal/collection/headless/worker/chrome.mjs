import {launchChrome as launchOwnedChrome} from '../../workerassets/owned/chrome.mjs';
import {windowedIdentityForSource} from './windowed-identity.mjs';
export {CAPTURE_PLAYBACK_GUARD_SOURCE, createTemporaryPage, waitForExitOrTimeout} from '../../workerassets/owned/chrome.mjs';

// Only the legacy collector requests a windowed source identity.
export function launchChrome({windowedIdentitySources = [], windowedIdentity, ...options}) {
  return launchOwnedChrome({...options, identityForSource: (source, product) =>
    windowedIdentityForSource(source, product, windowedIdentitySources, windowedIdentity)});
}
