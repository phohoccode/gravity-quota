param(
    [string]$Go = 'go',
    [string]$Version = '',
    [ValidateSet('development','preview','release')][string]$Channel = 'development',
    [string]$Icon = '',
    [switch]$ValidateOnly
)
$ErrorActionPreference = 'Stop'
$project = Split-Path -Parent $PSScriptRoot
$dist = Join-Path $project 'dist'
[void][IO.Directory]::CreateDirectory($dist)
$stage = Join-Path $dist ('.staging-' + [guid]::NewGuid().ToString('N'))
[void][IO.Directory]::CreateDirectory($stage)
$resource = Join-Path $project 'cmd\gq\zz_brand_windows_amd64.syso'
$lockPath = Join-Path $dist '.build-windows.lock'
$lock = $null
$ownResource = $false
$variables = 'GOOS', 'GOARCH', 'CGO_ENABLED'
$previous = @{}
foreach ($name in $variables) { $previous[$name] = [Environment]::GetEnvironmentVariable($name) }
Push-Location -LiteralPath $project
try {
    $lock = [IO.File]::Open($lockPath, [IO.FileMode]::CreateNew, [IO.FileAccess]::Write, [IO.FileShare]::None)
    if (Test-Path -LiteralPath $resource) { throw 'A generated resource already exists; inspect it before building.' }
    $env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
    $goPath = (Get-Command $Go -ErrorAction Stop).Source
    $commit = (& git rev-parse HEAD 2>$null)
    if ($LASTEXITCODE -ne 0) { $commit = 'unknown' }
    $dirty = & git status --porcelain --untracked-files=normal
    if ($dirty -and $commit -ne 'unknown') { $commit += '-dirty' }
    if ($commit -notmatch '^(unknown|[0-9a-f]{40}(-dirty)?)$') { throw 'Invalid git commit metadata.' }
    $built = [DateTime]::UtcNow.ToString('yyyy-MM-ddTHH:mm:ssZ')
    if ($env:SOURCE_DATE_EPOCH) { $built = [DateTimeOffset]::FromUnixTimeSeconds([long]$env:SOURCE_DATE_EPOCH).UtcDateTime.ToString('yyyy-MM-ddTHH:mm:ssZ') }
    $arguments = @('run','./cmd/release','-out',$stage,'-channel',$Channel,'-commit',$commit,'-date',$built)
    if ($Version) { $arguments += @('-version',$Version) }
    if ($Icon) { $arguments += @('-icon',(Resolve-Path -LiteralPath $Icon).Path) }
    & $goPath @arguments
    if ($LASTEXITCODE -ne 0) { throw 'Product metadata generation failed.' }
    $metadata = Get-Content -LiteralPath (Join-Path $stage 'buildinfo.json') -Raw -Encoding UTF8 | ConvertFrom-Json
    $tool = Get-Content -LiteralPath (Join-Path $stage 'resource-tool.txt') -Raw
    & $goPath run $tool make --in (Join-Path $stage 'winres.json') --out (Join-Path $stage 'brand') --arch amd64
    if ($LASTEXITCODE -ne 0) { throw 'Windows resource generation failed.' }
    [IO.File]::Copy((Join-Path $stage 'brand_windows_amd64.syso'), $resource, $false)
    $ownResource = $true
    $binary = Join-Path $stage $metadata.executable_name
    $linkFlags = '-s -w'
    foreach ($entry in @(@('Version',$metadata.version),@('BuildDate',$built),@('GitCommit',$commit),@('BuildChannel',$Channel))) {
        $linkFlags += ' -X gravityquota/internal/buildinfo.' + $entry[0] + '=' + $entry[1]
    }
    & $goPath build -trimpath -ldflags $linkFlags -o $binary ./cmd/gq
    if ($LASTEXITCODE -ne 0) { throw 'Go build failed.' }
    & $goPath run ./cmd/notices -go $goPath -out (Join-Path $stage 'THIRD_PARTY_NOTICES.md')
    if ($LASTEXITCODE -ne 0) { throw 'Third-party notice generation failed.' }
    Copy-Item -LiteralPath (Join-Path $project 'LICENSE') -Destination $stage
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'install-windows.ps1') -Destination $stage
    & (Join-Path $PSScriptRoot 'validate-windows-artifact.ps1') -Binary $binary -Metadata (Join-Path $stage 'buildinfo.json') -Go $goPath -ResourceTool $tool -ExpectIcon ([bool]$Icon)
    $hash = (Get-FileHash -LiteralPath $binary -Algorithm SHA256).Hash.ToLowerInvariant()
    [IO.File]::WriteAllText((Join-Path $stage ($metadata.executable_name+'.sha256')), $hash+'  '+$metadata.executable_name+"`n", [Text.UTF8Encoding]::new($false))
    $packageName = $metadata.product_name+'-v'+$metadata.version+'-windows-amd64.zip'
    $package = Join-Path $stage $packageName
    $files = @($metadata.executable_name,'install-windows.ps1',($metadata.executable_name+'.sha256'),'buildinfo.json','COPYRIGHT','LICENSE','THIRD_PARTY_NOTICES.md')
    Compress-Archive -LiteralPath ($files | ForEach-Object { Join-Path $stage $_ }) -DestinationPath $package
    $packageHash = (Get-FileHash -LiteralPath $package -Algorithm SHA256).Hash.ToLowerInvariant()
    $sums = $hash+'  '+$metadata.executable_name+"`n"+$packageHash+'  '+$packageName+"`n"
    [IO.File]::WriteAllText((Join-Path $stage 'SHA256SUMS.txt'), $sums, [Text.UTF8Encoding]::new($false))
    if ($ValidateOnly) { Write-Output ('Validated candidate (not published): '+$binary); return }
    $final = Join-Path $dist $metadata.executable_name
    foreach ($name in $files | Where-Object { $_ -ne $metadata.executable_name }) { Copy-Item -LiteralPath (Join-Path $stage $name) -Destination (Join-Path $dist $name) -Force }
    Copy-Item -LiteralPath $package -Destination (Join-Path $dist $packageName) -Force
    Copy-Item -LiteralPath (Join-Path $stage 'SHA256SUMS.txt') -Destination (Join-Path $dist 'SHA256SUMS.txt') -Force
    if (Test-Path -LiteralPath $final) { [IO.File]::Replace($binary,$final,(Join-Path $stage 'previous-gq.exe')) }
    else { [IO.File]::Move($binary,$final) }
    Write-Output $final
    Write-Output ('Package: '+(Join-Path $dist $packageName))
    Write-Output ('SHA-256 (exe): '+$hash)
    Write-Output ('SHA-256 (zip): '+$packageHash)
    Write-Output ('Custom icon: '+$(if ($Icon) {'embedded'} else {'PENDING owner-approved asset'}))
} finally {
    if ($ownResource) { Remove-Item -LiteralPath $resource }
    if ($null -ne $lock) { $lock.Dispose(); Remove-Item -LiteralPath $lockPath }
    Pop-Location
    foreach ($name in $variables) { [Environment]::SetEnvironmentVariable($name, $previous[$name]) }
}
