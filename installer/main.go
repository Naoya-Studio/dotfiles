package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

var version = "dev"

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 2)

	metaStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A6ADC8"))

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7D56F4")).
			Padding(1, 2).
			MarginTop(1).
			MarginBottom(1)

	infoStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#89B4FA"))

	successStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#A6E3A1"))

	warnStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F9E2AF"))
)

func main() {
	dryRun := flag.Bool("dry-run", false, "Preview selected installation plan without making changes")
	overrideOS := flag.String("os", "", "Override detected OS for testing (darwin, windows, linux)")
	showVersion := flag.Bool("version", false, "Print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("dot-setup %s\n", version)
		return
	}

	env := detectEnv(*overrideOS)

	fmt.Println()
	fmt.Println(titleStyle.Render(" Naoya's Dotfiles Setup "))
	meta := fmt.Sprintf("  OS: %s  •  Version: %s", env.Label(), version)
	if *dryRun {
		meta += "  •  DRY-RUN"
	}
	fmt.Println(metaStyle.Render(meta))
	fmt.Println()

	// Step 1: Preset selection
	presets := presetsFor(env)
	presetOpts := make([]huh.Option[string], 0, len(presets))
	for _, p := range presets {
		label := fmt.Sprintf("%-20s  %s", p.Name, p.Description)
		presetOpts = append(presetOpts, huh.NewOption(label, p.ID))
	}

	preset := presets[0].ID
	step1 := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("How would you like to set up this machine?").
				Description("Use ↑/↓ arrows and Enter to select.").
				Options(presetOpts...).
				Value(&preset),
		),
	).WithTheme(huh.ThemeCatppuccin())

	if err := step1.Run(); err != nil {
		handleFormErr(err)
		return
	}

	// Step 2: Custom component multi-select
	var selected []string
	if preset == "custom" {
		comps := componentsFor(env)
		compOpts := make([]huh.Option[string], 0, len(comps))
		for _, c := range comps {
			label := fmt.Sprintf("%-20s  %s", c.Name, c.Description)
			opt := huh.NewOption(label, c.ID)
			if c.DefaultOn {
				opt = opt.Selected(true)
			}
			compOpts = append(compOpts, opt)
		}

		step2 := huh.NewForm(
			huh.NewGroup(
				huh.NewMultiSelect[string]().
					Title("Select components to install").
					Description("Use ↑/↓ to move, Space to toggle, Enter to continue.").
					Options(compOpts...).
					Validate(func(vals []string) error {
						if len(vals) == 0 {
							return errors.New("select at least one component")
						}
						return nil
					}).
					Value(&selected),
			),
		).WithTheme(huh.ThemeCatppuccin())

		if err := step2.Run(); err != nil {
			handleFormErr(err)
			return
		}
	}

	plan := Plan{
		Env:      env,
		Preset:   preset,
		Selected: selected,
		DryRun:   *dryRun,
	}

	// Step 3: Summary & confirmation
	var b strings.Builder
	b.WriteString(infoStyle.Render("Installation Summary"))
	b.WriteString("\n\n")
	b.WriteString(fmt.Sprintf("Target OS : %s\n", env.Label()))
	b.WriteString(fmt.Sprintf("Mode      : %s\n", componentName(env, preset)))
	if preset == "custom" {
		names := make([]string, 0, len(selected))
		for _, id := range selected {
			names = append(names, componentName(env, id))
		}
		b.WriteString(fmt.Sprintf("Items     : %s\n", strings.Join(names, ", ")))
	}
	b.WriteString("\nPlanned steps:\n")
	for i, s := range plan.DescribeSteps() {
		b.WriteString(fmt.Sprintf("  %d. %s\n", i+1, s))
	}
	fmt.Println(boxStyle.Render(strings.TrimRight(b.String(), "\n")))

	confirmed := true
	confirmTitle := "Proceed with installation?"
	affirmative := "Install"
	if *dryRun {
		confirmTitle = "Run dry-run preview?"
		affirmative = "Preview"
	}
	step3 := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(confirmTitle).
				Affirmative(affirmative).
				Negative("Cancel").
				Value(&confirmed),
		),
	).WithTheme(huh.ThemeCatppuccin())

	if err := step3.Run(); err != nil {
		handleFormErr(err)
		return
	}
	if !confirmed {
		fmt.Println(warnStyle.Render("Cancelled."))
		return
	}

	if err := runPlan(plan); err != nil {
		fmt.Fprintf(os.Stderr, "\nSetup failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println(successStyle.Render("✔ Setup complete!"))
}

func handleFormErr(err error) {
	if errors.Is(err, huh.ErrUserAborted) {
		fmt.Println(warnStyle.Render("\nCancelled."))
		os.Exit(0)
	}
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
}
