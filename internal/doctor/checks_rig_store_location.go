package doctor

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gastownhall/gascity/internal/config"
	"github.com/gastownhall/gascity/internal/pathutil"
)

// RigStoreLocationCheck reports where a rig's bead store actually lives
// relative to the registered project.
//
// The target design gives the store to the city: <city>/rigs/<rig>/.beads
// holds config.yaml, the identity/metadata files and the Dolt state, declared
// by Rig.store_dir. A store inside the project (the legacy <rig>/.beads
// default of Rig.EffectiveStoreDir) is a migration leftover, and a .beads/
// directory left on disk in the project is residue the migration removes
// only after the city store is proven.
//
// Observation only and advisory: Rig.store_dir is optional by design, so an
// un-migrated rig keeps working and this check reports the location plus the
// migration hint instead of failing the board.
type RigStoreLocationCheck struct {
	cityPath string
	rig      config.Rig
}

// NewRigStoreLocationCheck creates the per-rig store-location check.
func NewRigStoreLocationCheck(cityPath string, rig config.Rig) *RigStoreLocationCheck {
	return &RigStoreLocationCheck{cityPath: cityPath, rig: rig}
}

// Name returns the check identifier.
func (c *RigStoreLocationCheck) Name() string { return "rig:" + c.rig.Name + ":store-location" }

// CanFix returns false: moving a live bead store is a migration, not a
// doctor repair, and must never run behind an operator's back.
func (c *RigStoreLocationCheck) CanFix() bool { return false }

// Fix is a no-op.
func (c *RigStoreLocationCheck) Fix(_ *CheckContext) error { return nil }

// Run classifies the rig's effective store location and looks for a legacy
// in-project store on disk.
func (c *RigStoreLocationCheck) Run(_ *CheckContext) *CheckResult {
	r := &CheckResult{Name: c.Name(), Severity: SeverityAdvisory}

	rigRoot := c.rig.Path
	if rigRoot == "" {
		r.Status = StatusOK
		r.Message = fmt.Sprintf("rig %q has no filesystem path; store location not applicable", c.rig.Name)
		return r
	}
	if !filepath.IsAbs(rigRoot) {
		rigRoot = filepath.Join(c.cityPath, rigRoot)
	}

	storeDir := c.rig.EffectiveStoreDir()
	if storeDir == "" {
		r.Status = StatusWarning
		r.Message = fmt.Sprintf("rig %q has no resolvable bead store directory", c.rig.Name)
		r.FixHint = "register the rig with a path or set store_dir in city.toml"
		return r
	}
	if !filepath.IsAbs(storeDir) {
		storeDir = filepath.Join(c.cityPath, storeDir)
	}

	target := filepath.Join(c.cityPath, "rigs", c.rig.Name, ".beads")
	migrateHint := fmt.Sprintf("migrate the store to %s and set store_dir in city.toml (see the env-first rig store runbook)", target)
	legacyDir := filepath.Join(rigRoot, ".beads")

	var findings []string
	if pathutil.PathWithin(rigRoot, storeDir) {
		findings = append(findings,
			fmt.Sprintf("bead store %s lives inside the registered project", storeDir))
	}
	// The in-project default is already reported above; only add the on-disk
	// observation when the legacy directory is not the resolved store.
	if !pathutil.SamePath(legacyDir, storeDir) {
		if fi, err := os.Stat(legacyDir); err == nil && fi.IsDir() {
			findings = append(findings,
				fmt.Sprintf("legacy %s still exists in the project (store now resolves to %s)", legacyDir, storeDir))
		}
	}
	if _, err := os.Stat(storeDir); err != nil {
		if os.IsNotExist(err) {
			findings = append(findings,
				fmt.Sprintf("resolved store %s does not exist", storeDir))
		} else {
			findings = append(findings,
				fmt.Sprintf("resolved store %s is unreadable: %v", storeDir, err))
		}
	}

	if len(findings) == 0 {
		r.Status = StatusOK
		r.Message = fmt.Sprintf("rig %q store at %s (outside the project)", c.rig.Name, storeDir)
		return r
	}
	r.Status = StatusWarning
	r.Message = findings[0]
	r.Details = findings[1:]
	r.FixHint = migrateHint
	return r
}
