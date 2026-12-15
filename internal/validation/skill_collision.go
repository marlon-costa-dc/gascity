// Package validation hosts startup-time validators that guard against
// configurations the Gas City runtime cannot safely materialize. The
// validators are pure: they take a parsed *config.City and return
// diagnostic structs, never touching I/O.
package validation

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gastownhall/gascity/internal/config"
	"github.com/gastownhall/gascity/internal/materialize"
)

// SkillCollision describes an agent-local skill name provided by two or
// more agents whose skills materialize into the same provider-global sink.
type SkillCollision struct {
	// SinkDir is the provider-global skills directory the colliding
	// agents materialize into (materialize.GlobalSink).
	SinkDir string
	// Vendor names one provider contributing to the collision — the
	// one belonging to the first agent in AgentNames.
	Vendor string
	// SkillName is the colliding agent-local skill name.
	SkillName string
	// AgentNames lists, in sorted order, every agent providing the
	// same agent-local skill name into this sink.
	AgentNames []string
}

// ValidateSkillCollisions groups agents by their resolved provider-global
// sink, builds the multi-map agent-local-skill-name → [agent-names], and
// returns one SkillCollision entry per name with more than one agent.
// Returns nil when there are no collisions. The sink comes from
// materialize.GlobalSink, so this gate stays in step with what the
// materializer actually writes.
//
// Scope no longer separates agents: every agent of a provider writes the
// same user-global directory. Providers with distinct sinks do not
// collide. Agents whose provider resolves to no sink contribute nothing,
// and neither do agents with no SkillsDir or an empty one.
//
// Collisions are returned sorted by (SinkDir, Vendor, SkillName) so tests
// and user-facing output are stable.
func ValidateSkillCollisions(cfg *config.City) []SkillCollision {
	if cfg == nil || len(cfg.Agents) == 0 {
		return nil
	}

	// buckets: sink → skillName → agent name → that agent's provider
	// (kept so the collision can name a concrete provider).
	buckets := make(map[string]map[string]map[string]string)

	for i := range cfg.Agents {
		a := &cfg.Agents[i]

		// Agent provider falls back to workspace provider when not
		// set per-agent — matches the effective-provider resolution
		// used throughout the binary. Without this fallback,
		// workspace-level "provider = claude" configs with
		// non-overriding agents would bypass collision detection.
		// TrimSpace mirrors cmd/gc/skill_integration.go's
		// effectiveAgentProvider so whitespace-only overrides don't
		// bypass either the materializer or this gate.
		vendor := strings.TrimSpace(a.Provider)
		if vendor == "" {
			vendor = cfg.Workspace.Provider
		}
		if family := config.BuiltinFamily(vendor, cfg.Providers); family != "" {
			vendor = family
		}
		sink, ok := materialize.GlobalSink(vendor)
		if !ok {
			continue
		}

		names := listAgentLocalSkills(a.SkillsDir)
		if len(names) == 0 {
			continue
		}

		bucket := buckets[sink]
		if bucket == nil {
			bucket = make(map[string]map[string]string)
			buckets[sink] = bucket
		}
		for _, name := range names {
			agents := bucket[name]
			if agents == nil {
				agents = make(map[string]string)
				bucket[name] = agents
			}
			agents[a.QualifiedName()] = vendor
		}
	}

	var collisions []SkillCollision
	for sink, bucket := range buckets {
		for skillName, agents := range bucket {
			if len(agents) < 2 {
				continue
			}
			names := make([]string, 0, len(agents))
			for n := range agents {
				names = append(names, n)
			}
			sort.Strings(names)
			collisions = append(collisions, SkillCollision{
				SinkDir: sink,
				// Deterministic: the provider of the first agent
				// in sorted order.
				Vendor:     agents[names[0]],
				SkillName:  skillName,
				AgentNames: names,
			})
		}
	}

	sort.Slice(collisions, func(i, j int) bool {
		if collisions[i].SinkDir != collisions[j].SinkDir {
			return collisions[i].SinkDir < collisions[j].SinkDir
		}
		if collisions[i].Vendor != collisions[j].Vendor {
			return collisions[i].Vendor < collisions[j].Vendor
		}
		return collisions[i].SkillName < collisions[j].SkillName
	})
	return collisions
}

// listAgentLocalSkills returns the sorted list of skill names under the
// agent's local skills directory. A subdirectory counts as a skill if
// it contains a SKILL.md file (case-sensitive — matches the vendor
// convention and every existing caller).
func listAgentLocalSkills(dir string) []string {
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, e.Name(), "SKILL.md")); err != nil {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names
}
