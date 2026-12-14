package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gastownhall/gascity/internal/config"
)

func TestRigStoreLocationCheck_Name(t *testing.T) {
	c := NewRigStoreLocationCheck("/city", config.Rig{Name: "eunice", Path: "/tmp/x"})
	if got, want := c.Name(), "rig:eunice:store-location"; got != want {
		t.Errorf("Name() = %q, want %q", got, want)
	}
}

// The regression this check exists for: an un-migrated rig keeps its store
// inside the project and the board says nothing about it.
func TestRigStoreLocationCheck_LegacyInProjectStoreWarns(t *testing.T) {
	rigPath := t.TempDir()
	if err := os.MkdirAll(filepath.Join(rigPath, ".beads"), 0o755); err != nil {
		t.Fatalf("mkdir legacy store: %v", err)
	}
	cityPath := t.TempDir()
	c := NewRigStoreLocationCheck(cityPath, config.Rig{Name: "alpha", Path: rigPath})

	r := c.Run(&CheckContext{})

	if r.Status != StatusWarning {
		t.Fatalf("status = %d (%s), want StatusWarning", r.Status, r.Message)
	}
	if !strings.Contains(r.Message, "inside the registered project") {
		t.Errorf("message = %q, want the in-project finding", r.Message)
	}
	if !strings.Contains(r.FixHint, "store_dir") || !strings.Contains(r.FixHint, filepath.Join(cityPath, "rigs", "alpha", ".beads")) {
		t.Errorf("FixHint = %q, want the migration target and store_dir", r.FixHint)
	}
}

// A migrated rig whose store lives in the city and exists is clean.
func TestRigStoreLocationCheck_CityOwnedStoreIsOK(t *testing.T) {
	rigPath := t.TempDir()
	cityPath := t.TempDir()
	storeDir := filepath.Join(cityPath, "rigs", "alpha", ".beads")
	if err := os.MkdirAll(storeDir, 0o755); err != nil {
		t.Fatalf("mkdir city store: %v", err)
	}
	c := NewRigStoreLocationCheck(cityPath, config.Rig{Name: "alpha", Path: rigPath, StoreDir: storeDir})

	r := c.Run(&CheckContext{})

	if r.Status != StatusOK {
		t.Fatalf("status = %d (%s), want StatusOK", r.Status, r.Message)
	}
	if !strings.Contains(r.Message, "outside the project") {
		t.Errorf("message = %q, want the outside-project observation", r.Message)
	}
}

// The city store is live but the legacy in-project directory was never
// removed: the migration is incomplete and must be reported.
func TestRigStoreLocationCheck_LegacyResidueAfterMigrationWarns(t *testing.T) {
	rigPath := t.TempDir()
	if err := os.MkdirAll(filepath.Join(rigPath, ".beads"), 0o755); err != nil {
		t.Fatalf("mkdir legacy store: %v", err)
	}
	cityPath := t.TempDir()
	storeDir := filepath.Join(cityPath, "rigs", "alpha", ".beads")
	if err := os.MkdirAll(storeDir, 0o755); err != nil {
		t.Fatalf("mkdir city store: %v", err)
	}
	c := NewRigStoreLocationCheck(cityPath, config.Rig{Name: "alpha", Path: rigPath, StoreDir: storeDir})

	r := c.Run(&CheckContext{})

	if r.Status != StatusWarning {
		t.Fatalf("status = %d (%s), want StatusWarning", r.Status, r.Message)
	}
	if !strings.Contains(strings.Join(append([]string{r.Message}, r.Details...), "\n"), "legacy") {
		t.Errorf("result = %q %v, want the legacy residue finding", r.Message, r.Details)
	}
}

// A declared store_dir that does not exist is a broken declaration, not a
// clean location.
func TestRigStoreLocationCheck_MissingDeclaredStoreWarns(t *testing.T) {
	rigPath := t.TempDir()
	cityPath := t.TempDir()
	storeDir := filepath.Join(cityPath, "rigs", "alpha", ".beads")
	c := NewRigStoreLocationCheck(cityPath, config.Rig{Name: "alpha", Path: rigPath, StoreDir: storeDir})

	r := c.Run(&CheckContext{})

	if r.Status != StatusWarning {
		t.Fatalf("status = %d (%s), want StatusWarning", r.Status, r.Message)
	}
	if !strings.Contains(strings.Join(append([]string{r.Message}, r.Details...), "\n"), "does not exist") {
		t.Errorf("result = %q %v, want the missing-store finding", r.Message, r.Details)
	}
}

// A rig without a filesystem path has no store location to judge.
func TestRigStoreLocationCheck_NoRigPathIsOK(t *testing.T) {
	c := NewRigStoreLocationCheck(t.TempDir(), config.Rig{Name: "alpha"})
	if r := c.Run(&CheckContext{}); r.Status != StatusOK {
		t.Fatalf("status = %d (%s), want StatusOK", r.Status, r.Message)
	}
}
