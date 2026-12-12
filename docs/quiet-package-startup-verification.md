# Quiet verification package on Windows

On 2026-12-11, the Windows verification package started through `AkuBrowserLauncher.exe` with fresh capture and UI profiles. The package used AkuSidecar `a9f38a7`, AkuBrowser builder `70460bb` and AkuBridge `0a094e2`. The build recorded clean sources. All 461 payload files matched the manifest.

| Check | Observed result |
| --- | --- |
| Full startup | Sidecar and database healthy, expected Bridge extension connected, zero source grants on the fresh profile |
| Collection readiness | `state=ready`, `effective=browser`, `quietAvailable=true`, `headlessAvailable=false` |
| Separate loopback capture fixture | Two runs with fresh profiles and the bundled Chromium 152.0.7977.54, Node and Quiet worker returned `x:status:1890000000000000000` in `browser_quiet_hidden` mode, retired the target and reloaded the host |
| Recovery | Candidate released port 11122, original service healthy again, Bridge origin and settings digest matched the preflight |

The capture fixture now uses the explicit host navigation used by Windows startup (AkuSidecar `d9a02ac`). The full startup run used the unmodified candidate executable. This evidence covers the verification package. Ordinary development activation uses the registered runtime and its standard worker bundle.

The local startup receipt is `AkuBrowser/build/quiet-capture-a9f38a7-1796998504626/full-startup-1796999386327/startup-result.json` (SHA-256 `bd986b57fe5b82d49c53b4af740e72af1d2120146afb36b397cf84e20315891c`). The same candidate evidence directory contains `package-verification.json`, `capture.log` and `capture-repeat.log`.

## Offline checks without the legacy collector

Use a disposable copy of AkuSidecar that omits `internal/collection/headless` entirely.
Place the matching AkuBridge checkout beside it. Provide only the pinned Node executable
and its `node.pin.json` in `runtime/dev/capture-worker`. Run from the copy's root with
project-local temporary directories. The UI tests use disposable profiles, loopback
servers and synthetic data. They do not require an authenticated session.

```powershell
if (Test-Path -LiteralPath 'internal/collection/headless') { throw 'Use the isolated source copy' }
$env:AKU_OFFLINE_CHROME = 'C:\Program Files\Google\Chrome\Application\chrome.exe'
$env:AKU_TEST_CHROME_PATH = $env:AKU_OFFLINE_CHROME
$env:AKU_WORKER_DIAGNOSTICS_SMOKE_RUNTIME = (Resolve-Path -LiteralPath 'runtime/dev/capture-worker').Path
$env:AKU_X_DAILY_UI_CHROME = $env:AKU_OFFLINE_CHROME
$env:AKU_POST_SCREENSHOT_SMOKE = '1'
$env:AKU_POST_SCREENSHOT_CHROME = $env:AKU_OFFLINE_CHROME
$node = Join-Path $env:AKU_WORKER_DIAGNOSTICS_SMOKE_RUNTIME 'node.exe'
& $node --test --test-concurrency=2 'internal/collection/workerassets/shared/test/*.test.mjs' 'internal/collection/workerassets/owned/test/*.test.mjs' 'internal/diagnostics/resourcelifecycle/resource-lifecycle.test.mjs' 'scripts/shared-diagnostic-recorder-parity.test.mjs'
& $node scripts/shared-dom-x-baseline.mjs $env:AKU_OFFLINE_CHROME
go test -count=1 -v ./internal/collection/quiet -run '^TestQuietWorkerDiagnostics$'
go test -count=1 -v ./internal/httpapi -run '^Test(RetainedUIOfflineChrome|PostScreenshotChromeOfflineSmoke|XDailyUIOfflineChrome)$'
```

Check every exit code and verify the selected Chrome and diagnostic tests actually run.
The adapter fixtures use the shared asset loader with Quiet's entry module.
Historical `headless` labels in DOM comparisons identify the in-page execution path.
The owned Chrome launcher remains necessary for disposable UI, playback and screenshot tests.

### Compatibility coverage

- The Browser coordinator rejects direct Headless requests before releasing the active owner.
- Quiet diagnostics use the shared protocol and a synthetic capture in `internal/collection/quiet/testdata`.
- `scripts/test-authenticated-quiet-parity.mjs` requires a Quiet probe. Offline checks
  never run authenticated probes or stop the registered runtime.

## Verifying the Go executable independently

The standard, development and Windows builds use the same Browser coordinator. The earlier Windows startup receipt covers the original executable.

Run these checks from the AkuSidecar module root with a project-local build directory.

```powershell
go test -count=1 ./cmd/akusidecar ./internal/collection
go test -count=1 -tags auth_session_dev ./cmd/akusidecar ./internal/collection
go build -o build/AkuSidecar-standard.exe ./cmd/akusidecar
go build -tags auth_session_dev -o build/AkuSidecar-dev.exe ./cmd/akusidecar
go list -deps ./cmd/akusidecar | Select-String '/internal/collection/headless$'
go list -deps -tags auth_session_dev ./cmd/akusidecar | Select-String '/internal/collection/headless$'
```

