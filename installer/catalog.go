package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

type Component struct {
	ID          string
	Name        string
	Description string
	DefaultOn   bool
}

type Preset struct {
	ID          string
	Name        string
	Description string
}

type EnvInfo struct {
	OS   string // darwin, windows, linux
	Arch string // arm64, amd64
	WSL  bool
}

func detectEnv(overrideOS string) EnvInfo {
	goos := runtime.GOOS
	if overrideOS != "" {
		goos = strings.ToLower(strings.TrimSpace(overrideOS))
	}
	wsl := false
	if goos == "linux" {
		if data, err := os.ReadFile("/proc/version"); err == nil {
			if strings.Contains(strings.ToLower(string(data)), "microsoft") {
				wsl = true
			}
		}
	}
	return EnvInfo{
		OS:   goos,
		Arch: runtime.GOARCH,
		WSL:  wsl,
	}
}

func (e EnvInfo) Label() string {
	switch e.OS {
	case "darwin":
		return fmt.Sprintf("macOS (%s)", e.Arch)
	case "windows":
		return fmt.Sprintf("Windows (%s)", e.Arch)
	case "linux":
		if e.WSL {
			return fmt.Sprintf("Linux / WSL2 (%s)", e.Arch)
		}
		return fmt.Sprintf("Linux (%s)", e.Arch)
	default:
		return fmt.Sprintf("%s (%s)", e.OS, e.Arch)
	}
}

func presetsFor(env EnvInfo) []Preset {
	switch env.OS {
	case "darwin":
		return []Preset{
			{
				ID:          "full",
				Name:        "Full setup",
				Description: "Xcode CLT, Homebrew, full Brewfile, symlinks, all app installers & macOS defaults",
			},
			{
				ID:          "core",
				Name:        "Core setup (fast)",
				Description: "Brewfile.core (gh, starship, tmux, alfred, zsh plugins), symlinks & Touch ID",
			},
			{
				ID:          "custom",
				Name:        "Custom selection",
				Description: "Pick individual components with checkboxes",
			},
		}
	case "windows":
		return []Preset{
			{
				ID:          "core",
				Name:        "Core setup",
				Description: "Git, GitHub CLI, Starship, dotfiles clone & shared configs (.gitconfig, starship.toml)",
			},
			{
				ID:          "full",
				Name:        "Full setup",
				Description: "Core setup + recommended CLI tools via WinGet + PowerShell Starship profile",
			},
			{
				ID:          "custom",
				Name:        "Custom selection",
				Description: "Pick individual components with checkboxes",
			},
		}
	default:
		return []Preset{
			{
				ID:          "core",
				Name:        "Core setup (Linux / WSL2)",
				Description: "Clone dotfiles and link shared configs (git, starship, tmux, zsh)",
			},
			{
				ID:          "custom",
				Name:        "Custom selection",
				Description: "Pick individual components with checkboxes",
			},
		}
	}
}

func componentsFor(env EnvInfo) []Component {
	switch env.OS {
	case "darwin":
		return []Component{
			{ID: "homebrew", Name: "Homebrew", Description: "Install Homebrew and add brew shellenv to ~/.zprofile", DefaultOn: true},
			{ID: "git", Name: "Git", Description: "Configure global Git user.name & user.email", DefaultOn: true},
			{ID: "github", Name: "GitHub CLI (gh)", Description: "Install gh and run gh auth login", DefaultOn: true},
			{ID: "ghostty", Name: "Ghostty", Description: "Install Ghostty terminal & link config", DefaultOn: false},
			{ID: "alfred", Name: "Alfred", Description: "Link Alfred prefs & disable Spotlight Cmd+Space", DefaultOn: false},
			{ID: "starship", Name: "Starship", Description: "Link ~/.config/starship.toml prompt config", DefaultOn: true},
			{ID: "tmux", Name: "Tmux + Touch ID", Description: "Install tmux, pam-reattach & enable Touch ID in tmux", DefaultOn: false},
			{ID: "macos", Name: "macOS Defaults", Description: "Fast key repeat, Finder prefs & Touch ID for sudo", DefaultOn: true},
		}
	case "windows":
		return []Component{
			{ID: "git", Name: "Git + Dotfiles", Description: "Install Git via WinGet, clone dotfiles & link .gitconfig/.gitignore", DefaultOn: true},
			{ID: "github", Name: "GitHub CLI (gh)", Description: "Install gh via WinGet and authenticate", DefaultOn: true},
			{ID: "starship", Name: "Starship", Description: "Install Starship via WinGet & copy/link starship.toml", DefaultOn: true},
			{ID: "powershell", Name: "PowerShell Profile", Description: "Enable Starship prompt in PowerShell profile", DefaultOn: true},
			{ID: "winget-cli", Name: "CLI Tools (WinGet)", Description: "Install fzf, eza, ripgrep, lazygit via WinGet", DefaultOn: false},
		}
	default:
		return []Component{
			{ID: "git", Name: "Git configs", Description: "Clone dotfiles & link ~/.gitconfig and ~/.gitignore", DefaultOn: true},
			{ID: "starship", Name: "Starship config", Description: "Link ~/.config/starship.toml", DefaultOn: true},
			{ID: "tmux", Name: "Tmux config", Description: "Link ~/.tmux.conf", DefaultOn: true},
			{ID: "zsh", Name: "Zsh configs", Description: "Link ~/.zshrc and ~/.zprofile", DefaultOn: false},
		}
	}
}

func componentName(env EnvInfo, id string) string {
	for _, c := range componentsFor(env) {
		if c.ID == id {
			return c.Name
		}
	}
	for _, p := range presetsFor(env) {
		if p.ID == id {
			return p.Name
		}
	}
	return id
}
