[CmdletBinding(SupportsShouldProcess = $true)]
param()

$ErrorActionPreference = 'Stop'
$project = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).Path
$expectedDist = [IO.Path]::GetFullPath((Join-Path $project 'dist'))
$dist = Get-Item -LiteralPath $expectedDist -Force
if (-not $dist.PSIsContainer -or $dist.FullName -ne $expectedDist -or
    ($dist.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
    throw 'Refusing cleanup: dist must be a regular directory inside this repository.'
}
if (Test-Path -LiteralPath (Join-Path $expectedDist '.build-windows.lock')) {
    throw 'A Windows build lock exists. Finish or inspect that build before cleanup.'
}

$buildInfoPath = Join-Path $expectedDist 'buildinfo.json'
$buildInfo = Get-Content -LiteralPath $buildInfoPath -Raw -Encoding UTF8 | ConvertFrom-Json
$packageName = $buildInfo.product_name + '-v' + $buildInfo.version + '-windows-amd64.zip'
$keep = @('gq.exe', 'gq.exe.sha256', 'SHA256SUMS.txt', $packageName, 'install-windows.ps1',
    'buildinfo.json', 'COPYRIGHT', 'LICENSE', 'THIRD_PARTY_NOTICES.md')
foreach ($name in $keep) {
    $file = Get-Item -LiteralPath (Join-Path $expectedDist $name) -Force
    if ($file.PSIsContainer -or ($file.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
        throw ('Expected a regular distribution file: ' + $name)
    }
}
$checksum = ((Get-Content -LiteralPath (Join-Path $expectedDist 'gq.exe.sha256') -Raw).Trim() -split '\s+')[0]
$actual = (Get-FileHash -LiteralPath (Join-Path $expectedDist 'gq.exe') -Algorithm SHA256).Hash
if ($checksum -notmatch '^[0-9a-fA-F]{64}$' -or $checksum -ne $actual) {
    throw 'Current gq.exe checksum does not match. Validate the build before cleanup.'
}

$generatedDirectories = @('branding-previews', 'extracted-resources', 'identity-preview',
    'sqlite-evaluation', 'validation')
$obsoleteFiles = @('branding-startup.json', 'gq-before-analytics.exe', 'gq-darwin-validation',
    'gq-linux-validation', 'gq-readable.exe', 'gq-readable.exe.sha256',
    'GravityQuota-windows-amd64.zip', 'LICENSE_PROPOSAL.md')
$candidates = @(Get-ChildItem -LiteralPath $expectedDist -Force | Where-Object { $_.Name -notin $keep })
$distPrefix = $expectedDist + [IO.Path]::DirectorySeparatorChar

function Assert-CleanupTree($Entry) {
    $absolute = [IO.Path]::GetFullPath($Entry.FullName)
    if (-not $absolute.StartsWith($distPrefix, [StringComparison]::OrdinalIgnoreCase) -or
        ($Entry.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
        throw ('Refusing an outside path or reparse point: ' + $absolute)
    }
    if ($Entry.PSIsContainer) {
        foreach ($child in Get-ChildItem -LiteralPath $absolute -Force) {
            Assert-CleanupTree $child
        }
    }
}

# Validate the entire selection before removing anything. Unknown content is
# retained by refusing cleanup, so a custom data directory is never swept up.
foreach ($entry in $candidates) {
    if ($entry.PSIsContainer) {
        if ($entry.Name -notin $generatedDirectories -and $entry.Name -notmatch '^\.staging-[0-9a-f]{32}$') {
            throw ('Unrecognized dist directory; inspect it before cleanup: ' + $entry.Name)
        }
    } elseif ($entry.Name -notin $obsoleteFiles -and $entry.Name -notmatch '^GravityQuota-v[0-9]+\.[0-9]+\.[0-9]+(?:[-+][0-9A-Za-z.-]+)?-windows-amd64\.zip$') {
        throw ('Unrecognized dist file; inspect it before cleanup: ' + $entry.Name)
    }
    Assert-CleanupTree $entry
    if (-not $WhatIfPreference -and -not $entry.PSIsContainer -and $entry.Extension -eq '.exe') {
        $processName = [IO.Path]::GetFileNameWithoutExtension($entry.Name)
        foreach ($runningProcess in Get-Process -Name $processName -ErrorAction SilentlyContinue) {
            if ($runningProcess.Path -and [string]::Equals($runningProcess.Path, $entry.FullName, [StringComparison]::OrdinalIgnoreCase)) {
                throw ('Close the running application before cleanup: ' + $entry.Name)
            }
        }
    }
}

$removed = 0
foreach ($entry in $candidates) {
    if ($PSCmdlet.ShouldProcess($entry.FullName, 'Remove generated distribution artifact')) {
        Remove-Item -LiteralPath $entry.FullName -Recurse -Force
        $removed++
    }
}
Write-Output ('Removed ' + $removed + ' generated entries; current distribution files retained.')
