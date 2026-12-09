param(
    [Parameter(Mandatory = $true)][string]$Go,
    [string]$OutputDirectory = ''
)

$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$goPath = (Resolve-Path -LiteralPath $Go).Path
if ([string]::IsNullOrWhiteSpace($OutputDirectory)) {
    $OutputDirectory = Join-Path $env:TEMP ('gravityquota-handle-audit-' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
}
$OutputDirectory = [IO.Path]::GetFullPath($OutputDirectory)
New-Item -ItemType Directory -Path $OutputDirectory -Force | Out-Null
$env:GQ_AUDIT_HANDLE_STAGE_DIR = $OutputDirectory
$testOutput = Join-Path $OutputDirectory 'go-test-output.log'
$testError = Join-Path $OutputDirectory 'go-test-error.log'
$goTest = Start-Process -FilePath $goPath `
    -ArgumentList @('test', '-run', '^TestAuditHandleGrowthStages$', '-count=1', '-v', './internal/agy') `
    -WorkingDirectory $repo -PassThru -WindowStyle Hidden `
    -RedirectStandardOutput $testOutput -RedirectStandardError $testError
$powershell = Join-Path $env:SystemRoot 'System32\WindowsPowerShell\v1.0\powershell.exe'
$inspector = Join-Path $PSScriptRoot 'audit-windows-handle-types.ps1'
$names = @('warm', 'batch-1', 'batch-2', 'batch-3')
$snapshots = @{}
$stages = @{}

try {
    foreach ($name in $names) {
        $stagePath = Join-Path $OutputDirectory "stage-$name.json"
        $deadline = [DateTime]::UtcNow.AddMinutes(2)
        while (-not (Test-Path -LiteralPath $stagePath)) {
            $goTest.Refresh()
            if ($goTest.HasExited) { throw "go test exited before stage $name; see $testError" }
            if ([DateTime]::UtcNow -ge $deadline) { throw "timed out waiting for stage $name" }
            Start-Sleep -Milliseconds 100
        }

        $stage = Get-Content -LiteralPath $stagePath -Raw | ConvertFrom-Json
        $rawCounts = & $powershell -NoProfile -File $inspector -TargetPid ([int]$stage.pid)
        if ($LASTEXITCODE -ne 0) { throw "handle type inspection failed at stage $name" }
        $parsed = ($rawCounts -join "`n") | ConvertFrom-Json
        $counts = @{}
        foreach ($property in $parsed.PSObject.Properties) { $counts[$property.Name] = [int]$property.Value }
        $snapshots[$name] = $counts
        $stages[$name] = $stage
        [IO.File]::WriteAllText((Join-Path $OutputDirectory "types-$name.json"),
            (ConvertTo-Json -InputObject $counts -Depth 4), [Text.UTF8Encoding]::new($false))
        New-Item -ItemType File -Path (Join-Path $OutputDirectory "continue-$name") -Force | Out-Null
    }

    $goTest.WaitForExit()
    $goTest.Refresh()
    $testLog = Get-Content -LiteralPath $testOutput -Raw
    if ($testLog -notmatch '(?m)^PASS\s*$') { throw "staged handle test did not pass; see $testOutput and $testError" }
}
finally {
    $goTest.Refresh()
    if (-not $goTest.HasExited) {
        & "$env:SystemRoot\System32\taskkill.exe" /PID $goTest.Id /T /F *> $null
    }
}

$baseline = $snapshots['warm']
foreach ($name in $names) {
    $stage = $stages[$name]
    Write-Output ("{0}: pid={1} handles={2} goroutines={3}" -f $name, $stage.pid, $stage.handles, $stage.goroutines)
    if ($name -eq 'warm') { continue }
    $deltas = @()
    $allTypes = @($baseline.Keys + $snapshots[$name].Keys | Sort-Object -Unique)
    foreach ($type in $allTypes) {
        $before = if ($baseline.ContainsKey($type)) { $baseline[$type] } else { 0 }
        $after = if ($snapshots[$name].ContainsKey($type)) { $snapshots[$name][$type] } else { 0 }
        if ($after -ne $before) { $deltas += ("{0} {1:+#;-#;0}" -f $type, ($after - $before)) }
    }
    Write-Output ("{0} type-count delta: {1}" -f $name, $(if ($deltas.Count) { $deltas -join ', ' } else { 'none' }))
}
Write-Output "Handle audit evidence: $OutputDirectory"
