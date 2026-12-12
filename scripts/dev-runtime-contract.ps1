# Shared development bundle contract. Loading this file has no side effects.
function Get-DevWorkerDirectoryName([string] $RuntimeRoot) {
    # Existing installations and rollback bundles use the original directory.
    if ((Test-Path -LiteralPath (Join-Path $RuntimeRoot 'headless-worker') -PathType Container) -and
        -not (Test-Path -LiteralPath (Join-Path $RuntimeRoot 'capture-worker'))) { return 'headless-worker' }
    return 'capture-worker'
}

function Get-DevRuntimeEntries([string] $WorkerName = 'capture-worker') {
    if ($WorkerName -notin @('headless-worker', 'capture-worker')) { throw 'Invalid worker directory.' }
    @(
        @{ Candidate = 'aku-sidecar.next.exe'; Target = 'aku-sidecar.exe' },
        @{ Candidate = 'aku-reader-broker.next.exe'; Target = 'aku-reader-broker.exe' },
        @{ Candidate = 'ui-reader-broker.next'; Target = 'ui-reader-broker' },
        @{ Candidate = 'com.akubrowser.reader_activation.next.json'; Target = 'com.akubrowser.reader_activation.json' },
        @{ Candidate = 'capture-worker.next'; Target = $WorkerName },
        @{ Candidate = 'main-browser-transport.next'; Target = 'main-browser-transport' },
        @{ Candidate = 'x-daily-owner.next'; Target = 'x-daily-owner' }
    )
}

function Get-DevRuntimeRelativeFilePath([string] $Directory, [string] $File) {
    # Windows PowerShell 5.1 lacks Path.GetRelativePath. Inventory only needs
    # descendants, so use the same containment rule on both supported shells.
    $boundary = [IO.Path]::GetFullPath($Directory).TrimEnd([IO.Path]::DirectorySeparatorChar) + [IO.Path]::DirectorySeparatorChar
    $absoluteFile = [IO.Path]::GetFullPath($File)
    if (-not $absoluteFile.StartsWith($boundary, [StringComparison]::OrdinalIgnoreCase)) {
        throw 'Development inventory file is outside its bundle entry.'
    }
    return $absoluteFile.Substring($boundary.Length).Replace([char]92, [char]47)
}

