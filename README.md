# AkuSidecar

[AkuBrowser](https://github.com/abangkis/AkuBrowser) / Local application

AkuSidecar is the Go service behind the Timeline. It serves the embedded
UI, checks source access, coordinates collection and reasoning, writes
SQLite and decides what the reader sees. For a missing funding announcement,
start with the run in Update Inbox and find the first missing step.

| Question | Guide |
| --- | --- |
| Did we have a ready source, time and permission to capture it? | [Capture and scheduling](docs/CAPTURE.md) |
| Did we evaluate the post, group it or pass it over? | [Recommendation and reasoning](docs/RECOMMENDATION.md) |
| Where did the item, its media or its saved copy go? | [Timeline and storage](docs/TIMELINE.md) |
| Is the extension compatible? | [Bridge v2](https://github.com/abangkis/AkuBrowser/blob/main/contracts/bridge-contract-v2.md) |
| Can I reproduce an earlier result? | [Offline analysis](#offline-analysis) and [original files](#original-files) |

The source pair is AkuBridge `0.9.100` / `source-adapters-v227`.
Check the [source pin](https://github.com/abangkis/AkuBrowser/blob/main/contracts/source-candidate-identity.json)
independently of the installed app. Use [Windows installation](https://github.com/abangkis/AkuBrowser/blob/main/docs/windows-installation.md)
for a released build.

## Build and check locally

Use sibling AkuBrowser and AkuBridge checkouts, PowerShell 7 on Windows,
Go 1.25 or newer as declared by [go.mod](go.mod), and Node.js with the
test isolation flag. [go.sum](go.sum) locks the modules, including the
private inference SDK. Use existing noninteractive credentials and include
`github.com/abangkis/*` in `GOPRIVATE`. Never put keys or runtime files in Git.

```powershell
$env:GIT_TERMINAL_PROMPT = '0'
$env:GCM_INTERACTIVE = '0'
node ../AkuBrowser/scripts/check-runtime-identity.mjs .. --source-candidate
go test -p 1 ./internal/preference ./internal/selection ./internal/recommendation/...
node --test --test-isolation=none test/capture-surface-release-barrier.test.mjs test/bridge-recovery-state.test.mjs test/split-ui-bridge.test.mjs test/timeline-media-carousel.test.mjs
./scripts/test-native-reader-regression.ps1
```

Use [the integration runner](https://github.com/abangkis/AkuBrowser/blob/main/scripts/check.ps1)
for the full list of tracked packages and separate tagged tests. Serial Go
testing reduces executable cleanup contention on Windows. The release
runner requires matching release pins. Do not change a release manifest
to run a source check.

[Cache resolution](scripts/source-cache.ps1) prefers process overrides,
then `.cache/source-build-cache.json`, then `build-cache` in the nearest
ancestor `SharedTemp`, falling back to a local SharedTemp. Preserve local
configuration. Offline gates that set `GOPROXY=off` use the seeded
`.go-build/mod` cache. Keep runtime and test state separate from downloads.

## Choose a lifecycle operation

AkuSupervisor owns the development process at `runtime/dev/aku-sidecar.exe`.
The installed launcher owns installed builds. Both use port 11122.
Use only one at a time. The [restart workflow](scripts/dev-restart-workflow.ps1)
distinguishes planning, preparation and activation.

| Intent | From this checkout |
| --- | --- |
| Inspect the plan | `./scripts/restart-dev.ps1 -Actor codex -PlanOnly` |
| Build and inspect a candidate without switching the running service | `./scripts/restart-dev.ps1 -Actor codex -PrepareOnly -Verify` |
| Build for a stopped service | `./scripts/build-dev.ps1 -Verify` |
| Bootstrap a stopped development stack | From the AkuSupervisor checkout use `./scripts/dev.ps1 akusidecar`. |
| Activate an approved maintenance build | `./scripts/restart-dev.ps1 -Actor codex -ActivationMode no-session-transfer -Verify` |

`-Verify` adds the native reader regression gate before replacing binaries.
The normal build skips that gate. A plain Supervisor restart loads the
existing binary. Only a rebuild includes edited Go code and embedded UI.

The restart builds a candidate, verifies the [complete bundle](scripts/dev-runtime-contract.ps1)
and inspects the database before stopping the old process. The default idle
wait is 900 seconds. `-WaitForIdleSeconds 0` requests no wait and does not
authorize interruption. Stop cooperatively, promote the matched executable,
provenance, worker, helper and pinned runtime, then verify Supervisor ownership,
binary SHA-256, adjacent runtime-state receipt, version, database health at
`/api/health` and a fresh Bridge heartbeat. A successful build alone cannot
verify a loaded worker, reader activation or live collection.

### Session transfer

A user restart normally uses `daily`. The `codex` actor defaults to
`no-session-transfer`. The latter probes support before shutdown and writes
`aku-sidecar.exe.native-derivation-hold.json` beside the promoted executable
before start. The process checks this state before database startup,
owner restoration, HTTP or scheduling. Invalid state blocks startup.
Planning and preparation leave operational holds alone.

A hold blocks automatic restoration, owner installation and queued X or
Instagram work. Other ready sources and Auto Update settings survive.
It has no expiry. A daily restart cannot clear it. Only an explicit
source-specific **Resume X** or **Resume IG** through the verified Start
flow with fresh acknowledgements and account evidence can release it.
Stop revokes permission. Neither action starts a batch. See
[collector consent](docs/CAPTURE.md#concurrent-collectors).

## Configure the process

- [Configuration](config/sidecar.json) is strict and versioned. The launcher
  projects the exact `--bridge-extension-origin` from the Browser registry.
  Never infer trust from the first heartbeat. Application settings live in
  SQLite and use `GET/PUT /api/settings`. Check the [router](internal/httpapi/server.go)
  for current verbs and the [entry point](cmd/akusidecar/) for CLI flags.
- The development Chrome profile normally lives under `runtime/dev-chrome-profile`.
  At **Browser connection**, open Chrome Extensions in that profile and load
  the workspace AkuBridge once. Verify the origin, worker entry and runtime
  revision. Do not use a personal profile.
- Direct app-shell development uses `--app-shell`, a distinct profile and
  optional `--chromium-path` or `AKU_CHROMIUM_PATH`. `--discover-chromium`
  probes the executable. [Provisioning](scripts/fetch-chromium.ps1) records
  the local Chrome for Testing pin. The installed launcher supplies its
  own verified paths.
- `--discover-codex` tests App Server capability. A configured path, environment
  override or saved explicit choice takes priority over automatic discovery.
  Sign-in is separate. Check [provider settings](docs/RECOMMENDATION.md#provider-settings)
  before assuming that a discovered executable can complete a task.

### Recover startup without losing state

For a fresh installed profile or changed build, the native status window
can appear while HTTP is available and UI readiness is pending. After
60 seconds, inspect diagnostics. **Keep waiting** resets the reminder.
**Retry window** requires an explicit action and verified exit of the old
owned browser tree before one replacement. Sidecar and its database stay
open. Missing cleanup proof blocks replacement. Normal browser exit still
requests shutdown. A single UI bootstrap reload and this manual process
replacement are separate operations.

Validate the ready acknowledgement at `POST /api/app-shell/startup-ready`
against the current launch capability, Host, origin and fetch metadata.
The capability leaves the URL fragment before app modules run. Reject
replay. A profile marker records the acknowledged build. It proves
neither visible pixels nor installer integrity.

If the development database is newer, prefer a compatible binary. Even a
matching schema can have a newer last writer. The installed uninstaller
cannot reset `runtime/aku-sidecar.db`. For an explicitly approved fresh
start, stop the owner, inspect the exact database with the candidate,
verify backups of the database, WAL, SHM and `.runtime-version`, and use
the built-in fingerprint-confirmed operation. Check archive hashes,
absent-state inspection and the next healthy startup. Preserve the browser
profile. Follow the [exact recovery sequence](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/dev-runtime-reinstall.md)
before any destructive step.

### Keep rollback evidence

[Package retention](scripts/development-package-retention.mjs) protects the
newest verified main, daily, pilot and application QA packages independently.
Only registered, superseded, manifest-pinned rollback executables qualify
for retirement. Application QA removes none. Keep pins, active references,
unresolved claims, failed QA or cleanup and unregistered history. A
`retention-retired.json` package is no longer usable for activation.
Inspect stale locks with their owner. Preparation never prunes runtime
rollback bundles. After successful handoff retain the exact new rollback.
See [ownership and verification](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/development-package-retention.md).

## Diagnose a run

Follow one opaque session, run or action ID across its owners. Keep the
first error separate from cleanup. A missing observation stays unknown.

| Question | Evidence |
| --- | --- |
| Did startup reach the worker? | `capture_startup` separates host documents, script entry, CONNECT receipt, acceptance, bootstrap and heartbeat. A missing timer or receipt alone cannot prove failure. |
| Which phase failed? | Parse JSON after `sidecar_activity ` and filter `operation`, `phase`, `outcome`, `reason` and ID. [Diagnostic packages](internal/diagnostics/) own bounded vocabularies. |
| Did a native reader come forward? | Follow `capture_activity` through enqueue, claim, reader preparation, foreground readback and final acknowledgement. Compare `aku_reader_broker` in the UI extension with `native_post_trace` and `ui_activity` in the UI. |
| Did a window interrupt the reader? | Read the relevant Inbox run's `captureSurface` events, including `native_trace`. The [Windows trace](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/native-capture-trace.md) watches one claimed run, samples changes at 100 ms and stops at release, shutdown, 120 seconds or 256 records. Polling fallback is explicit. |
| Did scrolling stall? | In development, Settings → Diagnostics → **Trace scroll for 30 seconds**. Hiding the page stops recording. `/api/diagnostics/ui-performance` holds only the latest report in memory. Frame gaps alone cannot establish rendered FPS or GPU cost. |

Review `GET /api/diagnostics/export` privately. Redaction is field-specific.
Session intent, nested errors, coverage and paths may still be sensitive.
Never attach raw exports to public issues. [Observability](internal/diagnostics/observability/)
is opt-in. An empty endpoint ignores ambient OTLP variables. Begin once
per selected request, finish once with `success`, `rejected` or `unavailable`.
Use only operation and outcome attributes. The application owns shutdown.
See [signal ownership](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/operational-logging-coverage.md) and [trace interpretation](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/internal/diagnostics/README.md).

## Offline analysis

Use a compatible authorized local database and a fixed time window where
available. Retention can change later results. Run from this repository.
Replace `$db` with the chosen file. Keep generated binaries project-local.

| Question | Tool and limits |
| --- | --- |
| Which source might go first? | [Capture shadow](cmd/capture-shadow/) with `-db $db -config config/sidecar.json -recent 8 -wait 10m` compares a forecast to an actual claim. It cannot dispatch. |
| Would repeated feedback change selection? | [Recommendation replay](cmd/recommendation-replay/) with `-db $db -from <UTC> -until <UTC>`, then repeat with `-respect-repeated`. Use whole seconds and an exclusive end. |
| Which event calls might be avoided? | [Semantic replay](cmd/semantic-replay/) with `-database $db -limit 100` reads 1–500 completed sessions, up to 1,000 events and 30 reports per session. |
| How might topic routing change? | [Topic replay](cmd/topic-replay/) with `-db $db` uses a fixed historical cutoff. Recorded model verdicts are comparison labels with limited coverage. |
| Where did a candidate first appear? | Python 3.11+ with `python -B scripts/discovery_audit.py $db <from> <until> --v2`. Use timestamps with offsets, an exclusive end and comparable settings. Count cumulative browser time once. |

For example, `go build -o .go-build/semantic-replay.exe ./cmd/semantic-replay`
builds the semantic tool. No replay establishes real savings, production
quality or authority to switch policies.

## Authentication fixtures

Keep [fixture sources](scripts/auth-session-fixture/) separate from live
profiles. [Manual integration](scripts/test-x-manual-runtime-integration.ps1)
uses an accountless synthetic connector. [QA entry](scripts/test-x-qa-entry.ps1)
exercises isolation, leases, RPC overlap and cleanup. `-StagingOnly` compiles
without running the native test binaries. Run fixture-only packages separately.

```powershell
go test -p 1 -tags 'auth_session_dev,auth_session_fixture' ./cmd/auth-session-fixture-ui ./cmd/auth-session-process-fixture ./internal/sessionverifier/x
```

Never include these fixture tags in production. A prepared QA plan cannot
authorize startup, transfer a real session or commit capture evidence.
A source or asset change needs new preparation. The [fixture notebook](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/scripts/auth-session-fixture/README.md)
preserves the synthetic cases, historical evidence, commands and recovery
procedures. For the scripts that package activation instructions see
[isolated QA](docs/CAPTURE.md#isolated-qa).

## Original files

[Complete pre-consolidation tree](https://github.com/abangkis/AkuSidecar/tree/e61287876b17cc13d6116e31a4375728230d66c3)
· [Database maintenance](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/database-maintenance.md) · [Replay methodology](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/docs/semantic-replay.md)
· [Capture comparison](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/cmd/capture-shadow/README.md) · [Discovery sample](https://github.com/abangkis/AkuSidecar/blob/e61287876b17cc13d6116e31a4375728230d66c3/scripts/discovery_audit.md)

**Next** · [Trace a batch from admission to cleanup](docs/CAPTURE.md)
