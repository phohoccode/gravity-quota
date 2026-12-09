param(
    [Parameter(Mandatory)][string]$Agy,
    [string]$SignedInProfileRoot
)

$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT') { throw 'This probe requires Windows.' }
$binary = (Resolve-Path -LiteralPath $Agy).ProviderPath
$temp = (Resolve-Path -LiteralPath ([IO.Path]::GetTempPath())).ProviderPath
$scratch = Join-Path $temp ('gravityquota-isolation-' + [guid]::NewGuid())
New-Item -ItemType Directory -Path $scratch | Out-Null
$hostLogs = Join-Path $env:USERPROFILE '.gemini\antigravity-cli\log'
$hostIdentity = $null
$firstProfileIdentity = $null
$authOverrides = @(
	'GEMINI_HOME', 'GEMINI_API_KEY', 'GOOGLE_API_KEY', 'GOOGLE_APPLICATION_CREDENTIALS',
    'AGY_ADC_AUTH', 'GOOGLE_GEMINI_BASE_URL', 'CLOUD_CODE_URL',
	'AGY_CLI_FORCE_FILE_TOKEN_STORAGE', 'SSH_CONNECTION', 'SSH_CLIENT', 'SSH_TTY',
	'XDG_CONFIG_HOME', 'XDG_DATA_HOME', 'XDG_CACHE_HOME', 'XDG_STATE_HOME', 'XDG_RUNTIME_DIR'
)

$cases = @('host', 'home-a', 'home-b', 'file-a', 'file-b', 'host-recheck')
if ($SignedInProfileRoot) {
    $profileRoot = (Resolve-Path -LiteralPath $SignedInProfileRoot).ProviderPath
    $cases = @('host', 'file-a', 'file-b', 'file-a-recheck', 'host-recheck')
}

foreach ($case in $cases) {
    $profile = Join-Path $scratch $case
    if ($SignedInProfileRoot -and $case -like 'file-*') {
        $folder = if ($case -eq 'file-b') { 'B' } else { 'A' }
        $profile = (Resolve-Path -LiteralPath (Join-Path $profileRoot $folder)).ProviderPath
    } else {
        New-Item -ItemType Directory -Path $profile | Out-Null
    }
    $info = New-Object Diagnostics.ProcessStartInfo
    $info.FileName = $binary
    $info.Arguments = 'usage --json'
    $info.WorkingDirectory = $profile
    $info.UseShellExecute = $false
    $info.RedirectStandardOutput = $true
    $info.RedirectStandardError = $true
    $info.RedirectStandardInput = $true
    foreach ($name in $authOverrides) { $info.EnvironmentVariables.Remove($name) }
    $info.EnvironmentVariables['AGY_CLI_DISABLE_AUTO_UPDATE'] = 'true'

    $logDirectory = $hostLogs
    if ($case -match '^(home|file)-') {
        $info.EnvironmentVariables['HOME'] = $profile
        $info.EnvironmentVariables['USERPROFILE'] = $profile
        $info.EnvironmentVariables['GEMINI_HOME'] = Join-Path $profile '.gemini'
        $logDirectory = $profile
    }
    if ($case -like 'file-*') {
        # Experimental storage setting observed in Cockpit Tools.
        $info.EnvironmentVariables['AGY_CLI_FORCE_FILE_TOKEN_STORAGE'] = '1'
    }

    $before = @(Get-ChildItem -LiteralPath $logDirectory -Filter 'cli-*.log' -File -Recurse -ErrorAction SilentlyContinue |
        Select-Object -ExpandProperty FullName)
    $process = [Diagnostics.Process]::Start($info)
    try {
        $process.StandardInput.Close()
        $stdout = $process.StandardOutput.ReadToEndAsync()
        $stderr = $process.StandardError.ReadToEndAsync()
        if (-not $process.WaitForExit(30000)) {
            $process.Kill()
            [pscustomobject]@{ Case = $case; TimedOut = $true } | ConvertTo-Json -Compress
            continue
        }
        $reply = $null
        try { $reply = $stdout.Result | ConvertFrom-Json -ErrorAction Stop } catch {}
        $logs = @(Get-ChildItem -LiteralPath $logDirectory -Filter 'cli-*.log' -File -Recurse -ErrorAction SilentlyContinue |
            Where-Object { $_.FullName -notin $before })
        $fileMode = $false
        $keyringMode = $false
        $identity = $null
        if ($logs.Count -eq 1) {
            $logPath = $logs[0].FullName
            $fileMode = Select-String -LiteralPath $logPath -Pattern 'Using file-based token storage' -Quiet
            $keyringMode = (-not $fileMode) -and (Select-String -LiteralPath $logPath -Pattern 'effective: keyring' -Quiet)
            $line = Select-String -LiteralPath $logPath -Pattern 'server_oauth\.go:.*applyAuthResult: email=([^\s,;"]+@[^\s,;"]+)' |
                Select-Object -Last 1
            if ($line) { $identity = $line.Matches[0].Groups[1].Value }
        }
        if ($case -eq 'host') { $hostIdentity = $identity }
        if ($case -eq 'file-a') { $firstProfileIdentity = $identity }
        $same = $null
        if ($identity -and $hostIdentity) { $same = $identity -ieq $hostIdentity }
        $matchesFirst = $null
        if ($identity -and $firstProfileIdentity) { $matchesFirst = $identity -ieq $firstProfileIdentity }
        $authDiagnostic = ($stdout.Result + $stderr.Result) -match 'not authenticated|authentication required|not logged in|sign.?in|no credentials|no token'
        [pscustomobject]@{
            Case = $case
            Exit = $process.ExitCode
            UsageGroups = @($reply.command.data.groups | Where-Object { $_ }).Count
            LogMatched = $logs.Count -eq 1
            FileMode = $fileMode
            KeyringMode = $keyringMode
            IdentitySeen = [bool]$identity
            SameAsHost = $same
            SameAsFirstProfile = $matchesFirst
            AuthDiagnostic = $authDiagnostic
        } | ConvertTo-Json -Compress
    } finally {
        $process.Dispose()
    }
}