function Get-DevRuntimeInventory([string] $RuntimeRoot, [switch] $Candidate) {
    $root = Get-WorkerBackupCanonicalRuntimeRoot $RuntimeRoot
    $rows = @()
    $workerName = if ($Candidate) { 'capture-worker' } else { Get-DevWorkerDirectoryName $root }
    foreach ($entry in Get-DevRuntimeEntries $workerName) {
        $name = if ($Candidate) { $entry.Candidate } else { $entry.Target }
        $path = Join-Path $root $name
        if (-not (Test-Path -LiteralPath $path)) { throw "Development bundle entry is missing: $name" }
        $item = Get-Item -LiteralPath $path -Force
        $files = if ($item.PSIsContainer) { @(Get-ChildItem -LiteralPath $path -Recurse -Force) } else { @($item) }
        foreach ($file in @($item) + $files) {
            if (($file.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0) { throw 'Development bundle contains a reparse point.' }
        }
        foreach ($file in $files | Where-Object { -not $_.PSIsContainer }) {
            $relative = if ($item.PSIsContainer) { $entry.Target + '/' + (Get-DevRuntimeRelativeFilePath $path $file.FullName) } else { $entry.Target }
            $rows += [pscustomobject]@{ path = $relative; sha256 = (Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash.ToLowerInvariant() }
        }
    }
    return @($rows | Sort-Object path)
}

function Assert-DevRuntimeBundle([string] $RuntimeRoot, [switch] $Candidate) {
    $name = if ($Candidate) { 'aku-sidecar.next.exe.runtime-state.json' } else { 'aku-sidecar.exe.runtime-state.json' }
    $path = Join-Path $RuntimeRoot $name
    if (-not (Test-Path -LiteralPath $path -PathType Leaf)) { throw 'Development bundle provenance is missing.' }
    $state = Get-Content -LiteralPath $path -Raw -Encoding UTF8 | ConvertFrom-Json
    if ($state.bundleSchema -ne 'aku.dev-runtime-bundle.v1' -or @($state.buildTags).Count -ne 1 -or $state.buildTags[0] -ne 'auth_session_dev') {
        throw 'Development bundle capability/provenance contract is invalid.'
    }
    $actual = @(Get-DevRuntimeInventory $RuntimeRoot -Candidate:$Candidate)
    # Inventory order may differ between Windows PowerShell cultures. Compare
    # both lists using the current ordering without relaxing any file/hash check.
    $expectedArtifacts = @($state.artifacts | Sort-Object path)
    if (($actual | ConvertTo-Json -Depth 5 -Compress) -cne ($expectedArtifacts | ConvertTo-Json -Depth 5 -Compress)) {
        throw 'Development bundle hashes do not match provenance.'
    }
    if (($actual | Where-Object path -eq 'aku-sidecar.exe').sha256 -cne $state.binarySha256) { throw 'Development binary hash disagrees with provenance.' }
    return $state
}

function Test-DevRuntimeProcessId($Value) {
    return ($Value -is [int] -or $Value -is [long] -or $Value -is [uint32] -or $Value -is [uint64]) -and
        $Value -ge 1 -and $Value -le [uint32]::MaxValue
}

function Get-DevRuntimeServiceStatus($Status) {
    if ($null -eq $Status -or $Status -is [array] -or $Status -is [string]) {
        throw 'Supervisor status is not a service response object.'
    }
    $responseProperty = $Status.PSObject.Properties['response']
    $servicesProperty = $Status.PSObject.Properties['services']
    if ($null -ne $responseProperty) {
        if ($null -ne $servicesProperty) { throw 'Supervisor status contains ambiguous service collections.' }
        $response = $responseProperty.Value
        if ($null -eq $response -or $response -is [array] -or $response -is [string]) {
            throw 'Supervisor status response is invalid.'
        }
        $servicesProperty = $response.PSObject.Properties['services']
    }
    if ($null -eq $servicesProperty -or $servicesProperty.Value -isnot [array]) {
        throw 'Supervisor status has no valid services array.'
    }
    $service = @($servicesProperty.Value | Where-Object {
        $null -ne $_ -and $null -ne $_.PSObject.Properties['id'] -and $_.id -ceq 'akusidecar'
    })
    if ($service.Count -ne 1) { throw 'Supervisor did not report exactly one AkuSidecar service.' }
    $service = $service[0]
    $rootProperty = $service.PSObject.Properties['rootPid']
    $ownedProperty = $service.PSObject.Properties['ownedPids']
    # Missing or malformed ownership must never look like an exited service.
    if ($null -eq $rootProperty -or $null -eq $ownedProperty -or $ownedProperty.Value -isnot [array]) {
        throw 'Supervisor service ownership fields are missing or invalid.'
    }
    if ($null -ne $rootProperty.Value -and -not (Test-DevRuntimeProcessId $rootProperty.Value)) {
        throw 'Supervisor service root PID is invalid.'
    }
    foreach ($ownedId in $ownedProperty.Value) {
        if (-not (Test-DevRuntimeProcessId $ownedId)) { throw 'Supervisor service owned PID is invalid.' }
    }
    return $service
}

function Get-DevRuntimeServicePlan([string] $Repository, [string] $ConfigurationPath) {
    if (-not (Test-Path -LiteralPath $ConfigurationPath -PathType Leaf)) { throw 'Supervisor configuration is missing.' }
    $configuration = Get-Content -LiteralPath $ConfigurationPath -Raw -Encoding UTF8 | ConvertFrom-Json
    $service = $configuration.services.akusidecar
    $target = Join-Path $Repository 'runtime\dev\aku-sidecar.exe'
    if ($null -eq $service -or -not [IO.Path]::IsPathRooted([string]$service.command) -or
        -not [IO.Path]::GetFullPath([string]$service.command).Equals([IO.Path]::GetFullPath($target), [StringComparison]::OrdinalIgnoreCase)) {
        throw 'Development handoff required: akusidecar must be registered to runtime/dev/aku-sidecar.exe. No registration or runtime was changed.'
    }
    if (-not [IO.Path]::GetFullPath([string]$service.cwd).Equals([IO.Path]::GetFullPath($Repository), [StringComparison]::OrdinalIgnoreCase)) {
        throw 'Development service cwd does not match this checkout.'
    }
    $arguments = @($service.args | ForEach-Object { [string]$_ })
    if (@($service.ports).Count -ne 1 -or [int]$service.ports[0] -lt 1024 -or [int]$service.ports[0] -gt 65535) { throw 'Development service requires one explicit valid port.' }
    foreach ($flag in @('--dev', '--app-shell', '--windows-capture-split')) {
        if (@($arguments | Where-Object { $_ -eq $flag }).Count -ne 1) { throw "Development service requires exactly one $flag argument." }
    }
    foreach ($flag in @('--config', '--database', '--port', '--ui-chromium-path', '--bridge-extension-origin')) {
        $count = 0
        for ($i = 0; $i -lt $arguments.Count; $i++) {
            if ($arguments[$i] -eq $flag) {
                if ($i + 1 -ge $arguments.Count -or $arguments[$i + 1].StartsWith('--')) { throw "Missing value for $flag." }
                $count++
            } elseif ($arguments[$i].StartsWith($flag + '=')) { $count++ }
        }
        if ($count -gt 1 -or ($flag -in @('--config', '--ui-chromium-path', '--bridge-extension-origin') -and $count -ne 1)) {
            throw "Ambiguous or missing development argument: $flag"
        }
    }
    foreach ($argument in $arguments) {
        if ($argument -match '^--(?:dev|app-shell|windows-capture-split)=') { throw 'Development boolean flags must not be overridden.' }
        if ($argument -match '^--(?:database-inspect|runtime-candidate-probe|dev-session-reuse|dev-x-manual-plan|dev-qa-pilot-plan)(?:=|$)') {
            throw 'Diagnostic/QA selectors cannot be registered as the daily development service.'
        }
    }
    $configArgument = $null
    for ($i = 0; $i -lt $arguments.Count; $i++) {
        if ($arguments[$i] -eq '--config') { $configArgument = $arguments[$i + 1] }
        elseif ($arguments[$i].StartsWith('--config=')) { $configArgument = $arguments[$i].Substring(9) }
    }
    if ([string]::IsNullOrWhiteSpace($configArgument)) { throw 'Development config path is empty.' }
    $configPath = if ([IO.Path]::IsPathRooted($configArgument)) { [IO.Path]::GetFullPath($configArgument) }
        else { [IO.Path]::GetFullPath((Join-Path $service.cwd $configArgument)) }
    return [pscustomobject]@{ Service = $service; Arguments = $arguments; Target = $target; ConfigPath = $configPath }
}

function Invoke-DevRuntimePromotion([string] $RuntimeRoot) {
    $root = Get-WorkerBackupCanonicalRuntimeRoot $RuntimeRoot
    $null = Assert-DevRuntimeBundle $root -Candidate
    $backup = Join-Path $root ('.dev-runtime-rollback-' + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $backup | Out-Null
    $previousWorker = Get-DevWorkerDirectoryName $root
    $steps = @()
    try {
        $entries = @(Get-DevRuntimeEntries) + @(@{ Candidate = 'aku-sidecar.next.exe.runtime-state.json'; Target = 'aku-sidecar.exe.runtime-state.json' })
        foreach ($entry in $entries) {
            $previousName = if ($entry.Target -eq 'capture-worker') { $previousWorker } else { $entry.Target }
            $step = @{ Entry = $entry; PreviousName = $previousName; Saved = $false; Installed = $false }
            $steps += $step
            $destination = Join-Path $root $entry.Target
            $previous = Join-Path $root $previousName
            if (Test-Path -LiteralPath $previous) {
                Move-Item -LiteralPath $previous -Destination (Join-Path $backup $previousName)
                $step.Saved = $true
            }
            Move-Item -LiteralPath (Join-Path $root $entry.Candidate) -Destination $destination
            $step.Installed = $true
        }
        $statePath = Join-Path $root 'aku-sidecar.exe.runtime-state.json'
        $state = Get-Content -LiteralPath $statePath -Raw -Encoding UTF8 | ConvertFrom-Json
        $state.binaryFile = 'aku-sidecar.exe'
        $state.captureWorker.destinationDirectory = Join-Path $root 'capture-worker'
        [IO.File]::WriteAllText($statePath, ($state | ConvertTo-Json -Depth 8), [Text.UTF8Encoding]::new($false))
        $null = Assert-DevRuntimeBundle $root
    } catch {
        $cause = $_
        $restoreErrors = @()
        [array]::Reverse($steps)
        foreach ($step in $steps) {
            try {
                $destination = Join-Path $root $step.Entry.Target
                if ($step.Installed) { Move-Item -LiteralPath $destination -Destination (Join-Path $root $step.Entry.Candidate) }
                if ($step.Saved) { Move-Item -LiteralPath (Join-Path $backup $step.PreviousName) -Destination (Join-Path $root $step.PreviousName) }
            } catch { $restoreErrors += $_.Exception.Message }
        }
        if ($restoreErrors.Count -gt 0) { throw "Development promotion failed: $cause; rollback incomplete at $backup : $($restoreErrors -join '; ')" }
        throw $cause
    }
    return $backup
}

function Enter-DevRuntimeOperation([string] $RuntimeRoot) {
    $root = (Get-WorkerBackupCanonicalRuntimeRoot $RuntimeRoot).ToUpperInvariant()
    $sha = [Security.Cryptography.SHA256]::Create()
    try { $identity = [BitConverter]::ToString($sha.ComputeHash([Text.Encoding]::UTF8.GetBytes($root))).Replace('-', '') }
    finally { $sha.Dispose() }
    $mutex = [Threading.Mutex]::new($false, ('Local\AkuSidecar.DevRuntime.' + $identity))
    try {
        try { $owned = $mutex.WaitOne(0) }
        catch [Threading.AbandonedMutexException] {
            $mutex.ReleaseMutex()
            throw 'A previous development operation ended unexpectedly; inspect the runtime before retrying.'
        }
        if (-not $owned) { throw 'Another development build, restart or rollback cleanup owns this runtime.' }
        return $mutex
    } catch {
        $mutex.Dispose()
        throw
    }
}

function Get-DevRuntimeRollbackPath([string] $RuntimeRoot, [string] $BackupPath) {
    $root = Get-WorkerBackupCanonicalRuntimeRoot $RuntimeRoot
    $backup = Get-WorkerBackupCanonicalRuntimeRoot $BackupPath
    if (-not [IO.Path]::GetDirectoryName($backup).Equals($root, [StringComparison]::OrdinalIgnoreCase) -or
        [IO.Path]::GetFileName($backup) -cnotmatch '^\.dev-runtime-rollback-[0-9a-f]{32}$') {
        throw "Rollback is not an owned immediate child of the runtime root: $backup"
    }
    return $backup
}

function Assert-DevRuntimeRollbackBundle([string] $BackupPath) {
    $workerName = Get-DevWorkerDirectoryName $BackupPath
    $allowed = @((Get-DevRuntimeEntries $workerName | ForEach-Object { $_.Target })) + @('aku-sidecar.exe.runtime-state.json')
    foreach ($entry in Get-ChildItem -LiteralPath $BackupPath -Force -ErrorAction Stop) {
        if ($allowed -cnotcontains $entry.Name) { throw "Unexpected rollback entry: $($entry.FullName)" }
    }
    $entries = @(Get-ChildItem -LiteralPath $BackupPath -Recurse -Force -ErrorAction Stop)
    foreach ($entry in $entries) {
        if (($entry.Attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0) { throw 'Rollback contains a reparse point.' }
        $sourceModule = -not $entry.PSIsContainer -and $entry.Extension -in @('.js', '.mjs', '.cjs')
        if ($entry.Name -match '(?i)^\.env(?:\..*)?$|^(?:\.git|node_modules|cache|profiles?|user[-_]?data|cookies?|sessions?|credentials?|secrets?|tokens?|logs?|reports?|screenshots?)$' -or
            (-not $sourceModule -and $entry.Name -match '(?i)(cookie|session|profile|user[-_]?data|credential|secret|token)') -or
            $entry.Name -match '(?i)\.(?:db(?:-(?:wal|shm|journal))?|sqlite\d?(?:-(?:wal|shm))?|jsonl|log|png|jpe?g|webp|gif|mp4|webm|har|pem|key|pfx|p12|jks)$') {
            throw "Rollback contains data or evidence: $($entry.FullName)"
        }
    }
    $null = Get-WorkerBackupBundleInventory (Join-Path $BackupPath $workerName)
    $null = Assert-DevRuntimeBundle $BackupPath
    return @($entries | Where-Object { -not $_.PSIsContainer })
}

function Remove-DevRuntimeRollbacksAfterSuccess {
    param(
        [Parameter(Mandatory)] [string] $RuntimeRoot,
        [Parameter(Mandatory)] [string] $KeepPath,
        [Parameter(Mandatory)] [string] $VerifiedBinarySha256
    )
    $operation = $null
    try {
        $operation = Enter-DevRuntimeOperation $RuntimeRoot
        $root = Get-WorkerBackupCanonicalRuntimeRoot $RuntimeRoot
        $keep = Get-DevRuntimeRollbackPath $root $KeepPath
        if ($VerifiedBinarySha256 -notmatch '^[0-9a-fA-F]{64}$') { throw 'Verified runtime hash is invalid.' }
        $active = Assert-DevRuntimeBundle $root
        if ($active.binarySha256 -ne $VerifiedBinarySha256) { throw 'Runtime changed after startup verification.' }
        $null = Assert-DevRuntimeRollbackBundle $keep
        $success = $true
        foreach ($entry in Get-ChildItem -LiteralPath $root -Directory -Force -ErrorAction Stop) {
            if ($entry.Name -cnotmatch '^\.dev-runtime-rollback-[0-9a-f]{32}$' -or
                $entry.FullName.Equals($keep, [StringComparison]::OrdinalIgnoreCase)) { continue }
            try {
                $backup = Get-DevRuntimeRollbackPath $root $entry.FullName
                if ($null -ne (Test-WorkerBackupProcessReference $backup)) { throw 'A process still references this rollback.' }
                $files = @(Assert-DevRuntimeRollbackBundle $backup)
                # Check every handle before deleting any file in this bundle.
                $handles = [Collections.Generic.List[IO.FileStream]]::new()
                try {
                    foreach ($file in $files) {
                        $handles.Add([IO.File]::Open($file.FullName, [IO.FileMode]::Open, [IO.FileAccess]::Read, [IO.FileShare]::None))
                    }
                } finally {
                    foreach ($handle in $handles) { $handle.Dispose() }
                }
                if ($null -ne (Test-WorkerBackupProcessReference $backup)) { throw 'A process started using this rollback.' }
                Remove-Item -LiteralPath $backup -Recurse -Force -ErrorAction Stop
                if (Test-Path -LiteralPath $backup) { throw 'Rollback remains after cleanup.' }
            } catch {
                $success = $false
                Write-Warning "Older development rollback retained: $($entry.FullName). $($_.Exception.Message)"
            }
        }
        return $success
    } catch {
        Write-Warning "Development rollback cleanup deferred. $($_.Exception.Message)"
        return $false
    } finally {
        if ($null -ne $operation) {
            try { $operation.ReleaseMutex() } finally { $operation.Dispose() }
        }
    }
}
