package main

import (
	"strings"
	"testing"
)

func TestCatalogAndPlans(t *testing.T) {
	for _, goos := range []string{"darwin", "windows", "linux"} {
		env := detectEnv(goos)
		if env.OS != goos {
			t.Fatalf("expected OS %s, got %s", goos, env.OS)
		}
		presets := presetsFor(env)
		if len(presets) < 2 {
			t.Fatalf("expected presets for %s", goos)
		}
		comps := componentsFor(env)
		if len(comps) == 0 {
			t.Fatalf("expected components for %s", goos)
		}

		// Test custom plan
		selected := []string{comps[0].ID}
		p := Plan{Env: env, Preset: "custom", Selected: selected, DryRun: true}
		steps := p.DescribeSteps()
		if len(steps) == 0 {
			t.Fatalf("expected planned steps for %s custom", goos)
		}
		if goos == "darwin" && !strings.Contains(steps[0], "--"+comps[0].ID) {
			t.Fatalf("expected darwin step to include --%s, got %q", comps[0].ID, steps[0])
		}
	}
}
