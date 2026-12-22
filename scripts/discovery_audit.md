# Discovery audit

Run with Python 3.11+ from AkuSidecar. The end timestamp is exclusive.

```
python -B scripts/discovery_audit.py runtime/aku-sidecar.db 2026-12-14T00:00+07:00 2026-12-22T00:00+07:00 --v2
python -B scripts/test_discovery_audit.py
```

The read-only transaction emits aggregate counts for finished untargeted sessions.
Use a recent interval within observation retention. Compare identical sources, time
windows and settings. Omit --v2 to include older adapters and entirely failed sessions.
With --v2 at least one source must have completed and all completed sources must
use adapter_v2. Failed siblings still count. A missing source has no data.

Within each completed run, attribute a decision to the first snapshot containing
its evidence key. Scroll means a later snapshot of the first command. Continuation
means a later command. Selection precedes Timeline composition. Cumulative browser
milliseconds count once. Missing timing is unknown. Missing observations are
excluded from selection analysis. Other absent counter categories mean zero
among measured records. Empty continuity can also indicate unavailable records.
Identity reconciliation and Ads can both remove raw keys. Do not subtract the
reported Ads count as if it covered every unmatched identity.

Reference window above, 108 sessions per source. Instagram had 106 completions,
59 decisions and 32 selections (19 initial, 13 scroll, 0 continuation).
LinkedIn had 99 completions, 56 decisions and 39 selections (6, 32, 1).
X had 103 completions, 66 decisions and 26 selections (13, 7, 6).
LinkedIn reported 14 confirmed Ads and 16 raw keys outside continuity.
These historical counts cannot predict unseen content.
