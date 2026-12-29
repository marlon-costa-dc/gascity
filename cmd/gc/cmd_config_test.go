package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/gastownhall/gascity/internal/citylayout"
	"github.com/gastownhall/gascity/internal/supervisor"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

func TestConfigInspectionDoesNotFetchLegacyPack(t *testing.T) {
	clearGCEnv(t)
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("GC_CITY_PATH", dir)
	t.Setenv("GC_HOME", t.TempDir())
	source := strconv.Quote("file://" + filepath.ToSlash(filepath.Join(dir, "absent-pack")))
	writeCityToml(t, dir, "[workspace]\nname = \"demo\"\n\n[packs.unused]\nsource = "+source+"\n\n[[agent]]\nname = \"viewer\"\n")

	for _, args := range [][]string{
		{"config", "show", "--validate", "--json"},
		{"config", "explain"},
	} {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 0 {
			t.Fatalf("run(%v) = %d, stderr=%q stdout=%q", args, code, stderr.String(), stdout.String())
		}
		if _, err := os.Stat(filepath.Join(dir, citylayout.CachePacksRoot)); !os.IsNotExist(err) {
			t.Fatalf("run(%v) changed the legacy pack cache: %v", args, err)
		}
	}
}

func TestConfigInspectionRejectsMissingReferencedPack(t *testing.T) {
	for _, scope := range []string{"city", "rig"} {
		t.Run(scope, func(t *testing.T) {
			clearGCEnv(t)
			dir := t.TempDir()
			t.Chdir(dir)
			t.Setenv("GC_CITY_PATH", dir)
			supervisorHome := filepath.Join(t.TempDir(), "supervisor")
			t.Setenv("GC_HOME", supervisorHome)
			source := strconv.Quote("file://" + filepath.ToSlash(filepath.Join(dir, "absent-pack")))
			manifest := "[workspace]\nname = \"demo\"\n"
			if scope == "rig" {
				manifest += "\n[[rigs]]\nname = \"worker\"\npath = \"work\"\n"
			}
			manifest += "includes = [\"missing\"]\n\n[packs.missing]\nsource = " + source + "\n"
			writeCityToml(t, dir, manifest)

			var stdout, stderr bytes.Buffer
			if code := run([]string{"config", "show", "--validate", "--json"}, &stdout, &stderr); code != 1 {
				t.Fatalf("config inspection returned %d, want 1; stdout=%q stderr=%q", code, stdout.String(), stderr.String())
			}
			if !bytes.Contains(stderr.Bytes(), []byte(filepath.Join("missing", "pack.toml"))) {
				t.Fatalf("missing pack is not identified: %q", stderr.String())
			}
			for _, path := range []string{filepath.Join(dir, ".gc"), supervisorHome} {
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					t.Fatalf("inspection initialized runtime assets at %q: %v", path, err)
				}
			}
		})
	}
}

