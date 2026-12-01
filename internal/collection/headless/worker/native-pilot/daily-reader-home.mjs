import {MANUAL_TIMING} from './shared/x-manual-timing-policy.mjs';

// Compare by identity so errors from the readiness probe or ownership check
// cannot impersonate expiry by supplying a matching message.
export const readerHomeTimeout = Object.freeze(new Error('xnp_daily_reader_login_unavailable'));

export async function waitForDailyReaderHome(readState, checkOwner) {
  const deadline = Date.now() + MANUAL_TIMING.collectorHomeReadyMS;
  while (!(await readState()).ready) {
    await checkOwner();
    if (Date.now() >= deadline) throw readerHomeTimeout;
    await new Promise(resolve => setTimeout(resolve, 200));
  }
}
