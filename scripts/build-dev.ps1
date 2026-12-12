param(
    [ValidateSet('aku-sidecar.exe', 'aku-sidecar.next.exe')]
    [string] $OutputName = 'aku-sidecar.exe',
    [switch] $Verify,
    [scriptblock] $OnStage
)

$ErrorActionPreference = 'Stop'
$repoRoot = Split-Path -Parent $PSScriptRoot
. (Join-Path $PSScriptRoot 'source-cache.ps1')
$sourceBuildCaches = Get-SourceBuildCachePaths -Repository (Split-Path -Parent $PSScriptRoot)
. (Join-Path $PSScriptRoot 'worker-backup-retention.ps1')
. (Join-Path $PSScriptRoot 'native-stage-retention.ps1')
. (Join-Path $PSScriptRoot 'dev-runtime-contract.ps1')
$runtimeOperation = Enter-DevRuntimeOperation (Join-Path $repoRoot 'runtime\dev')
try {
if ($Verify) {
    & (Join-Path $PSScriptRoot 'test-native-reader-regression.ps1')
    if ($LASTEXITCODE -ne 0) { throw 'Native reader regression gate failed.' }
}
$runtimeDir = Join-Path $repoRoot 'runtime\dev'
$workerStager = Join-Path (Split-Path -Parent $repoRoot) 'AkuBrowser\scripts\stage-capture-worker.ps1'
if (-not (Test-Path -LiteralPath $workerStager -PathType Leaf)) {
    throw "Required pin-checked worker staging helper is missing: $workerStager"
}

function Resolve-WorkspaceSharedTemp {
    $cursor = Get-Item -LiteralPath $repoRoot
    while ($null -ne $cursor) {
        $candidate = Join-Path $cursor.FullName 'SharedTemp'
        if (Test-Path -LiteralPath $candidate -PathType Container) {
            return [IO.Path]::GetFullPath($candidate)
        }
        $cursor = $cursor.Parent
    }
    throw "No workspace SharedTemp directory was found above $repoRoot"
}

$sharedTempRoot = Resolve-WorkspaceSharedTemp
$goTempRoot = [IO.Path]::GetFullPath((Join-Path $sharedTempRoot "akusidecar-go-build-$PID"))
$sharedTempBoundary = $sharedTempRoot.TrimEnd('\') + '\'
if (-not $goTempRoot.StartsWith($sharedTempBoundary, [StringComparison]::OrdinalIgnoreCase)) {
    throw "Resolved Go temporary directory escapes SharedTemp: $goTempRoot"
}

$previousGoCache = $env:GOCACHE
$previousGoModCache = $env:GOMODCACHE
$previousGoTmpDir = $env:GOTMPDIR
$previousGitTerminalPrompt = $env:GIT_TERMINAL_PROMPT
$previousGcmInteractive = $env:GCM_INTERACTIVE
$env:GOCACHE = $sourceBuildCaches.GoBuild
$env:GOMODCACHE = $sourceBuildCaches.GoModules
$env:GOTMPDIR = $goTempRoot

@($runtimeDir, $env:GOCACHE, $env:GOMODCACHE, $env:GOTMPDIR) | ForEach-Object {
    New-Item -ItemType Directory -Path $_ -Force | Out-Null
}

$output = Join-Path $runtimeDir $OutputName
$candidateBuild = $OutputName -eq 'aku-sidecar.next.exe'
$suffix = if ($candidateBuild) { '.next' } else { '' }
$workerDirectoryName = if ($OutputName -eq 'aku-sidecar.next.exe') { 'capture-worker.next' } else { 'capture-worker' }
$provenancePath = "$output.runtime-state.json"
$workerDestination = [IO.Path]::GetFullPath((Join-Path $runtimeDir $workerDirectoryName))
$runtimeBoundary = [IO.Path]::GetFullPath($runtimeDir).TrimEnd('\') + '\'
if (-not $workerDestination.StartsWith($runtimeBoundary, [StringComparison]::OrdinalIgnoreCase)) { throw 'Worker destination escaped development runtime.' }
$workerBackupPrefix = ".build-dev-$workerDirectoryName-rollback-"
Assert-WorkerBackupCopyReady -RuntimeRoot $runtimeDir -WorkerRoot $workerDestination -BackupPrefix $workerBackupPrefix
Push-Location $repoRoot
try {
    $env:GIT_TERMINAL_PROMPT = '0'
    $env:GCM_INTERACTIVE = '0'
    # Compile development capabilities once; config and process consent still
    # select whether any X concurrency is used. Release builds are unchanged.
    if ($OnStage) { & $OnStage 'build Sidecar' }
    & go build -trimpath -tags auth_session_dev -o $output .\cmd\akusidecar
    if ($LASTEXITCODE -ne 0) {
        throw "Go build failed with exit code $LASTEXITCODE."
    }

    if ($OnStage) { & $OnStage 'build and stage reader broker' }
    & go build -trimpath -ldflags '-H=windowsgui' -o (Join-Path $runtimeDir ('aku-reader-broker' + $suffix + '.exe')) .\cmd\aku-reader-broker
    if ($LASTEXITCODE -ne 0) { throw 'Reader broker helper build failed.' }
    $brokerDirectory = Join-Path $runtimeDir ('ui-reader-broker' + $suffix)
    New-Item -ItemType Directory -Path $brokerDirectory -Force | Out-Null
    foreach ($asset in @('manifest.json', 'content.js', 'service-worker.js')) {
        Copy-Item -LiteralPath (Join-Path $repoRoot "ui-reader-broker\$asset") -Destination (Join-Path $brokerDirectory $asset) -Force
    }
    # A candidate build must not overwrite the active helper or host manifest.
    & (Join-Path $PSScriptRoot 'register-reader-broker-dev.ps1') -RuntimeDirectory $runtimeDir -Candidate:$candidateBuild

    # Quiet and Headless resolve their pinned worker beside the Sidecar binary.
    # Use the release stager so development keeps the same runtime contract.
    # The release stager accepts project build/artifact roots, not runtime/dev.
    # Stage there first, then retain the old development assets before promotion.
    if ($OnStage) { & $OnStage 'stage capture worker' }
    $workerStage = Join-Path $repoRoot ('build\dev-worker-stage-' + [Guid]::NewGuid().ToString('n'))
    $workerProvenanceText = & $workerStager -DestinationDirectory $workerStage
    $workerProvenance = ($workerProvenanceText | Out-String) | ConvertFrom-Json
    if ($workerProvenance.status -ne 'ok') { throw 'Capture worker staging failed.' }
    foreach ($required in @('node.exe', 'node.pin.json', 'workerassets/shared/quiet-worker.mjs', 'workerassets/shared/worker-runtime.mjs')) {
        if (-not (Test-Path -LiteralPath (Join-Path $workerStage $required) -PathType Leaf)) { throw "Missing capture runtime file: $required" }
    }
    foreach ($excluded in @('headless', 'workerassets/owned', 'workerassets/native-pilot')) {
        if (Test-Path -LiteralPath (Join-Path $workerStage $excluded)) { throw "Unexpected development worker payload: $excluded" }
    }
    $priorWorkerStage = Join-Path $runtimeDir ($workerBackupPrefix + [Guid]::NewGuid().ToString('n'))
    $workerStageBackedUp = $false
    try {
        if (Test-Path -LiteralPath $workerDestination -PathType Container) {
            Move-Item -LiteralPath $workerDestination -Destination $priorWorkerStage
            $workerStageBackedUp = $true
        }
        Move-Item -LiteralPath $workerStage -Destination $workerDestination
    } catch {
        if ($workerStageBackedUp -and -not (Test-Path -LiteralPath $workerDestination)) { Move-Item -LiteralPath $priorWorkerStage -Destination $workerDestination }
        throw
    }
    $workerProvenance.destinationDirectory = $workerDestination

    if ($OnStage) { & $OnStage 'stage native X assets' }
    $nativeStage = Join-Path $repoRoot ('build\dev-native-stage-' + [Guid]::NewGuid().ToString('N'))
    $null = & (Join-Path $workerDestination 'node.exe') (Join-Path $PSScriptRoot 'stage-dev-x-assets.mjs') $nativeStage
    if ($LASTEXITCODE -ne 0) { throw 'Development X capability staging failed.' }
    foreach ($name in @('main-browser-transport', 'x-daily-owner')) {
        $destination = Join-Path $runtimeDir ($name + $suffix)
        if (Test-Path -LiteralPath $destination) {
            Move-Item -LiteralPath $destination -Destination (Join-Path $nativeStage ($name + '.previous'))
        }
        Move-Item -LiteralPath (Join-Path $nativeStage $name) -Destination $destination
    }

    $domainSource = Get-Content -LiteralPath (Join-Path $repoRoot 'internal\domain\types.go') -Raw
    if ($domainSource -notmatch 'ApplicationVersion\s*=\s*"([^"]+)"') {
        throw 'AkuSidecar ApplicationVersion could not be read for development provenance.'
    }
    if ($OnStage) { & $OnStage 'record build provenance and clean staging' }
    $applicationVersion = $Matches[1]
    $sourceCommit = (& git -C $repoRoot rev-parse HEAD | Out-String).Trim()
    if ($LASTEXITCODE -ne 0 -or [string]::IsNullOrWhiteSpace($sourceCommit)) {
        throw 'AkuSidecar source commit could not be read for development provenance.'
    }
    $sourceDirty = -not [string]::IsNullOrWhiteSpace((& git -C $repoRoot status --porcelain | Out-String).Trim())
    $binaryHash = (Get-FileHash -LiteralPath $output -Algorithm SHA256).Hash.ToLowerInvariant()
    $provenance = [ordered]@{
        schemaVersion = 1
        component = 'AkuSidecar'
        version = $applicationVersion
        sourceCommit = $sourceCommit
        sourceDirty = $sourceDirty
        builtAtUtc = [DateTime]::UtcNow.ToString('o')
        binaryFile = $OutputName
        binarySha256 = $binaryHash
        captureWorker = $workerProvenance
        buildTags = @('auth_session_dev')
        bundleSchema = 'aku.dev-runtime-bundle.v1'
        artifacts = @(Get-DevRuntimeInventory $runtimeDir -Candidate:$candidateBuild)
    }
    $temporaryProvenance = "$provenancePath.tmp"
    [IO.File]::WriteAllText(
        $temporaryProvenance,
        ($provenance | ConvertTo-Json -Depth 5),
        [Text.UTF8Encoding]::new($false)
    )
    Move-Item -LiteralPath $temporaryProvenance -Destination $provenancePath -Force
    $null = Remove-NativeStageAfterSuccess -BuildRoot (Join-Path $repoRoot 'build') -StagePath $nativeStage -BuildSucceeded
    if ($workerStageBackedUp) {
        $null = Remove-WorkerBackupAfterSuccess -RuntimeRoot $runtimeDir -BackupPath $priorWorkerStage -BackupPrefix $workerBackupPrefix
    }
}
finally {
    $env:GOCACHE = $previousGoCache
    $env:GOMODCACHE = $previousGoModCache
    $env:GOTMPDIR = $previousGoTmpDir
    $env:GIT_TERMINAL_PROMPT = $previousGitTerminalPrompt
    $env:GCM_INTERACTIVE = $previousGcmInteractive
    Pop-Location
    if (Test-Path -LiteralPath $goTempRoot -PathType Container) {
        $resolvedCleanup = [IO.Path]::GetFullPath($goTempRoot)
        if (-not $resolvedCleanup.StartsWith($sharedTempBoundary, [StringComparison]::OrdinalIgnoreCase)) {
            throw "Refusing to clean a Go temporary directory outside SharedTemp: $resolvedCleanup"
        }
        Remove-Item -LiteralPath $resolvedCleanup -Recurse -Force
    }
}

Write-Host "Built AkuSidecar: $output"
Write-Host "Recorded development provenance: $provenancePath"
} finally {
    try { $runtimeOperation.ReleaseMutex() } finally { $runtimeOperation.Dispose() }
}
