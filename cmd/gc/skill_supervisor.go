package main

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/gastownhall/gascity/internal/config"
	"github.com/gastownhall/gascity/internal/doctor"
	"github.com/gastownhall/gascity/internal/materialize"
	"github.com/gastownhall/gascity/internal/validation"
)

// runStage1SkillMaterialization performs stage-1 skill materialization
// for every eligible agent in cfg. Stage 1 materializes into each
// provider's user-global skills directory (materialize.GlobalSink),
// never into a city or rig checkout. Stage 2 (a PreStart invocation of
// `gc internal materialize-skills`) reconciles the same global sinks.
//
// Stage-1 runs in the gc controller process on the host filesystem,
// so eligibility is "can the agent read from this host?" — broader than
// the stage-2 "runtime executes host-side PreStart" gate. tmux and
// subprocess are both eligible (both read files from the host). k8s and
// acp are not (k8s pods don't share the host dirs; acp runs in-process).
// Hybrid is per-session-routed; conservatively ineligible until v0.15.2.
//
// Catalog load happens once per scope per call and feeds every
// agent's materialization in this tick. Per-agent errors
// (LoadAgentCatalog, MaterializeAgent) are logged to stderr and do
// not abort the pass — the supervisor should continue reconciling
// every other agent. Shared-catalog load failures are also logged and
// then downgraded to an empty shared desired set, while preserving
// owned-root cleanup so stale gc-managed symlinks can still be pruned.
func runStage1SkillMaterialization(cityPath string, cfg *config.City, stderr io.Writer) error {
	if cfg == nil {
		return nil
	}
	skipPass := stage1SkillSkipLog.beginPass(cityPath)
	defer skipPass.finish()

	for _, req := range stage1SkillRequests(cityPath, cfg, stderr) {
		res, merr := materialize.Run(req.Request)
		if merr != nil {
			skipPass.markIncomplete(req.Agent)
			fmt.Fprintf(stderr, "gc: stage-1 materialize-skills for agent %q at %s: %v\n", //nolint:errcheck // best-effort stderr
				req.Agent, req.Request.SinkDir, merr)
			continue
		}
		for _, s := range res.Skipped {
			// A skip is the standing outcome for user content at a sink
			// path; report it once per episode, not on every pass
			// (skill_skip_log.go).
			msg := fmt.Sprintf("gc: agent %q skipped skill %q at %s — %s", req.Agent, s.Name, s.Path, s.Reason)
			if skipPass.shouldReport(req.Agent, s.Path, msg) {
				fmt.Fprintln(stderr, msg) //nolint:errcheck // best-effort stderr
			}
		}
		for _, w := range res.Warnings {
			fmt.Fprintf(stderr, "gc: agent %q stage-1 materialize warning: %s\n", //nolint:errcheck // best-effort stderr
				req.Agent, w)
		}
	}
	return nil
}

// stage1SkillRequest is one sink's stage-1 skill materialization pass.
// Agent names every agent whose catalog feeds the pass, joined for logs.
type stage1SkillRequest struct {
	Agent   string
	Request materialize.Request
}

// skillSinkOwner is the stable ownership identity recorded in a global
// sink's manifest. The city is the unit that configures skills, so two
// cities sharing one provider-global sink never manage each other's
// links.
func skillSinkOwner(cityPath string) string {
	return canonicaliseFilePath(cityPath, cityPath)
}

// stage1SkillRequests builds the stage-1 skill pass for the city: one
// request per provider-global sink, merging every eligible agent that
// writes there. Both the real pass and the dry-run plan run exactly these
// requests.
func stage1SkillRequests(cityPath string, cfg *config.City, stderr io.Writer) []stage1SkillRequest {
	return skillSinkRequests(cityPath, cfg, stderr, canStage1Materialize, nil, "", true)
}

