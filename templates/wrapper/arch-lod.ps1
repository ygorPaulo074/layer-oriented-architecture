# arch-lod wrapper for Windows. Same order as the sh script: repository copy
# (vendor), cache and download. ASCII only: PowerShell 5.1 reads the file in the
# system code page.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$project = $PSScriptRoot

function Get-Sha256($path) {
    $sha256 = [System.Security.Cryptography.SHA256]::Create()
    $stream = [System.IO.File]::OpenRead($path)
    try {
        return [BitConverter]::ToString($sha256.ComputeHash($stream)).Replace('-', '').ToLowerInvariant()
    }
    finally {
        $stream.Dispose()
        $sha256.Dispose()
    }
}

$blueprint = Get-Content -Raw (Join-Path $project 'blueprint.json')
if ($blueprint -notmatch '"tool_version"\s*:\s*"(\d+\.\d+\.\d+)"') {
    [Console]::Error.WriteLine('arch-lod: tool_version not found in blueprint.json')
    exit 1
}
$version = $Matches[1]
$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
$asset = "arch-lod-windows-$arch.exe"

$binary = Join-Path $project ".arch-lod\bin\$version\$asset"
if (-not (Test-Path $binary)) {
    $cacheRoot = if ($env:ARCH_LOD_HOME) { $env:ARCH_LOD_HOME } else { Join-Path $env:LOCALAPPDATA 'arch-lod' }
    $cache = Join-Path $cacheRoot $version
    $binary = Join-Path $cache $asset
    if (-not (Test-Path $binary)) {
        $base = if ($env:ARCH_LOD_DOWNLOAD_BASE) { $env:ARCH_LOD_DOWNLOAD_BASE } else { 'https://github.com/ygorPaulo074/layer-oriented-architecture/releases/download' }
        $base = "$base/windows-v$version"
        New-Item -ItemType Directory -Force $cache | Out-Null
        $temp = "$binary.download"
        [Console]::Error.WriteLine("arch-lod: downloading version $version")
        $archive = "arch-lod_${version}_windows_$arch.zip"
        $archivePath = "$temp.zip"
        $modern = $false
        try {
            Invoke-WebRequest -UseBasicParsing "$base/$archive" -OutFile $archivePath
            $modern = $true
        }
        catch {
            if (Test-Path $archivePath) { Remove-Item $archivePath }
        }

        if ($modern) {
            Invoke-WebRequest -UseBasicParsing "$base/checksums.txt" -OutFile "$temp.sums"
            $escapedArchive = [regex]::Escape($archive)
            $line = Get-Content "$temp.sums" | Where-Object { $_ -match "^\s*([0-9a-fA-F]{64})\s+\*?$escapedArchive$" } | Select-Object -First 1
            if ($null -eq $line -or $line -notmatch "^\s*([0-9a-fA-F]{64})") {
                [Console]::Error.WriteLine('arch-lod: checksum missing')
                exit 1
            }
            $want = $Matches[1].ToLowerInvariant()
            $got = Get-Sha256 $archivePath
            Remove-Item "$temp.sums"
            if ($want -ne $got) {
                Remove-Item $archivePath
                [Console]::Error.WriteLine('arch-lod: checksum mismatch')
                exit 1
            }
            $extract = "$temp.extract"
            New-Item -ItemType Directory -Force $extract | Out-Null
            Add-Type -AssemblyName System.IO.Compression.FileSystem
            $zip = [System.IO.Compression.ZipFile]::OpenRead($archivePath)
            try {
                $entry = $zip.GetEntry("arch-lod.exe")
                if ($null -eq $entry) { throw "arch-lod.exe missing from release archive" }
                $source = $entry.Open()
                $destination = [System.IO.File]::Create((Join-Path $extract "arch-lod.exe"))
                try { $source.CopyTo($destination) }
                finally { $destination.Dispose(); $source.Dispose() }
            }
            finally { $zip.Dispose() }
            Move-Item -Force (Join-Path $extract "arch-lod.exe") $binary
            Remove-Item $archivePath, $extract -Recurse -Force
        }
        else {
            Invoke-WebRequest -UseBasicParsing "$base/$asset" -OutFile $temp
            Invoke-WebRequest -UseBasicParsing "$base/SHA256SUMS" -OutFile "$temp.sums"
            $want = Get-Content "$temp.sums" | Where-Object { ($_ -split '\s+')[1] -in @($asset, "*$asset") } | ForEach-Object { ($_ -split '\s+')[0] }
            $got = Get-Sha256 $temp
            Remove-Item "$temp.sums"
            if (-not $want -or $want -ne $got) {
                Remove-Item $temp
                [Console]::Error.WriteLine('arch-lod: checksum mismatch')
                exit 1
            }
            Move-Item -Force $temp $binary
        }
    }
}
& $binary @args
exit $LASTEXITCODE
