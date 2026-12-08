package scripts_test

import (
	"errors"
	"path"
	"regexp"
	"strings"
	"testing"
)

// cgo links Dolt's ICU regex (go-icu-regex) with -licui18n -licuuc
// -licudata. The hermetic sysroot keeps libicu-dev's static archives and
// strips every ICU shared object, so those flags resolve to the archives
// and Bazel-built binaries carry ICU 74 instead of needing the host loader
// to provide its soname. Nothing else guards that: a sysroot that keeps a
// libicu*.so* links dynamically again, and every locally executed test on a
// host without ICU 74 fails at startup.

const staticICUSysroot = "cc_sysroot_noble_amd64"

// staticICUSharedObjects: every ICU shared object libicu-dev or libicu74 can
// put in the sysroot: the unversioned dev symlink, the soname, the file.
func staticICUSharedObjects() []string {
	var out []string
	for _, lib := range []string{"data", "i18n", "io", "test", "tu", "uc"} {
		for _, suffix := range []string{".so", ".so.74", ".so.74.2"} {
			out = append(out, "usr/lib/x86_64-linux-gnu/libicu"+lib+suffix)
		}
	}
	return out
}

// sysrootRemoves reports whether one of deb_sysroot's remove globs (rm -rf
// relative to the sysroot root) deletes p or a directory above it.
func sysrootRemoves(globs []string, p string) bool {
	for _, g := range globs {
		for dir := p; dir != "."; dir = path.Dir(dir) {
			if ok, _ := path.Match(g, dir); ok {
				return true
			}
		}
	}
	return false
}

func checkStaticICUSysroot(module string) []error {
	call, err := moduleCall(module, "deb_sysroot", `name = "`+staticICUSysroot+`"`)
	if err != nil {
		return []error{err}
	}
	var uncommented strings.Builder
	for _, line := range strings.Split(call, "\n") {
		code, _, _ := strings.Cut(line, "#")
		uncommented.WriteString(code + "\n")
	}
	m := regexp.MustCompile(`(?s)\bremove = \[(.*?)\]`).FindStringSubmatch(uncommented.String())
	if m == nil {
		return []error{errors.New(staticICUSysroot + " has no remove list: ICU must stay static, so it must strip every libicu*.so*")}
	}
	var globs []string
	for _, q := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(m[1], -1) {
		globs = append(globs, q[1])
	}
	var errs []error
	for _, so := range staticICUSharedObjects() {
		if !sysrootRemoves(globs, so) {
			errs = append(errs, errors.New(staticICUSysroot+" keeps "+so+": ICU must stay static, so its remove list must strip every "+
				`libicu*.so* ("usr/lib/x86_64-linux-gnu/libicu*.so*"); otherwise cgo links the shared ICU 74 and Bazel-built tests need it from the host loader`))
		}
	}
	return errs
}

func TestBazelSysrootStaticICU(t *testing.T) {
	for _, err := range checkStaticICUSysroot(readFile(t, repoRoot(t), hermeticCCModuleFile)) {
		t.Error(err)
	}
}

func TestBazelSysrootStaticICUGuards(t *testing.T) {
	const glob = `        "usr/lib/x86_64-linux-gnu/libicu*.so*",` + "\n"
	module := `deb_sysroot(
    name = "` + staticICUSysroot + `",
    remove = [
        "usr/share",
` + glob + `    ],
)
`
	if errs := checkStaticICUSysroot(module); len(errs) != 0 {
		t.Fatalf("good MODULE.bazel fixture: %v", errs)
	}
	if errs := checkStaticICUSysroot(strings.Replace(module, glob, `        "usr/lib/x86_64-linux-gnu",`+"\n", 1)); len(errs) != 0 {
		t.Errorf("removing the whole library directory strips ICU too: %v", errs)
	}
	for name, bad := range map[string]string{
		"no ICU glob":        strings.Replace(module, glob, "", 1),
		"ICU glob commented": strings.Replace(module, glob, "        # "+strings.TrimSpace(glob)+"\n", 1),
		"only sonames":       strings.Replace(module, "libicu*.so*", "libicu*.so.*", 1),
		"no remove list":     "deb_sysroot(\n    name = \"" + staticICUSysroot + "\",\n)\n",
		"no sysroot":         strings.Replace(module, staticICUSysroot, "other_sysroot", 1),
	} {
		if len(checkStaticICUSysroot(bad)) == 0 {
			t.Errorf("%s: expected an error for MODULE.bazel fixture:\n%s", name, bad)
		}
	}
}