// skillSinkRequests builds one materialization pass per provider-global
// sink, merging the desired sets and owned roots of every eligible agent
// that writes there. Grouping is required now that sinks are global: two
// agents of the same provider share one directory, so a per-agent pass
// would delete the previous agent's agent-local links (same owner, name
// absent from the later pass's desired set). A name collision between
// agents is rejected earlier by the skill-collision validator; if one
// slips through, the first agent in config order wins.
//
// snapshot, when non-nil, replaces the shared catalog for snapshotRig
// (stage 2's controller-provided catalog); every other rig loads live.
// Catalog load errors are logged and degrade as
// runStage1SkillMaterialization documents.
func skillSinkRequests(
	cityPath string,
	cfg *config.City,
	stderr io.Writer,
	eligible func(materializationRuntime, *config.Agent) bool,
	snapshot *materialize.CityCatalog,
	snapshotRig string,
	useFallbackCache bool,
) []stage1SkillRequest {
	catalogs := make(map[string]materialize.CityCatalog)
	logCatalogError := func(rigName string, err error) {
		if stderr == nil {
			return
		}
		if rigName == "" {
			fmt.Fprintf(stderr, "gc: materialize-skills: load shared skill catalog for city scope: %v\n", err) //nolint:errcheck // best-effort stderr
		} else {
			fmt.Fprintf(stderr, "gc: materialize-skills: load shared skill catalog for rig %q: %v\n", rigName, err) //nolint:errcheck // best-effort stderr
		}
	}
	loadCatalog := func(rigName string) materialize.CityCatalog {
		if cat, ok := catalogs[rigName]; ok {
			return cat
		}
		if snapshot != nil && rigName == snapshotRig {
			cat := cloneCityCatalog(*snapshot)
			catalogs[rigName] = cat
			return cat
		}
		if !useFallbackCache {
			// Stage 2 is a one-shot process in production: it has no
			// last-good cache to preserve, and pruning stale links after
			// a catalog failure is its documented behavior.
			cat, err := loadSharedSkillCatalog(cfg, rigName)
			if err != nil {
				logCatalogError(rigName, err)
				cat.Entries = nil
				cat.Shadowed = nil
			}
			catalogs[rigName] = cat
			return cat
		}
		result := loadSharedSkillCatalogWithFallback(cityPath, cfg, rigName)
		cat := result.Catalog
		if result.Err != nil {
			logCatalogError(rigName, result.Err)
			if result.Mode == sharedCatalogLoadDirect {
				cat.Entries = nil
				cat.Shadowed = nil
			}
			catalogs[rigName] = cat
			return cat
		}
		catalogs[rigName] = cat
		return cat
	}

	// Groups are keyed by sink; order preserves first-appearance order so
	// logs and dry-run plans stay deterministic.
	type sinkGroup struct {
		agents []string
		byName map[string]materialize.SkillEntry
		owned  []string
	}
	groups := make(map[string]*sinkGroup)
	var order []string

	rt := cityMaterializationRuntime(cfg, cityPath)
	for i := range cfg.Agents {
		agent := &cfg.Agents[i]
		if !eligible(rt, agent) {
			continue
		}
		provider := effectiveAgentProviderFamily(agent, cfg.Workspace.Provider, cfg.Providers)
		sinkDir, ok := materialize.GlobalSink(provider)
		if !ok {
			continue
		}

		agentCat, lerr := materialize.LoadAgentCatalog(agent.SkillsDir)
		if lerr != nil {
			fmt.Fprintf(stderr, "gc: materialize-skills for agent %q: LoadAgentCatalog %q: %v\n", //nolint:errcheck // best-effort stderr
				agent.QualifiedName(), agent.SkillsDir, lerr)
			// Continue with empty agent catalog rather than skipping the
			// whole materialization — the shared catalog still delivers.
			agentCat = materialize.AgentCatalog{}
		}

		rigName := agentRigScopeName(agent, cfg.Rigs)
		cityCat := loadCatalog(rigName)
		desired := materialize.EffectiveSet(cityCat, agentCat)

		owned := append([]string{}, cityCat.OwnedRoots...)
		if agentCat.OwnedRoot != "" {
			owned = append(owned, agentCat.OwnedRoot)
		}

		g := groups[sinkDir]
		if g == nil {
			g = &sinkGroup{byName: make(map[string]materialize.SkillEntry)}
			groups[sinkDir] = g
			order = append(order, sinkDir)
		}
		g.agents = append(g.agents, agent.QualifiedName())
		for _, e := range desired {
			if _, dup := g.byName[e.Name]; !dup {
				g.byName[e.Name] = e
			}
		}
		g.owned = append(g.owned, owned...)
	}

	reqs := make([]stage1SkillRequest, 0, len(order))
	for _, sinkDir := range order {
		g := groups[sinkDir]
		desired := make([]materialize.SkillEntry, 0, len(g.byName))
		for _, e := range g.byName {
			desired = append(desired, e)
		}
		sort.Slice(desired, func(i, j int) bool { return desired[i].Name < desired[j].Name })
		if len(desired) == 0 && len(g.owned) == 0 {
			continue
		}
		reqs = append(reqs, stage1SkillRequest{
			Agent: strings.Join(g.agents, ", "),
			Request: materialize.Request{
				SinkDir:          sinkDir,
				Owner:            skillSinkOwner(cityPath),
				Desired:          desired,
				OwnedRoots:       g.owned,
				LegacyNames:      materialize.LegacyStubNames(),
				LegacyOwnedRoots: materialize.LegacyOwnedRootsFor(cityPath),
			},
		})
	}
	return reqs
}

// checkSkillCollisions runs the skill-collision validator before
// materialization. Two agents sharing the same provider-global sink
// cannot both provide an agent-local skill under the same name
// — one of them would overwrite the other's symlink with a different
// target. Returns a formatted error suitable for direct display to
// the operator; nil when there are no collisions.
//
// `gc start` uses this as a hard gate (returning an error fails
// start). The supervisor tick runs it on every reconcile and fails
// the tick's materialize step on violation, leaving previously-
// materialized skills in place.
//
// cityPath is used to rewrite the "<city>" sentinel in the formatted
// error to the operator-visible city root.
func checkSkillCollisions(cfg *config.City, cityPath string) error {
	if cfg == nil {
		return nil
	}
	collisions := validation.ValidateSkillCollisions(cfg)
	if len(collisions) == 0 {
		return nil
	}
	return fmt.Errorf("%s", doctor.FormatSkillCollisions(collisions, cityPath))
}
