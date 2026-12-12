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

## Verifying the Go executable independently

The `without_legacy_headless` build tag excludes the legacy Go backend from `cmd/akusidecar`. The standard build keeps it. The Windows builder's `-QuietVerification` option controls worker assets independently. The earlier Windows startup receipt covers the original executable.

Run these checks from the AkuSidecar module root with a project-local build directory.

```powershell
go test -count=1 ./cmd/akusidecar ./internal/collection
go test -count=1 -tags without_legacy_headless ./cmd/akusidecar ./internal/collection
go build -o build/AkuSidecar-standard.exe ./cmd/akusidecar
go build -tags without_legacy_headless -o build/AkuSidecar-without-legacy.exe ./cmd/akusidecar
go list -deps ./cmd/akusidecar | Select-String '/internal/collection/headless$'
go list -deps -tags without_legacy_headless ./cmd/akusidecar | Select-String '/internal/collection/headless$'
```

Only the standard dependency list should match. In the tagged build the coordinator rejects a new Headless selection. Restoring a saved Headless request reports the failure and keeps the current Browser owner. Quiet and screenshots still require the shared Node assets. These checks do not exercise a packaged browser.
