$ErrorActionPreference = "Stop"

$repository = "ygorPaulo074/layer-oriented-architecture"
$releaseBase = "https://github.com/$repository/releases"
$version = $env:VERSION

if ([string]::IsNullOrWhiteSpace($version)) {
    # Each system has its own releases, tagged <os>-v<version>.
    $releases = Invoke-RestMethod -Uri "https://api.github.com/repos/$repository/releases?per_page=100" -Headers @{ "User-Agent" = "arch-lod-installer" }
    $latest = $releases | Where-Object { $_.tag_name -match '^windows-v\d+\.\d+\.\d+$' -and -not $_.prerelease } |
        Sort-Object { [version]$_.tag_name.Substring(9) } | Select-Object -Last 1
    if ($null -eq $latest) {
        throw "No release for Windows was found on GitHub."
    }
    $version = $latest.tag_name.Substring(8)
}
if ($version -notmatch '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$') {
    throw "VERSION must be a semantic release tag such as v1.2.3."
}

$architecture = $env:PROCESSOR_ARCHITEW6432
if ([string]::IsNullOrWhiteSpace($architecture)) {
    $architecture = $env:PROCESSOR_ARCHITECTURE
}
switch ($architecture.ToUpperInvariant()) {
    "AMD64" { $goarch = "amd64" }
    "ARM64" { $goarch = "arm64" }
    default { throw "Unsupported architecture: $architecture" }
}

$asset = "arch-lod_$($version.Substring(1))_windows_$goarch.zip"
$localAppData = $env:LOCALAPPDATA
if ([string]::IsNullOrWhiteSpace($localAppData)) {
    throw "LOCALAPPDATA is not set; cannot choose a user-local install directory."
}
$temporaryDirectory = Join-Path ([System.IO.Path]::GetTempPath()) ("arch-lod-" + [guid]::NewGuid().ToString("N"))
$archivePath = Join-Path $temporaryDirectory $asset
$checksumsPath = Join-Path $temporaryDirectory "checksums.txt"

try {
    New-Item -ItemType Directory -Path $temporaryDirectory | Out-Null
    foreach ($download in @(
        @{ Uri = "$releaseBase/download/windows-$version/$asset"; Path = $archivePath },
        @{ Uri = "$releaseBase/download/windows-$version/checksums.txt"; Path = $checksumsPath }
    )) {
        Invoke-WebRequest -UseBasicParsing -Uri $download.Uri -OutFile $download.Path
    }

    $escapedAsset = [regex]::Escape($asset)
    $checksumLine = Get-Content -LiteralPath $checksumsPath | Where-Object {
        $_ -match "^\s*([0-9a-fA-F]{64})\s+\*?$escapedAsset$"
    } | Select-Object -First 1
    if ($null -eq $checksumLine -or $checksumLine -notmatch "^\s*([0-9a-fA-F]{64})") {
        throw "No valid SHA-256 checksum found for $asset."
    }
    $expected = $Matches[1].ToLowerInvariant()

    $sha256 = [System.Security.Cryptography.SHA256]::Create()
    $stream = [System.IO.File]::OpenRead($archivePath)
    try {
        $actual = [BitConverter]::ToString($sha256.ComputeHash($stream)).Replace("-", "").ToLowerInvariant()
    }
    finally {
        $stream.Dispose()
        $sha256.Dispose()
    }
    if ($actual -ne $expected) {
        throw "SHA-256 checksum verification failed for $asset."
    }

    $source = Join-Path $temporaryDirectory "arch-lod.exe"
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $zip = [System.IO.Compression.ZipFile]::OpenRead($archivePath)
    try {
        $entry = $zip.GetEntry("arch-lod.exe")
        if ($null -eq $entry) {
            throw "The release archive does not contain arch-lod.exe."
        }
        $sourceStream = $entry.Open()
        $destinationStream = [System.IO.File]::Create($source)
        try {
            $sourceStream.CopyTo($destinationStream)
        }
        finally {
            $destinationStream.Dispose()
            $sourceStream.Dispose()
        }
    }
    finally {
        $zip.Dispose()
    }
    if (-not (Test-Path -LiteralPath $source -PathType Leaf)) {
        throw "The release archive does not contain arch-lod.exe."
    }

    $installDirectory = Join-Path $localAppData "arch-lod\bin"
    New-Item -ItemType Directory -Force -Path $installDirectory | Out-Null
    Copy-Item -LiteralPath $source -Destination (Join-Path $installDirectory "arch-lod.exe") -Force

    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $pathEntries = @($userPath -split ";" | Where-Object { -not [string]::IsNullOrWhiteSpace($_) })
    if (-not ($pathEntries | Where-Object { $_.TrimEnd("\") -ieq $installDirectory.TrimEnd("\") })) {
        $newUserPath = (@($pathEntries) + $installDirectory) -join ";"
        [Environment]::SetEnvironmentVariable("Path", $newUserPath, "User")
    }
    if (-not (($env:Path -split ";" | Where-Object { $_.TrimEnd("\") -ieq $installDirectory.TrimEnd("\") }))) {
        $env:Path = (@($env:Path -split ";" | Where-Object { $_ }) + $installDirectory) -join ";"
    }

    Write-Output "Installed arch-lod $version to $installDirectory."
    Write-Output "Open a new terminal to use arch-lod from PATH."
}
finally {
    if (Test-Path -LiteralPath $temporaryDirectory) {
        Remove-Item -LiteralPath $temporaryDirectory -Recurse -Force
    }
}
