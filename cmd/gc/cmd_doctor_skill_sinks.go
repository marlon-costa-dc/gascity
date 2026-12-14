package main

import (
	"github.com/gastownhall/gascity/internal/config"
	"github.com/gastownhall/gascity/internal/materialize"
)

// doctorSkillStaticSinks resolves the config-derived skill sink
// directories the dangling-sink doctor check scans: each provider's
// user-global skills directory (materialize.GlobalSink), mirroring the
// stage-1 materializer's targeting (skill_supervisor.go) so the check
// sees exactly the directories the materializer writes. Sinks are
// deduplicated because every agent of one provider shares one directory.
func doctorSkillStaticSinks(cfg *config.City) []string {
	var sinks []string
	seen := make(map[string]struct{})
	for i := range cfg.Agents {
		agent := &cfg.Agents[i]
		provider := effectiveAgentProviderFamily(agent, cfg.Workspace.Provider, cfg.Providers)
		sink, ok := materialize.GlobalSink(provider)
		if !ok {
			continue
		}
		if _, dup := seen[sink]; dup {
			continue
		}
		seen[sink] = struct{}{}
		sinks = append(sinks, sink)
	}
	return sinks
}

// doctorLiveSessionSinks returns a lazy enumerator for the dangling-sink
// doctor check: each live (non-closed) session's provider-global skill sink.
// Sessions no longer materialize into their WorkDir, so the sink is
// provider-only, deduplicated across sessions. Laziness keeps the session
// store out of doctor check construction; a store failure yields no live
// sinks rather than failing the whole check (the static sinks still scan).
func doctorLiveSessionSinks(cityPath string, cfg *config.City) func() []string {
	return func() []string {
		infos, err := doctorLiveSessionInfos(cityPath, cfg)
		if err != nil {
			return nil
		}
		var sinks []string
		seen := make(map[string]struct{})
		for _, info := range infos {
			sink, ok := materialize.GlobalSink(info.Provider)
			if !ok {
				continue
			}
			if _, dup := seen[sink]; dup {
				continue
			}
			seen[sink] = struct{}{}
			sinks = append(sinks, sink)
		}
		return sinks
	}
}
