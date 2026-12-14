param(
    [string]$Binary = '',
    [switch]$Uninstall
)

$ErrorActionPreference = 'Stop'
$installDir = Join-Path $env:LOCALAPPDATA 'Programs\GravityQuota'
$exe = Join-Path $installDir 'gq.exe'
$marker = Join-Path $installDir 'install-path.json'

function Test-InstallPath([string]$Entry) {
    $expanded = [Environment]::ExpandEnvironmentVariables($Entry.Trim().Trim('"'))
    return $expanded.TrimEnd('\', '/') -ieq $installDir.TrimEnd('\', '/')
}

function Update-Path([string]$Value, [bool]$Add) {
    $entries = if ($Value) { $Value.Split(';') }
    if ($Add) {
        if (@($entries | Where-Object { Test-InstallPath $_ }).Count) { return $Value }
        return (@($entries | Where-Object { $null -ne $_ }) + $installDir) -join ';'
    }
    return ($entries | Where-Object { -not (Test-InstallPath $_) }) -join ';'
}

function Set-UserPath([AllowNull()][string]$Value, [bool]$Defined) {
    if ($Defined) {
        $registry.SetValue('Path', $Value, $pathKind)
    } else {
        $registry.DeleteValue('Path', $false)
    }
}

function Notify-PathChange {
    if (-not ('GravityQuota.EnvironmentChange' -as [type])) {
        Add-Type -Namespace GravityQuota -Name EnvironmentChange -MemberDefinition @'
[System.Runtime.InteropServices.DllImport("user32.dll", CharSet = System.Runtime.InteropServices.CharSet.Unicode)]
public static extern System.IntPtr SendMessageTimeout(System.IntPtr window, uint message, System.IntPtr wParam,
    string lParam, uint flags, uint timeout, out System.IntPtr result);
'@
    }
    $result = [IntPtr]::Zero
    [void][GravityQuota.EnvironmentChange]::SendMessageTimeout([IntPtr]0xffff, 0x1a, [IntPtr]::Zero, 'Environment', 2, 500, [ref]$result)
}

$registry = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey('Environment')
try {
    $userPath = $registry.GetValue('Path', $null, [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
    $pathDefined = $null -ne $userPath
    $pathKind = if ($pathDefined) { $registry.GetValueKind('Path') } else { [Microsoft.Win32.RegistryValueKind]::ExpandString }
    if ($pathKind -notin @([Microsoft.Win32.RegistryValueKind]::String, [Microsoft.Win32.RegistryValueKind]::ExpandString)) {
        throw 'The current user PATH has an unsupported registry type.'
    }

    $installed = Test-Path -LiteralPath $marker -PathType Leaf
    if ($installed) {
        $record = ConvertFrom-Json -InputObject ([IO.File]::ReadAllText($marker))
        if ($record.path_added -isnot [bool] -or $record.path_was_defined -isnot [bool]) {
            throw 'The GravityQuota install record is invalid.'
        }
    }

    if ($Uninstall) {
        if (-not $installed) {
            Write-Output 'No managed GravityQuota installation was found.'
            return
        }
        if (Test-Path -LiteralPath $exe) { Remove-Item -LiteralPath $exe }
        if ($record.path_added) {
            $updated = Update-Path $userPath $false
            Set-UserPath $updated ($record.path_was_defined -or $updated -ne '')
            $env:Path = Update-Path $env:Path $false
            Notify-PathChange
        }
        Remove-Item -LiteralPath $marker
        if (@(Get-ChildItem -LiteralPath $installDir -Force).Count -eq 0) { [IO.Directory]::Delete($installDir) }
        Write-Output 'GravityQuota uninstalled. Profile data retained.'
        return
    }

    if (-not $Binary) {
        $sibling = Join-Path $PSScriptRoot 'gq.exe'
        if (Test-Path -LiteralPath $sibling -PathType Leaf) {
            $Binary = $sibling
        } else {
            $Binary = Join-Path $PSScriptRoot '..\dist\gq.exe'
        }
    }
    $source = (Resolve-Path -LiteralPath $Binary).ProviderPath
    if (-not (Test-Path -LiteralPath $source -PathType Leaf)) { throw 'Supply a built gq.exe with -Binary.' }
    [void][IO.Directory]::CreateDirectory($installDir)
    if (-not $installed) {
        if (Test-Path -LiteralPath $exe) { throw 'An unmanaged gq.exe already exists in the install directory.' }
        $record = [ordered]@{
            path_added = ((Update-Path $userPath $true) -cne $userPath)
            path_was_defined = $pathDefined
        }
        [IO.File]::WriteAllText($marker, (ConvertTo-Json -InputObject $record -Compress))
    }
    if ($source -ine $exe) {
        $temporary = Join-Path $installDir ('.gq-' + [guid]::NewGuid().ToString('N') + '.exe')
        try {
            [IO.File]::Copy($source, $temporary)
            if (Test-Path -LiteralPath $exe) {
                [IO.File]::Replace($temporary, $exe, [NullString]::Value)
            } else {
                [IO.File]::Move($temporary, $exe)
            }
        } finally {
            if (Test-Path -LiteralPath $temporary) { Remove-Item -LiteralPath $temporary }
        }
    }
    $updated = Update-Path $userPath $true
    if ($updated -cne $userPath) {
        Set-UserPath $updated $true
        Notify-PathChange
    }
    $env:Path = Update-Path $env:Path $true
    Write-Output "Installed GravityQuota at $exe"
} finally {
    $registry.Dispose()
}
