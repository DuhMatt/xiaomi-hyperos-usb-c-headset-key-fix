param([string]$GoExe = 'go')

$ErrorActionPreference = 'Stop'
$moduleDir = Join-Path $PSScriptRoot 'module'
$buildDir = Join-Path $PSScriptRoot '.build'
$distDir = Join-Path $PSScriptRoot 'dist'
$versionLine = Get-Content (Join-Path $moduleDir 'module.prop') | Where-Object { $_ -match '^version=v[0-9]+\.[0-9]+\.[0-9]+$' }
if (-not $versionLine) { throw 'module.prop must declare a version such as v1.0.0' }
$version = $versionLine.Substring('version='.Length)
New-Item -ItemType Directory -Force -Path $buildDir, $distDir | Out-Null
$binary = Join-Path $buildDir ([IO.Path]::GetRandomFileName())
$temporaryZip = Join-Path $distDir ([IO.Path]::GetRandomFileName())
$outputZip = Join-Path $distDir "Xiaomi-HyperOS-USB-C-Headset-Key-Fix-$version.zip"

$goEnvironment = @{ GOOS = 'linux'; GOARCH = 'arm64'; CGO_ENABLED = '0' }
$previousEnvironment = @{}
try {
    foreach ($name in $goEnvironment.Keys) {
        $previousEnvironment[$name] = [Environment]::GetEnvironmentVariable($name)
        [Environment]::SetEnvironmentVariable($name, $goEnvironment[$name])
    }
    & $GoExe build -trimpath -ldflags '-s -w -buildid=' -o $binary (Join-Path $PSScriptRoot 'keyfix.go')
    if ($LASTEXITCODE -ne 0) { throw 'Go build failed' }

    $archive = [IO.Compression.ZipFile]::Open($temporaryZip, [IO.Compression.ZipArchiveMode]::Create)
    try {
        $moduleFiles = @(
            'module.prop', 'customize.sh', 'service.sh', 'skip_mount',
            'META-INF/com/google/android/update-binary', 'META-INF/com/google/android/updater-script'
        )
        foreach ($entry in $moduleFiles) {
            [IO.Compression.ZipFileExtensions]::CreateEntryFromFile($archive, (Join-Path $moduleDir $entry), $entry) | Out-Null
        }
        [IO.Compression.ZipFileExtensions]::CreateEntryFromFile($archive, $binary, 'keyfix') | Out-Null
    } finally {
        $archive.Dispose()
    }
    Move-Item -LiteralPath $temporaryZip -Destination $outputZip -Force
    Get-Item -LiteralPath $outputZip
} finally {
    foreach ($name in $previousEnvironment.Keys) {
        [Environment]::SetEnvironmentVariable($name, $previousEnvironment[$name])
    }
    foreach ($scratchFile in @($binary, $temporaryZip)) {
        if (Test-Path -LiteralPath $scratchFile) { Remove-Item -LiteralPath $scratchFile }
    }
}
