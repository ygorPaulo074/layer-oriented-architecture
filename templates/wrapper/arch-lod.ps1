# Wrapper do arch-lod para Windows. Mesma ordem do script sh: copia do
# repositorio (vendor), cache e download. Sem acentos: o PowerShell 5.1 le o
# arquivo na pagina de codigo do sistema.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$project = $PSScriptRoot

$blueprint = Get-Content -Raw (Join-Path $project 'blueprint.json')
if ($blueprint -notmatch '"tool_version"\s*:\s*"(\d+\.\d+\.\d+)"') {
    [Console]::Error.WriteLine('arch-lod: tool_version nao encontrada em blueprint.json')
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
        $base = "$base/v$version"
        New-Item -ItemType Directory -Force $cache | Out-Null
        $temp = "$binary.download"
        [Console]::Error.WriteLine("arch-lod: baixando a versao $version")
        Invoke-WebRequest -UseBasicParsing "$base/$asset" -OutFile $temp
        Invoke-WebRequest -UseBasicParsing "$base/SHA256SUMS" -OutFile "$temp.sums"
        $want = Get-Content "$temp.sums" | Where-Object { ($_ -split '\s+')[1] -in @($asset, "*$asset") } | ForEach-Object { ($_ -split '\s+')[0] }
        $got = (Get-FileHash -Algorithm SHA256 $temp).Hash
        Remove-Item "$temp.sums"
        if (-not $want -or $want -ne $got) {
            Remove-Item $temp
            [Console]::Error.WriteLine('arch-lod: soma de verificacao nao confere')
            exit 1
        }
        Move-Item -Force $temp $binary
    }
}
& $binary @args
exit $LASTEXITCODE
