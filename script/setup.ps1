# Windows bootstrap launcher for Naoya's dotfiles TUI installer (dot-setup)
# Usage:
#   irm https://raw.githubusercontent.com/Naoya-Studio/dotfiles/main/script/setup.ps1 | iex

$ErrorActionPreference = 'Stop'

$arch = switch ($env:PROCESSOR_ARCHITECTURE) {
    'ARM64' { 'arm64' }
    default { 'amd64' }
}

$url = "https://github.com/Naoya-Studio/dotfiles/releases/download/installer-latest/dot-setup_windows_${arch}.exe"
$tmp = Join-Path $env:TEMP ("dot-setup-" + [guid]::NewGuid().ToString("N") + ".exe")

Write-Host "Downloading dotfiles installer ($arch)..." -ForegroundColor Cyan
try {
    Invoke-WebRequest -Uri $url -OutFile $tmp -UseBasicParsing
    & $tmp @args
} finally {
    if (Test-Path $tmp) {
        Remove-Item -Force $tmp -ErrorAction SilentlyContinue
    }
}
