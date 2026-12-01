import {probeError} from './x-native-value-validation.mjs';

// Fixed source target/readiness and one-observation gate policy.
const HOME_URL = 'https://x.com/home';

const X_ORIGIN = 'https://x.com';

class LoginObservationGate {
  constructor() {
    this.loginVisible = false;
    this.observationStarted = false;
    this.networkEnabled = false;
    this.reloadCount = 0;
  }

  setLoginVisible(value) {
    if (typeof value !== 'boolean') throw probeError('login_state_invalid');
    this.loginVisible = value;
  }

  beginObservation() {
    if (!this.loginVisible || this.observationStarted || this.networkEnabled || this.reloadCount !== 0) {
      throw probeError('observation_gate_closed');
    }
    this.observationStarted = true;
  }

  markNetworkEnabled() {
    if (!this.observationStarted || this.networkEnabled || this.reloadCount !== 0) {
      throw probeError('network_enable_order_invalid');
    }
    this.networkEnabled = true;
  }

  markReloaded() {
    if (!this.networkEnabled || this.reloadCount !== 0) throw probeError('reload_order_invalid');
    this.reloadCount = 1;
  }
}

function isTargetURL(rawURL) {
  if (typeof rawURL !== 'string' || rawURL.length > 2_048) return false;
  try {
    const parsed = new URL(rawURL);
    return parsed.origin === X_ORIGIN && !parsed.username && !parsed.password;
  } catch { return false; }
}

// Runs in the page. Read both controls from one render without reading account details.
function sampleHomeControls() {
  if (location.origin !== 'https://x.com') return 'other_origin';
  if (location.pathname !== '/home') return ['/i/flow/login','/login'].includes(location.pathname) ? 'sign_in' : 'other_x_page';
  function hasVisible(selector) {
    return Array.from(document.querySelectorAll(selector)).some(element => {
      if (!element.getClientRects().length) return false;
      const style = getComputedStyle(element);
      return style.visibility === 'visible' && style.display !== 'none';
    });
  }
  const account = hasVisible('[data-testid="SideNav_AccountSwitcher_Button"], button[aria-label="Account menu"][aria-haspopup]');
  const profile = hasVisible('a[data-testid="AppTabBar_Profile_Link"], nav a[aria-label="Profile"][href]');
  if (account && profile) return 'both';
  if (account) return 'account_only';
  if (profile) return 'profile_only';
  return 'neither';
}

export const READER_HOME_SAMPLE_EXPRESSION = `(${sampleHomeControls.toString()})()`;
const ACCOUNT_READY_EXPRESSION = `(${READER_HOME_SAMPLE_EXPRESSION} === 'both')`;

function isHomeTarget(value) {
  if (!isTargetURL(value)) return false;
  try { return new URL(value).pathname === '/home'; } catch { return false; }
}

export {HOME_URL, X_ORIGIN, ACCOUNT_READY_EXPRESSION, isTargetURL, isHomeTarget, LoginObservationGate};
