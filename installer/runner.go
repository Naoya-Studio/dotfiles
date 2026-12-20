package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	repoHTTPS  = "https://github.com/Naoya-Studio/dotfiles.git"
	rawBaseURL = "https://raw.githubusercontent.com/Naoya-Studio/dotfiles/main"
)

type Plan struct {
	Env      EnvInfo
	Preset   string
	Selected []string
	DryRun   bool
}

func (p Plan) EffectiveModes() []string {
	if p.Preset != "custom" {
		return []string{p.Preset}
	}
	return p.Selected
}

func (p Plan) DescribeSteps() []string {
	modes := p.EffectiveModes()
	switch p.Env.OS {
	case "darwin":
		if p.Preset == "full" {
			return []string{"Run script/setup --full (Xcode CLT, Homebrew, gh auth, clone, bootstrap, Brewfile)"}
		}
		if p.Preset == "core" {
			return []string{"Run script/setup --core (Xcode CLT, Homebrew, gh auth, clone, quickstart, Brewfile.core)"}
		}
		args := make([]string, 0, len(modes))
		for _, m := range modes {
			args = append(args, "--"+m)
		}
		return []string{fmt.Sprintf("Run script/setup %s", strings.Join(args, " "))}

	case "windows":
		steps := []string{}
		expanded := expandWindowsModes(p.Preset, p.Selected)
		for _, m := range expanded {
			switch m {
			case "git":
				steps = append(steps, "winget install Git.Git, clone dotfiles to %USERPROFILE%\\dotfiles, link .gitconfig & .gitignore")
			case "github":
				steps = append(steps, "winget install GitHub.cli & run gh auth login")
			case "starship":
				steps = append(steps, "winget install Starship.Starship & link %USERPROFILE%\\.config\\starship.toml")
			case "powershell":
				steps = append(steps, "Add 'Invoke-Expression (&starship init powershell)' to PowerShell $PROFILE")
			case "winget-cli":
				steps = append(steps, "winget install junegunn.fzf, eza-community.eza, BurntSushi.ripgrep.MSVC, JesseDuffield.lazygit")
			}
		}
		return steps

	default:
		steps := []string{"Clone or pull dotfiles to ~/dotfiles"}
		expanded := expandLinuxModes(p.Preset, p.Selected)
		for _, m := range expanded {
			switch m {
			case "git":
				steps = append(steps, "Link ~/.gitconfig and ~/.gitignore")
			case "starship":
				steps = append(steps, "Link ~/.config/starship.toml")
			case "tmux":
				steps = append(steps, "Link ~/.tmux.conf")
			case "zsh":
				steps = append(steps, "Link ~/.zshrc and ~/.zprofile")
			}
		}
		return steps
	}
}

func runPlan(p Plan) error {
	if p.DryRun {
		fmt.Println(infoStyle.Render("\n[dry-run] No changes were made. Planned actions:"))
		for i, step := range p.DescribeSteps() {
			fmt.Printf("  %d. %s\n", i+1, step)
		}
		return nil
	}

	switch p.Env.OS {
	case "darwin":
		return runDarwin(p)
	case "windows":
		return runWindows(p)
	default:
		return runLinux(p)
	}
}

func runDarwin(p Plan) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	modes := p.EffectiveModes()
	args := make([]string, 0, len(modes))
	for _, m := range modes {
		args = append(args, "--"+m)
	}

	localSetup := filepath.Join(home, "dotfiles", "script", "setup")
	var cmd *exec.Cmd
	if _, err := os.Stat(localSetup); err == nil {
		cmdArgs := append([]string{localSetup}, args...)
		cmd = exec.Command("bash", cmdArgs...)
	} else {
		// Fetch script/setup into a temporary file so stdin stays connected to TTY for sudo/read/gh.
		tmpFile, err := os.CreateTemp("", "dot-setup-*.sh")
		if err != nil {
			return err
		}
		tmpPath := tmpFile.Name()
		tmpFile.Close()
		defer os.Remove(tmpPath)

		dl := exec.Command("curl", "-fsSL", rawBaseURL+"/script/setup", "-o", tmpPath)
		dl.Stdout = os.Stdout
		dl.Stderr = os.Stderr
		if err := dl.Run(); err != nil {
			return fmt.Errorf("failed to download script/setup: %w", err)
		}
		cmdArgs := append([]string{tmpPath}, args...)
		cmd = exec.Command("bash", cmdArgs...)
	}

	cmd.Env = append(os.Environ(), "DOT_NO_TUI=1")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func expandWindowsModes(preset string, selected []string) []string {
	switch preset {
	case "core":
		return []string{"git", "github", "starship"}
	case "full":
		return []string{"git", "github", "starship", "powershell", "winget-cli"}
	default:
		return selected
	}
}

