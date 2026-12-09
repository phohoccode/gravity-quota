param(
    [Parameter(Mandatory=$true)][string]$Binary,
    [Parameter(Mandatory=$true)][string]$Metadata,
    [Parameter(Mandatory=$true)][string]$Go,
    [Parameter(Mandatory=$true)][string]$ResourceTool,
    [bool]$ExpectIcon = $false
)
$ErrorActionPreference = 'Stop'
$pe = [IO.File]::ReadAllBytes((Resolve-Path -LiteralPath $Binary).Path)
if ($pe.Length -lt 64) { throw 'Truncated executable.' }
$peOffset = [BitConverter]::ToInt32($pe,60)
if ($peOffset -lt 0 -or $peOffset+94 -gt $pe.Length) { throw 'Invalid PE header offset.' }
if ([BitConverter]::ToUInt32($pe,$peOffset) -ne 0x4550 -or [BitConverter]::ToUInt16($pe,$peOffset+4) -ne 0x8664 -or [BitConverter]::ToUInt16($pe,$peOffset+24) -ne 0x20b) { throw 'Expected a Windows amd64 PE32+ executable.' }
if ([BitConverter]::ToUInt16($pe,$peOffset+24+68) -ne 3) { throw 'The executable must retain the Windows console subsystem.' }
$expected = Get-Content -LiteralPath $Metadata -Raw -Encoding UTF8 | ConvertFrom-Json
$actualJson = & $Binary version --json
if ($LASTEXITCODE -ne 0) { throw 'Version JSON command failed.' }
$actual = $actualJson | ConvertFrom-Json
foreach ($property in $expected.PSObject.Properties) {
    if ($actual.($property.Name) -cne $property.Value) { throw ('CLI metadata mismatch: '+$property.Name) }
}
$legacy = & $Binary version
if ($LASTEXITCODE -ne 0 -or $legacy -cne ('gq '+$expected.version)) { throw 'Legacy version output changed.' }
$flag = & $Binary --version
if ($LASTEXITCODE -ne 0 -or $flag -cne ('gq version '+$expected.version)) { throw 'Cobra --version output changed.' }
$details = (Get-Item -LiteralPath $Binary).VersionInfo
$fields = @{
    FileDescription = $expected.product_name+' - Antigravity Quota Monitor'
    ProductName = $expected.product_name
    CompanyName = $expected.publisher
    FileVersion = $expected.version
    ProductVersion = $expected.version
    LegalCopyright = $expected.copyright.Replace('Copyright ','').TrimEnd('.')
    OriginalFilename = $expected.executable_name
    InternalName = $expected.product_name
}
foreach ($key in $fields.Keys) {
    if ($details.$key -cne $fields[$key]) { throw ('PE VERSIONINFO mismatch: '+$key) }
}
$parts = ($expected.version -split '[-+]')[0].Split('.')
if ($details.FileMajorPart -ne [int]$parts[0] -or $details.FileMinorPart -ne [int]$parts[1] -or $details.FileBuildPart -ne [int]$parts[2] -or $details.FilePrivatePart -ne 0) { throw 'PE numeric version mismatch.' }
if ($details.ProductMajorPart -ne [int]$parts[0] -or $details.ProductMinorPart -ne [int]$parts[1] -or $details.ProductBuildPart -ne [int]$parts[2] -or $details.ProductPrivatePart -ne 0) { throw 'PE numeric product version mismatch.' }
$preRelease = ($expected.version.Split('+')[0]).Contains('-')
if ($details.IsPreRelease -ne $preRelease) { throw 'PE prerelease flag mismatch.' }
$extract = Join-Path (Split-Path -Parent $Metadata) 'extracted-resources'
& $Go run $ResourceTool extract --dir $extract $Binary
if ($LASTEXITCODE -ne 0) { throw 'Could not inspect PE resources.' }
$resources = Get-Content -LiteralPath (Join-Path $extract 'winres.json') -Raw -Encoding UTF8 | ConvertFrom-Json
if (-not $resources.RT_VERSION) { throw 'Missing version resource.' }
if ($resources.RT_MANIFEST) { throw 'Branding build must not introduce a new execution manifest.' }
if ($ExpectIcon) {
    $icon = $resources.RT_GROUP_ICON.APP.'0000'
    if (-not $icon) { throw 'Missing expected icon group.' }
    & $Go run ./cmd/release -validate-icon (Join-Path $extract $icon)
    if ($LASTEXITCODE -ne 0) { throw 'Embedded icon validation failed.' }
} elseif ($resources.RT_GROUP_ICON) { throw 'An unapproved icon was embedded.' }
$signature = Get-AuthenticodeSignature -LiteralPath $Binary
Write-Output ('Validated PE/CLI metadata; Authenticode status: '+$signature.Status)
