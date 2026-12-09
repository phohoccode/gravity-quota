param(
    [Parameter(Mandatory)][string]$Gq,
    [Parameter(Mandatory)][string]$Agy,
    [Parameter(Mandatory)][string]$DataDir,
    [string]$Go,
    [string[]]$Profiles = @('alpha', 'beta')
)

$ErrorActionPreference = 'Stop'

function Read-Expiry([string]$Profile) {
    $relativePath = "p-$Profile\.gemini\antigravity-cli\antigravity-oauth-token"
    try {
        $document = ConvertFrom-Json -InputObject ([IO.File]::ReadAllText((Join-Path $DataDir $relativePath)))
        $value = $document.token.expiry
        if ($value -is [DateTime]) {
            return [DateTimeOffset]$value
        }
        if ($value -isnot [string] -or $value -notmatch '^\d{4}-\d{2}-\d{2}T.*(?:Z|[+-]\d{2}:\d{2})$') {
            throw 'Missing expiry'
        }
        return [DateTimeOffset]::Parse($value, [Globalization.CultureInfo]::InvariantCulture)
    } catch {
        throw "PENDING ${Profile}: could not read the access-token expiry as timestamp metadata."
    }
}

if ($Profiles.Count -lt 2 -or @($Profiles | Select-Object -Unique).Count -ne $Profiles.Count -or
    @($Profiles | Where-Object { $_ -cnotmatch '^[a-z0-9][a-z0-9-]{0,31}$' }).Count) {
    throw 'Supply at least two distinct GravityQuota profile names.'
}

$before = @{}
$observedAt = [DateTimeOffset]::UtcNow
$due = $observedAt
foreach ($profile in $Profiles) {
    $expiry = Read-Expiry $profile
    if ($expiry -le $observedAt) {
        throw "PENDING ${profile}: start the observation while its access token is still valid."
    }
    $before[$profile] = $expiry
    if ($expiry -gt $due) { $due = $expiry }
    "PENDING $profile observed_at=$($observedAt.ToString('o')) original_expiry=$($expiry.ToString('o'))"
}

$due = $due.AddSeconds(5)
while (($remaining = ($due - [DateTimeOffset]::UtcNow).TotalSeconds) -gt 0) {
    Start-Sleep -Seconds ([int][Math]::Ceiling([Math]::Min(30, $remaining)))
}
foreach ($profile in $Profiles) {
    if ((Read-Expiry $profile) -ne $before[$profile]) {
        throw "PENDING ${profile}: the session changed during observation."
    }
}

$started = [DateTimeOffset]::UtcNow
try {
    $output = & $Gq --data-dir $DataDir --agy $Agy refresh --json @Profiles 2>$null
    $exitCode = $LASTEXITCODE
    $decoded = ConvertFrom-Json -InputObject ($output -join "`n")
    $rows = @($decoded)
} catch {
    throw 'FAIL: the live quota check did not return readable results.'
}

$failed = $exitCode -ne 0
foreach ($profile in $Profiles) {
    $row = @($rows | Where-Object profile -CEQ $profile)
    try { $expiry = Read-Expiry $profile } catch { $expiry = [DateTimeOffset]::MinValue }
    if ($row.Count -eq 1 -and $row[0].status -ceq 'live' -and $null -ne $row[0].quota.groups -and @($row[0].quota.groups).Count -gt 0 -and
        [DateTimeOffset]$row[0].quota.fetched_at -ge $started -and $expiry -gt $started) {
        "PASS $profile checked_at=$($started.ToString('o')) refreshed_expiry=$($expiry.ToString('o')) groups=$(@($row[0].quota.groups).Count)"
    } else {
        $failed = $true
        "FAIL $profile quota or renewed expiry could not be verified"
    }
}
if ($failed) { exit 1 }

if ($Go) {
    if ($Profiles.Count -ne 2) { throw 'The live isolation test requires exactly two profiles.' }
    $variables = @{
        GQ_TEST_AGY = $Agy
        GQ_TEST_PROFILE_A = Join-Path $DataDir ('p-' + $Profiles[0])
        GQ_TEST_PROFILE_B = Join-Path $DataDir ('p-' + $Profiles[1])
    }
    $previous = @{}
    foreach ($name in $variables.Keys) { $previous[$name] = [Environment]::GetEnvironmentVariable($name) }
    Push-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
    try {
        foreach ($name in $variables.Keys) { [Environment]::SetEnvironmentVariable($name, $variables[$name]) }
        $check = & $Go test -count=1 -run '^TestLiveIsolatedAccounts$' -v ./internal/agy 2>$null
        if ($LASTEXITCODE -ne 0 -or ($check -join "`n") -notmatch '(?m)^--- PASS: TestLiveIsolatedAccounts\b') {
            throw 'FAIL: post-refresh live isolation test did not pass.'
        }
        'PASS TestLiveIsolatedAccounts after natural expiry'
    } finally {
        Pop-Location
        foreach ($name in $variables.Keys) { [Environment]::SetEnvironmentVariable($name, $previous[$name]) }
    }
}
