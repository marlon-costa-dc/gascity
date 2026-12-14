package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/gastownhall/gascity/internal/config"
	"github.com/gastownhall/gascity/internal/materialize"
)

// TestSkillInstallDirsPerProviderGlobal is the issue #3643 regression
// guard, updated for the global-sink contract: in a fresh install the pack
// skill must be installed into the directory each provider's CLI actually
// reads for the user, and never into a city or rig checkout.
//
// It drives the real production path (InjectImplicitAgents → stage-1
// materialization) rather than hand-authored [[agent]] entries, because the
// implicit per-provider agents are what a default `gc init` city relies on.
//
// The global directory each provider reads (verified against vendor docs,
// 2026-12, see materialize.GlobalSink):
//
//	claude   → $CLAUDE_CONFIG_DIR/skills or ~/.claude/skills
//	codex    → ~/.agents/skills
//	gemini   → ~/.gemini/skills
//	opencode → $XDG_CONFIG_HOME/opencode/skills or ~/.config/opencode/skills
//	mimocode → $XDG_CONFIG_HOME/mimocode/skills or ~/.config/mimocode/skills
//	pi       → $PI_CODING_AGENT_DIR/skills or ~/.pi/agent/skills
func TestSkillInstallDirsPerProviderGlobal(t *testing.T) {
	clearGCEnv(t)
	home := isolateSkillGlobalDir(t)
	cityPath := t.TempDir()

	// The pack ships a shared "mayor" skill (as the gascity pack does).
	writeSkillSource(t, filepath.Join(cityPath, "skills", "mayor"))

	// A rig under the city tree.
	subdirRig := filepath.Join(cityPath, "rigs", "inside")
	if err := os.MkdirAll(subdirRig, 0o755); err != nil {
		t.Fatal(err)
	}
	// A rig out of the city tree: a sibling temp dir not under cityPath.
	outOfTreeRig := filepath.Join(t.TempDir(), "temp-rig")
	if err := os.MkdirAll(outOfTreeRig, 0o755); err != nil {
		t.Fatal(err)
	}

	providers := map[string]config.ProviderSpec{}
	for _, name := range materialize.SupportedVendors() {
		providers[name] = config.ProviderSpec{}
	}

	cfg := &config.City{
		PackSkillsDir: filepath.Join(cityPath, "skills"),
		Session:       config.SessionConfig{Provider: "tmux"},
		Providers:     providers,
		Rigs: []config.Rig{
			{Name: "inside", Path: subdirRig},
			{Name: "temp-rig", Path: outOfTreeRig},
		},
	}

	// Fresh-install production path: implicit per-provider agents at city
	// scope and at each rig scope.
	config.InjectImplicitAgents(cfg)
	config.ApplyAgentDefaults(cfg)

	var stderr bytes.Buffer
	if err := runStage1SkillMaterialization(cityPath, cfg, &stderr); err != nil {
		t.Fatalf("runStage1SkillMaterialization: %v", err)
	}

	wantSource := filepath.Join(cityPath, "skills", "mayor")
	for _, provider := range materialize.SupportedVendors() {
		sink, ok := materialize.GlobalSink(provider)
		if !ok {
			t.Fatalf("GlobalSink(%q) not found", provider)
		}
		link := filepath.Join(sink, "mayor")
		info, err := os.Lstat(link)
		if err != nil {
			t.Errorf("%s: skill not installed where the CLI reads it: %v (want symlink at %s)", provider, err, link)
			continue
		}
		if info.Mode()&os.ModeSymlink == 0 {
			t.Errorf("%s: %s is not a symlink", provider, link)
			continue
		}
		// The provider CLI follows the symlink target, so a dangling
		// or mis-targeted link delivers zero skills even though the
		// link exists. Assert it resolves to the shared mayor source.
		tgt, err := os.Readlink(link)
		if err != nil {
			t.Errorf("%s: readlink %s: %v", provider, link, err)
			continue
		}
		if tgt != wantSource {
			t.Errorf("%s: symlink target = %q, want %q", provider, tgt, wantSource)
		}
	}

	// No provider sink may appear inside any checkout.
	for _, root := range []string{cityPath, subdirRig, outOfTreeRig} {
		for _, vendor := range materialize.SupportedVendors() {
			projectDir, ok := materialize.VendorSink(vendor)
			if !ok {
				continue
			}
			if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(projectDir), "mayor")); !os.IsNotExist(err) {
				t.Errorf("gc-owned skill written into checkout %s for %s (lstat err=%v)", root, vendor, err)
			}
		}
	}

	if stderr.Len() > 0 {
		t.Logf("stderr:\n%s", stderr.String())
	}
	if home == "" {
		t.Fatal("isolated HOME is empty")
	}
}
