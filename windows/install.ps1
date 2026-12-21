<#
.SYNOPSIS
    Apply Windows dotfiles (PowerShell, WezTerm, Starship, Windows Terminal, WSL2, Scoop).
.DESCRIPTION
    Creates symlinks (with copy fallback when symlinks are unavailable) and backs up existing files.
    Personal credentials (git user.name/email, tokens, local paths) are intentionally not modified unless requested.
.EXAMPLE
    .\windows\install.ps1 -DryRun
    .\windows\install.ps1 -IncludeAll
    .\windows\install.ps1 -IncludeScoop
#>
[CmdletBinding()]
param(
    [switch]$IncludeScoop,
    [switch]$IncludeTerminal,
    [switch]$IncludeWSL,
    [switch]$IncludeAI,
    [switch]$IncludeAll,
    [switch]$DryRun
)

$ErrorActionPreference = 'Stop'

if ($IncludeAll) {
    $IncludeScoop = $true
    $IncludeTerminal = $true
    $IncludeWSL = $true
    $IncludeAI = $true
}

$dotfilesRoot = Split-Path -Parent $PSScriptRoot

function Install-Dotfile {
    param(
        [Parameter(Mandatory)][string]$Source,
        [Parameter(Mandatory)][string]$Destination
    )

    if (-not (Test-Path $Source)) {
        Write-Warning "Source not found, skipping: $Source"
        return
    }

    if ($DryRun) {
        Write-Host "[dry-run] Link/copy $Source -> $Destination" -ForegroundColor DarkGray
        return
    }

    $destDir = Split-Path -Parent $Destination
    if ($destDir -and -not (Test-Path $destDir)) {
        New-Item -ItemType Directory -Force -Path $destDir | Out-Null
    }

    if (Test-Path $Destination) {
        $item = Get-Item -Force $Destination
        if ($item.LinkType -eq 'SymbolicLink' -and $item.Target -eq $Source) {
            Write-Host "  already linked: $Destination" -ForegroundColor DarkGray
            return
        }
        $backup = "$Destination.backup"
        Write-Host "  backing up $Destination -> $backup" -ForegroundColor Yellow
        Move-Item -Force -Path $Destination -Destination $backup
    }

    try {
        New-Item -ItemType SymbolicLink -Path $Destination -Target $Source -ErrorAction Stop | Out-Null
        Write-Host "  linked: $Destination -> $Source" -ForegroundColor Green
    } catch {
        Copy-Item -Force -Path $Source -Destination $Destination
        Write-Host "  copied: $Destination (symlink unavailable; enable Developer Mode to symlink)" -ForegroundColor Cyan
    }
}

Write-Host "`n=== Windows Dotfiles Setup ===" -ForegroundColor Cyan
Write-Host "Repo root: $dotfilesRoot"

# Core configs
Install-Dotfile -Source (Join-Path $dotfilesRoot 'starship\starship.toml') `
                -Destination (Join-Path $HOME '.config\starship.toml')

Install-Dotfile -Source (Join-Path $dotfilesRoot 'windows\wezterm\wezterm.lua') `
                -Destination (Join-Path $HOME '.config\wezterm\wezterm.lua')

Install-Dotfile -Source (Join-Path $dotfilesRoot 'windows\powershell\Microsoft.PowerShell_profile.ps1') `
                -Destination $PROFILE

# Optional: Windows Terminal
if ($IncludeTerminal) {
    $wtSettings = Join-Path $env:LOCALAPPDATA 'Packages\Microsoft.WindowsTerminal_8wekyb3d8bbwe\LocalState\settings.json'
    if (Test-Path (Split-Path -Parent $wtSettings)) {
        Install-Dotfile -Source (Join-Path $dotfilesRoot 'windows\terminal\settings.json') `
                        -Destination $wtSettings
    } else {
        Write-Warning "Windows Terminal LocalState directory not found, skipping."
    }
}

# Optional: WSL2 config
if ($IncludeWSL) {
    Install-Dotfile -Source (Join-Path $dotfilesRoot 'windows\wsl\.wslconfig') `
                    -Destination (Join-Path $HOME '.wslconfig')
}

# Optional: AI agent rules & AGENTS.md
if ($IncludeAI) {
    Install-Dotfile -Source (Join-Path $dotfilesRoot 'ai\AGENTS.md') `
                    -Destination (Join-Path $HOME '.codex\AGENTS.md')
    Install-Dotfile -Source (Join-Path $dotfilesRoot 'ai\AGENTS.md') `
                    -Destination (Join-Path $HOME '.config\opencode\AGENTS.md')
    Install-Dotfile -Source (Join-Path $dotfilesRoot 'ai\gemini\GEMINI.md') `
                    -Destination (Join-Path $HOME '.gemini\GEMINI.md')
    Install-Dotfile -Source (Join-Path $dotfilesRoot 'ai\gemini\rules\fastsh.md') `
                    -Destination (Join-Path $HOME '.gemini\config\rules\fastsh.md')
    Install-Dotfile -Source (Join-Path $dotfilesRoot 'ai\claude\rules\fastsh.md') `
                    -Destination (Join-Path $HOME '.claude\rules\fastsh.md')
}

# Optional: Scoop packages
if ($IncludeScoop) {
    $scoopfile = Join-Path $dotfilesRoot 'windows\scoop\scoopfile.json'
    if ($DryRun) {
        Write-Host "[dry-run] scoop import $scoopfile" -ForegroundColor DarkGray
    } elseif (Get-Command scoop -ErrorAction SilentlyContinue) {
        Write-Host "`n=== Importing Scoop packages ===" -ForegroundColor Cyan
        scoop import $scoopfile
    } else {
        Write-Warning "Scoop is not installed. See https://scoop.sh to install it, then re-run with -IncludeScoop."
    }
}

Write-Host "`nDone!" -ForegroundColor Green
