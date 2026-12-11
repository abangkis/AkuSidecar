import { randomUUID } from 'node:crypto';

// Tracks one serially owned resource. The owner confirms retirement after cleanup succeeds.
export function createResourceLifecycle(issueID = randomUUID) {
  let current;
  let retired;
  return {
    get current() { return current; },
    opened() {
      try { current = issueID(); }
      catch { current = undefined; }
    },
    detached() { current = undefined; },
    retired(id) { retired = id; },
    // Consume the predecessor on the first successful acquisition, including unobserved uses.
    acquired(reused) {
      const previousId = retired;
      retired = undefined;
      if (!current) return;
      if (reused) return { state: 'warm_reuse', id: current };
      if (previousId && previousId !== current) return { state: 'cold_resume', id: current, previousId };
    },
  };
}
