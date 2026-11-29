package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ghchinoy/binder/pkg/clijson"
)

// TestConvertAndValidateV03Flags exercises the OKF v0.3 CLI surface:
//   - convert --title / --description / --license emits §8.1 root index.md metadata
//   - convert --spec 0.2 emits okf_version: "0.2"
//   - convert --spec 0.9 returns exit 2 (usage error)
//   - validate --spec 0.3 skips non-concept README.md with advisory (exit 0)
//   - validate --spec 0.9 returns exit 2 (usage error)
func TestConvertAndValidateV03Flags(t *testing.T) {
	t.Setenv("SOURCE_DATE_EPOCH", "1700000000")
	isolateConfig(t)

	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "revenue.md"), []byte("---\ntype: Metric\ntitle: Revenue\n---\n\n# Revenue\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. convert with v0.3 bundle metadata flags.
	outV03 := t.TempDir()
	out, code := runCLI(t, "convert", src, "-o", outV03,
		"--title", "Acme Finance",
		"--description", "Finance metrics for Acme.",
		"--license", "CC-BY-4.0")
	if code != clijson.ExitSuccess {
		t.Fatalf("convert v0.3 exit = %d, want 0:\n%s", code, out)
	}
	idxBytes, err := os.ReadFile(filepath.Join(outV03, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	idx := string(idxBytes)
	for _, want := range []string{
		`okf_version: "0.3"`,
		`title: "Acme Finance"`,
		`description: "Finance metrics for Acme."`,
		`license: "CC-BY-4.0"`,
	} {
		if !strings.Contains(idx, want) {
			t.Errorf("root index.md missing %q:\n%s", want, idx)
		}
	}

	// 2. convert --spec 0.2 opt-out.
	outV02 := t.TempDir()
	out, code = runCLI(t, "convert", src, "-o", outV02, "--spec", "0.2")
	if code != clijson.ExitSuccess {
		t.Fatalf("convert --spec 0.2 exit = %d, want 0:\n%s", code, out)
	}
	idx02, err := os.ReadFile(filepath.Join(outV02, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(idx02), `okf_version: "0.2"`) {
		t.Errorf("convert --spec 0.2 index.md = %q, want okf_version: \"0.2\"", idx02)
	}

	// 3. Invalid --spec returns exit 2 on both convert and validate.
	if _, code := runCLI(t, "convert", src, "--dry-run", "--spec", "0.9"); code != clijson.ExitUsage {
		t.Errorf("convert --spec 0.9 exit = %d, want 2 (usage)", code)
	}
	if _, code := runCLI(t, "validate", outV03, "--spec", "0.9"); code != clijson.ExitUsage {
		t.Errorf("validate --spec 0.9 exit = %d, want 2 (usage)", code)
	}

	// 4. validate --spec 0.3 skips non-concept README.md on an unversioned dir (exit 0 bare, exit 1 --strict).
	unver := t.TempDir()
	if err := os.WriteFile(filepath.Join(unver, "README.md"), []byte("# Plain README\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(unver, "a.md"), []byte("---\ntype: Note\n---\n\nBody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, code := runCLI(t, "validate", unver, "--spec", "0.3"); code != clijson.ExitSuccess {
		t.Errorf("validate --spec 0.3 with README.md exit = %d, want 0:\n%s", code, out)
	}
	if out, code := runCLI(t, "validate", unver, "--spec", "0.3", "--strict"); code != clijson.ExitFindings {
		t.Errorf("validate --spec 0.3 --strict with README.md advisory exit = %d, want 1:\n%s", code, out)
	}
}
