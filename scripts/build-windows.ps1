param([string]$Go = 'go')

$ErrorActionPreference = 'Stop'
$project = Split-Path -Parent $PSScriptRoot
$dist = Join-Path $project 'dist'
[void][IO.Directory]::CreateDirectory($dist)
$binary = Join-Path $dist 'gq.exe'
$variables = 'GOOS', 'GOARCH', 'CGO_ENABLED'
$previous = @{}
foreach ($name in $variables) { $previous[$name] = [Environment]::GetEnvironmentVariable($name) }
Push-Location -LiteralPath $project
try {
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    & $Go build -trimpath -ldflags '-s -w' -o $binary ./cmd/gq
    if ($LASTEXITCODE -ne 0) { throw "go build exited with $LASTEXITCODE" }
    Write-Output $binary
} finally {
    Pop-Location
    foreach ($name in $variables) { [Environment]::SetEnvironmentVariable($name, $previous[$name]) }
}