func TestConfigInspectionResolvesRegisteredRigWithoutInitializingAssets(t *testing.T) {
	clearGCEnv(t)
	city := canonicalTestPath(t.TempDir())
	rig := canonicalTestPath(t.TempDir())
	writeRigAnywhereCityToml(t, city, fmt.Sprintf("[workspace]\nname = \"inspection\"\n[[rigs]]\nname = \"worker\"\npath = %q\n", rig))
	if err := supervisor.NewRegistry(supervisor.RegistryPath()).Register(city, "inspection"); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name string
		cwd  string
		args []string
	}{
		{name: "rig flag", cwd: filepath.Dir(rig), args: []string{"--rig", "worker"}},
		{name: "rig directory", cwd: rig},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(tt.cwd)
			args := slices.Clone(tt.args)
			args = append(args, "config", "show", "--validate", "--json")
			var stdout, stderr bytes.Buffer
			if code := run(args, &stdout, &stderr); code != 0 {
				t.Fatalf("inspection returned %d: %s\n%s", code, stderr.String(), stdout.String())
			}
			var payload struct {
				CityPath string `json:"city_path"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil || payload.CityPath != city {
				t.Fatalf("inspection selected %q instead of %q: %v", payload.CityPath, city, err)
			}
			for _, path := range []string{filepath.Join(city, ".gc", "scripts"), filepath.Join(os.Getenv("GC_HOME"), "cache")} {
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					t.Fatalf("inspection initialized runtime assets at %q: %v", path, err)
				}
			}
		})
	}
}

func TestDoConfigShowMissingRemoteImportSuggestsInstall(t *testing.T) {
	clearGCEnv(t)
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("GC_CITY_PATH", dir)
	if err := os.MkdirAll(".gc", 0o755); err != nil {
		t.Fatalf("MkdirAll(.gc): %v", err)
	}
	writeCityToml(t, dir, "[workspace]\nname = \"demo\"\n")
	writePackToml(t, dir, `[pack]
name = "demo"
schema = 1

[imports.tools]
source = "https://example.com/tools.git"
version = "^1.4"
`)

	var stdout, stderr bytes.Buffer
	code := doConfigShow(false, false, false, &stdout, &stderr)
	if code == 0 {
		t.Fatal("expected failure for missing remote import")
	}
	if got := stderr.String(); !bytes.Contains([]byte(got), []byte(`run "gc import install"`)) {
		t.Fatalf("stderr = %q, want install remediation", got)
	}
}

func TestConfigShowJSON(t *testing.T) {
	clearGCEnv(t)
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("GC_CITY_PATH", dir)
	if err := os.MkdirAll(".gc", 0o755); err != nil {
		t.Fatalf("MkdirAll(.gc): %v", err)
	}
	writeCityToml(t, dir, `[workspace]
name = "demo"

[[rigs]]
name = "worker"
path = "work"
store_dir = "tracker/.beads"
`)

	var stdout, stderr bytes.Buffer
	code := run([]string{"config", "show", "--json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run(config show --json) = %d, stderr=%q stdout=%q", code, stderr.String(), stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}

	var payload struct {
		SchemaVersion string `json:"schema_version"`
		CityPath      string `json:"city_path"`
		Warnings      []string
		Config        struct {
			Workspace struct {
				Name string
			}
			Rigs []struct {
				Path     string
				StoreDir string
			}
		}
		Validation struct {
			OK       bool `json:"ok"`
			Warnings []string
			Errors   []string
		} `json:"validation"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout.String())
	}
	if payload.SchemaVersion != "1" || payload.CityPath != dir || payload.Config.Workspace.Name != "demo" || !payload.Validation.OK {
		t.Fatalf("payload = %+v", payload)
	}
	if rigs := payload.Config.Rigs; len(rigs) != 1 ||
		rigs[0].Path != filepath.Join(dir, "work") ||
		rigs[0].StoreDir != filepath.Join(dir, "tracker", ".beads") {
		t.Fatalf("resolved rigs = %+v, want checkout and store resolved from %q", rigs, dir)
	}
	if payload.Warnings == nil || payload.Validation.Warnings == nil || payload.Validation.Errors == nil {
		t.Fatalf("warnings/errors must be JSON arrays, got %+v", payload)
	}
	validateConfigShowJSONSchema(t, stdout.Bytes())
}

func TestConfigShowValidateJSONReturnsNonzeroForInvalidConfig(t *testing.T) {
	clearGCEnv(t)
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("GC_CITY_PATH", dir)
	if err := os.MkdirAll(".gc", 0o755); err != nil {
		t.Fatalf("MkdirAll(.gc): %v", err)
	}
	writeCityToml(t, dir, "[workspace]\nname = \"demo\"\n\n[[rigs]]\nname = \"broken\"\n")

	var stdout, stderr bytes.Buffer
	code := run([]string{"config", "show", "--validate", "--json"}, &stdout, &stderr)
	if code == 0 {
		t.Fatalf("run(config show --validate --json) = 0, want nonzero; stdout=%q stderr=%q", stdout.String(), stderr.String())
	}

	var payload struct {
		Validation struct {
			OK     bool     `json:"ok"`
			Errors []string `json:"errors"`
		} `json:"validation"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
		t.Fatalf("stdout is not JSON: %v\nstdout=%s\nstderr=%s", err, stdout.String(), stderr.String())
	}
	if payload.Validation.OK || len(payload.Validation.Errors) == 0 {
		t.Fatalf("validation payload = %+v, want ok=false with errors", payload.Validation)
	}
	validateConfigShowJSONSchema(t, stdout.Bytes())
}

func validateConfigShowJSONSchema(t *testing.T, data []byte) {
	t.Helper()

	rawSchema, err := readBuiltinSchema([]string{"config", "show"}, jsonSchemaResultRole)
	if err != nil {
		t.Fatalf("read config show schema: %v", err)
	}
	schemaDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(rawSchema))
	if err != nil {
		t.Fatalf("unmarshal schema: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("config-show.schema.json", schemaDoc); err != nil {
		t.Fatalf("add schema resource: %v", err)
	}
	schema, err := compiler.Compile("config-show.schema.json")
	if err != nil {
		t.Fatalf("compile schema: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if err := schema.Validate(doc); err != nil {
		t.Fatalf("payload does not match config show schema: %v\n%s", err, string(data))
	}
}