func runWindows(p Plan) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dotDir := filepath.Join(home, "dotfiles")
	modes := expandWindowsModes(p.Preset, p.Selected)

	ensureClone := func() error {
		if _, err := os.Stat(dotDir); err == nil {
			return runInteractive("git", "-C", dotDir, "pull")
		}
		return runInteractive("git", "clone", repoHTTPS, dotDir)
	}

	for _, m := range modes {
		fmt.Printf("\n=== %s ===\n", m)
		switch m {
		case "git":
			if err := wingetInstall("Git.Git"); err != nil {
				return err
			}
			if err := ensureClone(); err != nil {
				return err
			}
			if err := linkOrCopy(filepath.Join(dotDir, "git", "gitconfig.symlink"), filepath.Join(home, ".gitconfig")); err != nil {
				return err
			}
			if err := linkOrCopy(filepath.Join(dotDir, "git", "gitignore.symlink"), filepath.Join(home, ".gitignore")); err != nil {
				return err
			}
		case "github":
			if err := wingetInstall("GitHub.cli"); err != nil {
				return err
			}
			if err := runInteractive("gh", "auth", "login"); err != nil {
				return err
			}
		case "starship":
			if err := wingetInstall("Starship.Starship"); err != nil {
				return err
			}
			if err := ensureClone(); err != nil {
				return err
			}
			cfgDir := filepath.Join(home, ".config")
			if err := os.MkdirAll(cfgDir, 0o755); err != nil {
				return err
			}
			if err := linkOrCopy(filepath.Join(dotDir, "starship", "starship.toml"), filepath.Join(cfgDir, "starship.toml")); err != nil {
				return err
			}
		case "powershell":
			psCmd := `$dir = Split-Path -Parent $PROFILE; if (!(Test-Path $dir)) { New-Item -ItemType Directory -Force -Path $dir | Out-Null }; if (!(Test-Path $PROFILE)) { New-Item -ItemType File -Force -Path $PROFILE | Out-Null }; $line = 'Invoke-Expression (&starship init powershell)'; if (!(Select-String -Path $PROFILE -SimpleMatch $line -Quiet)) { Add-Content -Path $PROFILE -Value ([Environment]::NewLine + $line) }`
			shell := "pwsh"
			if _, err := exec.LookPath(shell); err != nil {
				shell = "powershell"
			}
			if err := runInteractive(shell, "-NoProfile", "-Command", psCmd); err != nil {
				return err
			}
		case "winget-cli":
			pkgs := []string{
				"junegunn.fzf",
				"eza-community.eza",
				"BurntSushi.ripgrep.MSVC",
				"JesseDuffield.lazygit",
			}
			for _, id := range pkgs {
				if err := wingetInstall(id); err != nil {
					fmt.Fprintf(os.Stderr, "warning: failed to install %s: %v\n", id, err)
				}
			}
		}
	}
	return nil
}

func wingetInstall(id string) error {
	return runInteractive("winget", "install", "--id", id, "-e", "--source", "winget", "--accept-package-agreements", "--accept-source-agreements")
}

func expandLinuxModes(preset string, selected []string) []string {
	if preset == "core" {
		return []string{"git", "starship", "tmux"}
	}
	return selected
}

func runLinux(p Plan) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dotDir := filepath.Join(home, "dotfiles")
	if _, err := os.Stat(dotDir); err == nil {
		if err := runInteractive("git", "-C", dotDir, "pull"); err != nil {
			return err
		}
	} else {
		if err := runInteractive("git", "clone", repoHTTPS, dotDir); err != nil {
			return err
		}
	}

	for _, m := range expandLinuxModes(p.Preset, p.Selected) {
		fmt.Printf("\n=== %s ===\n", m)
		switch m {
		case "git":
			if err := linkOrCopy(filepath.Join(dotDir, "git", "gitconfig.symlink"), filepath.Join(home, ".gitconfig")); err != nil {
				return err
			}
			if err := linkOrCopy(filepath.Join(dotDir, "git", "gitignore.symlink"), filepath.Join(home, ".gitignore")); err != nil {
				return err
			}
		case "starship":
			cfgDir := filepath.Join(home, ".config")
			if err := os.MkdirAll(cfgDir, 0o755); err != nil {
				return err
			}
			if err := linkOrCopy(filepath.Join(dotDir, "starship", "starship.toml"), filepath.Join(cfgDir, "starship.toml")); err != nil {
				return err
			}
		case "tmux":
			if err := linkOrCopy(filepath.Join(dotDir, "tmux", "tmux.conf.symlink"), filepath.Join(home, ".tmux.conf")); err != nil {
				return err
			}
		case "zsh":
			if err := linkOrCopy(filepath.Join(dotDir, "zsh", "zshrc.symlink"), filepath.Join(home, ".zshrc")); err != nil {
				return err
			}
			if err := linkOrCopy(filepath.Join(dotDir, "zsh", "zprofile.symlink"), filepath.Join(home, ".zprofile")); err != nil {
				return err
			}
		}
	}
	return nil
}

func runInteractive(name string, args ...string) error {
	fmt.Printf("› %s %s\n", name, strings.Join(args, " "))
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func linkOrCopy(src, dst string) error {
	if target, err := os.Readlink(dst); err == nil && target == src {
		fmt.Printf("  already linked: %s -> %s\n", dst, src)
		return nil
	}
	if _, err := os.Lstat(dst); err == nil {
		backup := dst + ".backup"
		fmt.Printf("  backing up %s -> %s\n", dst, backup)
		if err := os.Rename(dst, backup); err != nil {
			return err
		}
	}
	if err := os.Symlink(src, dst); err == nil {
		fmt.Printf("  linked %s -> %s\n", dst, src)
		return nil
	}
	// Fallback to copy (e.g., Windows without Developer Mode / admin privileges)
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	fmt.Printf("  copied %s -> %s (symlink unavailable)\n", src, dst)
	return nil
}