Both dependency checks should return no matches. Normal startup replaces an old global Headless preference with Browser before resuming work. Manual development databases retain their original settings. Existing session drivers, Timeline items and per-source Daily routes are independent of this preference. Rolling back the binary retains the new Browser preference. Quiet and screenshots still require the shared Node assets. These checks do not exercise a packaged browser.

Run `go test -count=1 ./cmd/akusidecar -run TestStartupCollectionPreference` to reopen a database with an archived hybrid session and verify that a new Update reaches Browser after a compatible Bridge heartbeat. The fixture uses temporary data.

## Shared Node and worker layout

The Windows stager in `AkuBrowser/scripts/stage-capture-worker.ps1` copies only `workerassets/shared` from `internal/collection`. Run `AkuBrowser/scripts/test-capture-worker-packaging.ps1` to check the exact inventory, excluded files and archive pin.

- `capture-worker/node.exe` and `capture-worker/node.pin.json` sit beside the worker subtrees. Quiet and screenshot rendering validate Node via `workerassets.ValidateNode`. Screenshot rendering does not require either capture entry point.
- `capture-worker/workerassets/shared/quiet-worker.mjs` borrows the existing browser.
- Owned Chrome and native-pilot fixtures use their own test or development assets.

The launcher still accepts earlier manifests. Development promotion preserves the previous worker directory name in the rollback bundle. Activate a new developer build only with the matching AkuBrowser stager and AkuSidecar changes together.

### Offline checks with a Windows verification package

Set `$bin` to the absolute package directory containing `AkuSidecar.exe`. Use a disposable test environment. These tests use synthetic posts and fresh profiles.

```powershell
$env:AKU_QUIET_SMOKE_RUNTIME = Join-Path $bin 'capture-worker'
$env:AKU_QUIET_SMOKE_CHROME = Join-Path $bin 'chromium/bin/chrome.exe'
$env:AKU_QUIET_SMOKE_BRIDGE = Join-Path $bin 'AkuBridge'
$env:AKU_QUIET_SMOKE_PACKAGED = '1'
$env:AKU_POST_SCREENSHOT_SMOKE = '1'
$env:AKU_POST_SCREENSHOT_SMOKE_BIN = $bin
$env:AKU_POST_SCREENSHOT_CHROME = $env:AKU_QUIET_SMOKE_CHROME
go test -count=1 -run 'TestQuietCaptureCycleWithoutHeadlessLauncher|TestPostScreenshotChromeOfflineSmoke|TestScreenshotUsesOnlyPinnedSharedNode' ./internal/collection/quiet ./internal/httpapi
```

On 2026-12-12 the Windows verification package passed the 465-file inventory check, the loopback Quiet capture cycle, and whole-post and multipart screenshot tests using its own Chromium and Node. The six separate DOM dump fixtures timed out under the bundled Chromium and passed with locally installed Chrome. These component tests do not establish full application startup, reader behavior, Timeline compatibility or live collection.

### Verify adapter isolation and stored sessions

Use matching AkuBridge and AkuSidecar checkouts. The adapter supplies `feedIdentity` independently of the optional `freshness.verification` policy. The worker keeps existing version strings for diagnostics. Deploy the two parts together.

From AkuSidecar, use Node 24 to run the adapter fixtures with filesystem reads limited to the shared worker and AkuBridge.

```powershell
$shared=(Resolve-Path -LiteralPath 'internal/collection/workerassets/shared').ProviderPath
$bridge=(Resolve-Path -LiteralPath '../AkuBridge').ProviderPath
Push-Location -LiteralPath $shared
node --permission --allow-fs-read="$shared" --allow-fs-read="$bridge" --test --test-isolation=none --test-reporter=spec test/source-freshness-contract.test.mjs test/source-freshness-integration.test.mjs
Pop-Location
```

For the Windows offline Daily tests, set `$bin` as above. The helper runs a synthetic driver with the packaged Node executable.

```powershell
$env:AKU_CHROME_FIXTURE_NODE = Join-Path $bin 'capture-worker/node.exe'
$env:AKU_X_APPLICATION_OWNER_OFFLINE = '1'
go test -count=1 -tags auth_session_dev ./internal/store ./internal/engine ./internal/collection -run 'InstagramOnlyRoute|Daily|Hybrid|CollectionPlan|BrowserSessionKeeps|RunBackend|QuietCollector'
```

The history fixture reopens a disposable database containing literal `hybrid_headless_v1` coverage and checks both session and Timeline views. Daily on Browser changes only selected source drivers. If Instagram alone uses Daily, an existing Browser X command can retain Quiet across recovery and later rounds. Hybrid Facebook still requires Bridge. The tests do not migrate an installed database or exercise live accounts.
