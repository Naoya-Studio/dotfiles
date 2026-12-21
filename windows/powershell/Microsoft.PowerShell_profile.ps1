# PowerShell 7 profile (managed via dotfiles)
if (Get-Command starship -ErrorAction SilentlyContinue) {
    Invoke-Expression (&starship init powershell)
}

# WinGet silent upgrade helper
function wup {
    winget upgrade @args --silent --disable-interactivity --accept-package-agreements --accept-source-agreements
}

# Scoop + WinGet update helper
function upall {
    scoop update
    scoop update *
    scoop cleanup *
    wup --all
}
