package scripts_test

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// workladderSuite is the unit lane's //internal/workladder:workladder_test,
// whose property sims each run for seconds to minutes.
var workladderSuite = shardedGoTest{
	build:      "internal/workladder/BUILD.bazel",
	rule:       "workladder_test",
	dir:        "internal/workladder",
	heavyTests: "internal/workladder/heavy_tests.txt",
	tags:       map[string]bool{"linux": true, "amd64": true},
}

// TestWorkladderShardsKeepHeavyTestsApart guards workladder_test's shards
// against the medium timeout (300 s): with two or three of the sims in
// internal/workladder/heavy_tests.txt in one shard, a loaded worker ran that
// shard past 300 s (ga-9yad1bw0).
func TestWorkladderShardsKeepHeavyTestsApart(t *testing.T) {
	checkHeavyTestsApart(t, workladderSuite)
	root := repoRoot(t)
	bazel := readFile(t, root, workladderSuite.build)
	rule := goTestRule(t, bazel, workladderSuite.build, workladderSuite.rule)
	shards := goTestShardCount(t, rule, workladderSuite.build)
	srcs := goTestSrcs(t, rule, workladderSuite.build, workladderSuite.rule)

	// The native runner lists tests in Go's file/declaration order, as
	// rules_go does. Prove that both targets select the same source files.
	for _, platform := range []struct{ os, arch string }{{"linux", "amd64"}, {"darwin", "arm64"}} {
		ctx := build.Default
		ctx.GOOS, ctx.GOARCH = platform.os, platform.arch
		pkg, err := ctx.ImportDir(filepath.Join(root, workladderSuite.dir), 0)
		if err != nil {
			t.Fatalf("read workladder for %s/%s: %v", platform.os, platform.arch, err)
		}
		if !slices.Equal(append(pkg.TestGoFiles, pkg.XTestGoFiles...), srcs) {
			t.Fatalf("%s/%s tests differ from the Bazel source order: %v + %v, want %v",
				platform.os, platform.arch, pkg.TestGoFiles, pkg.XTestGoFiles, srcs)
		}
	}
	for _, src := range srcs {
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, workladderSuite.dir, src), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil &&
				(strings.HasPrefix(fn.Name.Name, "Example") || strings.HasPrefix(fn.Name.Name, "Fuzz")) {
				t.Errorf("%s declares %s, which test-go-test-shard's Test* enumeration does not run; preserve it in the Mac sweep", src, fn.Name.Name)
			}
		}
	}

	makefile := readFile(t, root, "Makefile")
	if !strings.Contains(makefile, fmt.Sprintf("\nMAC_WORKLADDER_SHARDS := %d\n", shards)) {
		t.Fatalf("Make's workladder shard count must equal %s's %d", workladderSuite.build, shards)
	}
	_, target, ok := strings.Cut(makefile, "\ntest-mac: test-mac-pkgs-guard test-fsys-darwin-compile\n")
	if !ok {
		t.Fatal("test-mac lost its package/compile guards")
	}
	recipe, _, ok := strings.Cut(target, "\n\n")
	if !ok {
		t.Fatal("test-mac recipe has no boundary")
	}

	// Run the actual recipe against recording runners: every shard must
	// run even if the sweep or a middle shard fails, and failure must escape.
	for _, tc := range []struct {
		name       string
		sweepError int
		failShard  int
	}{
		{"success", 0, 0},
		{"sweep fails", 31, 0},
		{"middle shard fails", 0, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := t.TempDir()
			if err := os.Mkdir(filepath.Join(fixture, "scripts"), 0o755); err != nil {
				t.Fatal(err)
			}
			report := filepath.Join(fixture, "calls")
			writeExecutable(t, filepath.Join(fixture, "scripts", "go-test-observable"),
				"#!/bin/sh\n"+
					"[ \"$GC_FAST_UNIT\" = 1 ] || exit 98\n"+
					"printf 'sweep:%s\\n' \"$*\" >> \"$REPORT\"\n"+
					"exit \"$SWEEP_ERROR\"\n")
			writeExecutable(t, filepath.Join(fixture, "scripts", "test-go-test-shard"),
				"#!/bin/sh\n"+
					"[ \"$GC_FAST_UNIT\" = 1 ] || exit 98\n"+
					"printf 'shard:%s:%s:%s:%s:%s\\n' \"$1\" \"$2\" \"$3\" \"$GO_TEST_COUNT\" \"$GO_TEST_TIMEOUT\" >> \"$REPORT\"\n"+
					"[ \"$2\" != \"$FAIL_SHARD\" ] || exit 47\n")
			writeTestFile(t, filepath.Join(fixture, "Makefile"),
				fmt.Sprintf("TEST_ENV := env\nMAC_UNIT_PKGS := example/other example/internal/workladder\nMAC_WORKLADDER_SHARDS := %d\ntest-mac:\n%s\n", shards, recipe))
			cmd := makeCommand("--no-print-directory", "test-mac")
			cmd.Dir = fixture
			cmd.Env = append(os.Environ(), "REPORT="+report, fmt.Sprintf("SWEEP_ERROR=%d", tc.sweepError), fmt.Sprintf("FAIL_SHARD=%d", tc.failShard))
			out, err := cmd.CombinedOutput()
			if (err != nil) != (tc.sweepError != 0 || tc.failShard != 0) {
				t.Fatalf("test-mac failure propagation: %v\n%s", err, out)
			}
			got := strings.Split(strings.TrimSpace(readFile(t, fixture, "calls")), "\n")
			want := []string{"sweep:test-mac -- -p=4 -count=1 -timeout 15m example/other"}
			for shard := 1; shard <= shards; shard++ {
				want = append(want, fmt.Sprintf("shard:./internal/workladder:%d:%d:1:15m", shard, shards))
			}
			if !slices.Equal(got, want) {
				t.Fatalf("test-mac must run the complementary sweep and all workladder shards once, preserving count/timeout:\n got %q\nwant %q\n%s", got, want, out)
			}
		})
	}
}
