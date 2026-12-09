param(
    [Parameter(Mandatory = $true)][string]$Go,
    [string]$Duration = '24h',
    [string]$OutputDirectory = ''
)

$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$goPath = (Resolve-Path -LiteralPath $Go).Path
if ([string]::IsNullOrWhiteSpace($OutputDirectory)) {
    $OutputDirectory = Join-Path $env:TEMP ('gravityquota-mock-soak-' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
}
$OutputDirectory = [IO.Path]::GetFullPath($OutputDirectory)
New-Item -ItemType Directory -Path $OutputDirectory -Force | Out-Null

$testOutput = Join-Path $OutputDirectory 'go-test-output.log'
$testError = Join-Path $OutputDirectory 'go-test-error.log'
$telemetry = Join-Path $OutputDirectory 'go-runtime.jsonl'
$monitor = Join-Path $OutputDirectory 'windows-process.jsonl'
$pidFile = Join-Path $OutputDirectory 'test-process.pid'

$env:GQ_AUDIT_SOAK_DURATION = $Duration
$env:GQ_AUDIT_SOAK_TELEMETRY = $telemetry
$env:GQ_AUDIT_SOAK_PID_FILE = $pidFile
$env:GQ_AUDIT_SOAK_OUTAGE_START = '1h'
$env:GQ_AUDIT_SOAK_OUTAGE_END = '2h'

$test = Start-Process -FilePath $goPath `
    -ArgumentList @('test', '-timeout=25h', '-run', '^TestMockLongRunningSoak$', '-count=1', '-v', './internal/dashboard') `
    -WorkingDirectory $repo -PassThru -WindowStyle Hidden `
    -RedirectStandardOutput $testOutput -RedirectStandardError $testError
$started = [DateTime]::UtcNow
$lastPid = 0

try {
    while ($true) {
        $test.Refresh()
        if ($test.HasExited) { break }

        $processId = $test.Id
        if (Test-Path -LiteralPath $pidFile) {
            $rawPid = (Get-Content -LiteralPath $pidFile -Raw).Trim()
            $parsedPid = 0
            if ([int]::TryParse($rawPid, [ref]$parsedPid)) { $processId = $parsedPid }
        }
        $sampled = Get-Process -Id $processId -ErrorAction SilentlyContinue
        if ($null -ne $sampled) { $lastPid = $processId }
        $record = [ordered]@{
            at_utc = [DateTime]::UtcNow.ToString('o')
            test_pid = $processId
            cpu_seconds = if ($sampled) { [Math]::Round($sampled.CPU, 3) } else { $null }
            working_set_bytes = if ($sampled) { $sampled.WorkingSet64 } else { $null }
            peak_working_set_bytes = if ($sampled) { $sampled.PeakWorkingSet64 } else { $null }
            handles = if ($sampled) { $sampled.Handles } else { $null }
            threads = if ($sampled) { $sampled.Threads.Count } else { $null }
        }
        $line = ConvertTo-Json -InputObject $record -Compress
        [IO.File]::AppendAllText($monitor, $line + "`r`n", [Text.UTF8Encoding]::new($false))
        Start-Sleep -Seconds 60
    }
}
finally {
    $test.Refresh()
    if (-not $test.HasExited) {
        & "$env:SystemRoot\System32\taskkill.exe" /PID $test.Id /T /F *> $null
    }
}

$test.Refresh()
$testLog = Get-Content -LiteralPath $testOutput -Raw -ErrorAction SilentlyContinue
$exitCode = if ($testLog -match '(?m)^PASS\s*$' -and $testLog -notmatch '(?m)^FAIL\s*$') { 0 } else { 1 }
$summary = [ordered]@{
    started_at_utc = $started.ToString('o')
    finished_at_utc = [DateTime]::UtcNow.ToString('o')
    requested_duration = $Duration
	go_test_exit_code = $exitCode
    test_pid = $lastPid
    telemetry_file = $telemetry
    process_samples_file = $monitor
    stdout_file = $testOutput
    stderr_file = $testError
}
$summaryPath = Join-Path $OutputDirectory 'runner-summary.json'
[IO.File]::WriteAllText($summaryPath, (ConvertTo-Json -InputObject $summary -Depth 4), [Text.UTF8Encoding]::new($false))
Write-Output "Mock soak evidence: $OutputDirectory"
exit $exitCode
