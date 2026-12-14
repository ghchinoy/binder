package validate_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ghchinoy/binder/pkg/okf"
	"github.com/ghchinoy/binder/pkg/okf/native"
	"github.com/ghchinoy/binder/pkg/validate"
)

const goldenBundles = "../../testdata/upstream-golden"

// TestValidateGoldenBundles is the Phase-1 conformance gate: binder MUST accept
// every spec-provided golden bundle (they are, by construction, valid OKF v0.2).
func TestValidateGoldenBundles(t *testing.T) {
	entries, err := os.ReadDir(goldenBundles)
	if err != nil {
		t.Fatal(err)
	}
	var bundles int
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		bundles++
		root := filepath.Join(goldenBundles, e.Name())
		t.Run(e.Name(), func(t *testing.T) {
			res, err := validate.Bundle(root, native.New(), okf.DefaultSpecVersion)
			if err != nil {
				t.Fatalf("validate: %v", err)
			}
			if !res.Conformant() {
				for _, f := range res.Errors() {
					t.Errorf("unexpected error finding: %s", f)
				}
				t.Fatalf("golden bundle %q must be conformant", e.Name())
			}
			if res.NumConcepts == 0 {
				t.Fatalf("bundle %q reported zero concepts", e.Name())
			}
		})
	}
	if bundles == 0 {
		t.Fatal("no golden bundles found")
	}
}

func TestValidateHardFailures(t *testing.T) {
	t.Run("v0.2: missing type is an error (§11.2)", func(t *testing.T) {
		dir := writeBundle(t, map[string]string{
			"a.md": "---\ntitle: No Type\n---\n\nbody\n",
		})
		res, err := validate.Bundle(dir, native.New(), okf.SpecVersion("0.2"))
		if err != nil {
			t.Fatal(err)
		}
		if res.Conformant() {
			t.Fatal("v0.2 bundle with a typeless concept must not be conformant")
		}
	})

	t.Run("v0.2: missing frontmatter is an error (§11.1)", func(t *testing.T) {
		dir := writeBundle(t, map[string]string{
			"a.md": "no frontmatter at all\n",
		})
		res, err := validate.Bundle(dir, native.New(), okf.SpecVersion("0.2"))
		if err != nil {
			t.Fatal(err)
		}
		if res.Conformant() {
			t.Fatal("v0.2 bundle with missing frontmatter must not be conformant")
		}
	})

	t.Run("v0.3: unparseable YAML frontmatter is a hard error (§11.1)", func(t *testing.T) {
		dir := writeBundle(t, map[string]string{
			"index.md": "---\nokf_version: \"0.3\"\n---\n",
			"bad.md":   "---\ntitle: Unquoted: Colon\n---\n\nbody\n",
		})
		res, err := validate.Bundle(dir, native.New(), okf.DefaultSpecVersion)
		if err != nil {
			t.Fatal(err)
		}
		if res.Conformant() {
			t.Fatal("v0.3 bundle with unparseable frontmatter must not be conformant")
		}
	})

	t.Run("v0.3: non-concept .md files without frontmatter or type are skipped with advisory (§3.2/§11.1)", func(t *testing.T) {
		dir := writeBundle(t, map[string]string{
			"index.md":  "---\nokf_version: \"0.3\"\n---\n",
			"README.md": "# Repo README\n\nNo frontmatter.\n",
			"SKILL.md":  "---\nname: okf-skill\ndescription: No type key\n---\n\nSkill body.\n",
			"a.md":      "---\ntype: Note\ntitle: A\n---\n\nBody.\n",
		})
		res, err := validate.Bundle(dir, native.New(), okf.DefaultSpecVersion)
		if err != nil {
			t.Fatal(err)
		}
		if !res.Conformant() {
			t.Fatalf("v0.3 bundle with README.md / SKILL.md must be conformant, got errors: %v", res.Errors())
		}
		if res.NumConcepts != 1 {
			t.Errorf("NumConcepts = %d, want 1 (README.md and SKILL.md skipped)", res.NumConcepts)
		}
		if len(res.Advisories()) != 2 {
			t.Errorf("Advisories = %v, want 2 non-concept skip warnings", res.Advisories())
		}
	})

	t.Run("hidden dot-directories (.claude, .github, .obsidian) are skipped (#252)", func(t *testing.T) {
		dir := writeBundle(t, map[string]string{
			"concepts/a.md":                    "---\ntype: Note\ntitle: A\n---\n\nbody\n",
			".claude/skills/foo/SKILL.md":      "---\nname: foo\n---\n\nno type field\n",
			".github/PULL_REQUEST_TEMPLATE.md": "no frontmatter at all\n",
			".obsidian/workspace.md":           "no frontmatter at all\n",
		})
		res, err := validate.Bundle(dir, native.New(), okf.DefaultSpecVersion)
		if err != nil {
			t.Fatal(err)
		}
		if !res.Conformant() {
			t.Fatalf("hidden dot-directories should be skipped, got findings: %+v", res.Findings)
		}
		if res.NumConcepts != 1 {
			t.Fatalf("NumConcepts = %d, want 1", res.NumConcepts)
		}
	})
}

// TestReservedStructureChecked pins §8/§9 reserved-file structural validation
// (issue #94): ReservedStructureChecked is now true, valid reserved files pass,
// and disallowed frontmatter on subdirectory index.md / log.md or non-ISO log
// headings fail conformance.
func TestReservedStructureChecked(t *testing.T) {
	t.Run("valid reserved files pass with ReservedStructureChecked=true", func(t *testing.T) {
		dir := writeBundle(t, map[string]string{
			"a.md":     "---\ntype: concept\ntitle: A\n---\n\nBody\n",
			"index.md": "---\nokf_version: \"0.3\"\ntitle: Sample\n---\n\n# Concepts\n",
			"log.md":   "# Log\n\n## 2026-11-28\n\n* **Creation**: Initial bundle.\n",
		})
		res, err := validate.Bundle(dir, native.New(), okf.DefaultSpecVersion)
		if err != nil {
			t.Fatal(err)
		}
		if !res.Conformant() {
			t.Fatalf("valid reserved files must be conformant: %v", res.Errors())
		}
		if res.NumReserved != 2 {
			t.Fatalf("NumReserved = %d, want 2", res.NumReserved)
		}
		if !res.ReservedStructureChecked {
			t.Error("ReservedStructureChecked = false, want true")
		}
	})

	t.Run("frontmatter on log.md and subdir index.md and non-ISO log date fail (§8/§9/§11.1)", func(t *testing.T) {
		dir := writeBundle(t, map[string]string{
			"a.md":         "---\ntype: concept\ntitle: A\n---\n\nBody\n",
			"sub/index.md": "---\nokf_version: \"0.3\"\n---\n\n# Sub\n",
			"log.md":       "---\ntitle: Illegal\n---\n\n# Log\n\n## Nov 28 2026\n",
		})
		res, err := validate.Bundle(dir, native.New(), okf.DefaultSpecVersion)
		if err != nil {
			t.Fatal(err)
		}
		if res.Conformant() {
			t.Fatal("reserved-file violations must fail conformance")
		}
		if len(res.Errors()) != 3 {
			t.Errorf("expected 3 reserved-file errors (subdir index fm, log fm, bad log date), got %d: %v", len(res.Errors()), res.Errors())
		}
	})

	t.Run("root index.md with malformed YAML fails conformance (§8.1/§11.1)", func(t *testing.T) {
		dir := writeBundle(t, map[string]string{
			"index.md": "---\ntitle: Unquoted: Colon\n---\n\n# Root\n",
			"a.md":     "---\ntype: Note\n---\n\nBody\n",
		})
		res, err := validate.Bundle(dir, native.New(), okf.DefaultSpecVersion)
		if err != nil {
			t.Fatal(err)
		}
		if res.Conformant() {
			t.Fatal("malformed root index.md frontmatter must fail conformance")
		}
	})

	t.Run("dot-files, dot-dirs, and external symlink escapes are skipped safely (§3.2)", func(t *testing.T) {
		dir := writeBundle(t, map[string]string{
			"index.md":       "---\nokf_version: \"0.3\"\n---\n",
			".git/broken.md": "---\n: : bad yaml\n---\n",
			".hidden.md":     "---\n: : bad yaml\n---\n",
			"a.md":           "---\ntype: Note\ntitle: A\n---\n\nBody\n",
		})
		outsideDir := t.TempDir()
		outsideFile := filepath.Join(outsideDir, "secret.md")
		if err := os.WriteFile(outsideFile, []byte("---\n: : bad\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outsideFile, filepath.Join(dir, "escape.md")); err != nil {
			t.Fatal(err)
		}

		res, err := validate.Bundle(dir, native.New(), okf.DefaultSpecVersion)
		if err != nil {
			t.Fatal(err)
		}
		if !res.Conformant() {
			t.Fatalf("dot-paths and external symlinks must not cause errors: %v", res.Errors())
		}
		if res.NumConcepts != 1 {
			t.Errorf("NumConcepts = %d, want 1", res.NumConcepts)
		}
		if len(res.Advisories()) != 1 {
			t.Errorf("expected 1 symlink-escape advisory, got %v", res.Advisories())
		}
	})

	t.Run("root index.md license SPDX or bundle file (§8.1, W116)", func(t *testing.T) {
		// Valid SPDX expression -> 0 advisories.
		okSPDX := writeBundle(t, map[string]string{
			"index.md": "---\nokf_version: \"0.3\"\nlicense: Apache-2.0\n---\n",
			"a.md":     "---\ntype: Note\n---\nBody\n",
		})
		res, err := validate.Bundle(okSPDX, native.New(), "")
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Advisories()) != 0 {
			t.Errorf("valid SPDX license produced advisories: %v", res.Advisories())
		}

		// Valid bundle-relative license file -> 0 advisories.
		okFile := writeBundle(t, map[string]string{
			"index.md":    "---\nokf_version: \"0.3\"\nlicense: LICENSE.txt\n---\n",
			"LICENSE.txt": "Custom terms\n",
			"a.md":        "---\ntype: Note\n---\nBody\n",
		})
		res, err = validate.Bundle(okFile, native.New(), "")
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Advisories()) != 0 {
			t.Errorf("existing bundle license file produced advisories: %v", res.Advisories())
		}

		// Invalid prose / missing file -> 1 advisory (still conformant).
		badLic := writeBundle(t, map[string]string{
			"index.md": "---\nokf_version: \"0.3\"\nlicense: \"MIT License (custom prose)\"\n---\n",
			"a.md":     "---\ntype: Note\n---\nBody\n",
		})
		res, err = validate.Bundle(badLic, native.New(), "")
		if err != nil {
			t.Fatal(err)
		}
		if !res.Conformant() || len(res.Advisories()) != 1 {
			t.Errorf("bad license: conformant=%v advisories=%v, want conformant + 1 advisory", res.Conformant(), res.Advisories())
		}
	})

	t.Run("log.md newest-first ordering advisory (§9, W118)", func(t *testing.T) {
		dir := writeBundle(t, map[string]string{
			"index.md": "---\nokf_version: \"0.3\"\n---\n",
			"log.md":   "# Log\n\n## 2026-08-01\n- Older\n\n## 2026-09-01\n- Newer out of order\n",
			"a.md":     "---\ntype: Note\n---\nBody\n",
		})
		res, err := validate.Bundle(dir, native.New(), "")
		if err != nil {
			t.Fatal(err)
		}
		if !res.Conformant() || len(res.Advisories()) != 1 {
			t.Errorf("out-of-order log.md: conformant=%v advisories=%v, want conformant + 1 advisory", res.Conformant(), res.Advisories())
		}
	})

	t.Run("broken path fields advise in v0.3 (§6.2, W116)", func(t *testing.T) {
		dir := writeBundle(t, map[string]string{
			"index.md":         "---\nokf_version: \"0.3\"\n---\n",
			"schemas/keep.txt": "placeholder\n",
			"a.md":             "---\ntype: Metric\nstatus: deprecated\nresource: /schemas\nsuperseded_by: /missing/new.md\nsources:\n  - id: s1\n    resource: /missing/source.md\n  - id: s2\n    resource: https://example.com/ok\n  - id: s3\n    resource: /schemas\n---\nBody [^s1] [^s3]\n",
		})
		res, err := validate.Bundle(dir, native.New(), "")
		if err != nil {
			t.Fatal(err)
		}
		if !res.Conformant() || len(res.Advisories()) != 2 {
			t.Errorf("broken path fields: conformant=%v advisories=%v, want conformant + 2 advisories (directory resource must pass)", res.Conformant(), res.Advisories())
		}
	})

	t.Run("structured codes & line numbers (E002, E007, E005, W118, W108)", func(t *testing.T) {
		dir := writeBundle(t, map[string]string{
			"index.md": "---\nokf_version: \"0.3\"\n---\n",
			"bad.md":   "---\ntype: Note\ntitle: Unquoted: Colon\n---\n\nBody\n",
			"dup.md":   "---\ntype: Note\ntitle: A\ntitle: B\n---\n\nBody\n",
			"log.md":   "# Log\n\n## 2026-08-01\n- First\n\n## 2026-09-01\n- Out of order\n\n## March 2026\n- Bad date\n",
			"fn.md":    "---\ntype: Metric\n---\n\nLine 1\nLine 2 [^missing]\n",
		})
		res, err := validate.Bundle(dir, native.New(), "")
		if err != nil {
			t.Fatal(err)
		}
		byCode := map[string]int{}
		for _, f := range res.Findings {
			byCode[f.Code] = f.Line
		}
		if byCode["E002"] != 3 {
			t.Errorf("E002 line = %d, want 3 (1-based file line); findings = %+v", byCode["E002"], res.Findings)
		}
		if byCode["E007"] != 4 {
			t.Errorf("E007 line = %d, want 4; findings = %+v", byCode["E007"], res.Findings)
		}
		if byCode["W118"] != 6 {
			t.Errorf("W118 line = %d, want 6; findings = %+v", byCode["W118"], res.Findings)
		}
		if byCode["E005"] != 9 {
			t.Errorf("E005 line = %d, want 9; findings = %+v", byCode["E005"], res.Findings)
		}
		if byCode["W108"] != 6 {
			t.Errorf("W108 line = %d, want 6; findings = %+v", byCode["W108"], res.Findings)
		}
	})

	t.Run("external computation file checks (§10.3, W116/W112)", func(t *testing.T) {
		// Valid external computation file inside bundle -> 0 advisories.
		okDir := writeBundle(t, map[string]string{
			"index.md":            "---\nokf_version: \"0.3\"\n---\n",
			"queries/rev.sql":     "SELECT 1;\n",
			"skills/run.md":       "---\ntype: Skill\n---\nRun\n",
			"attesters/check.py":  "# attester\n",
			"computations/rev.md": "---\ntype: Attested Computation\nruntime: bigquery\ncomputation: /queries/rev.sql\nexecutor:\n  resource: /skills/run.md\n  receipt: [job_id]\nattester:\n  resource: /attesters/check.py\n---\n# Revenue\n",
		})
		res, err := validate.Bundle(okDir, native.New(), "")
		if err != nil {
			t.Fatal(err)
		}
		if !res.Conformant() || len(res.Advisories()) != 0 {
			t.Errorf("valid external computation file produced findings: %+v", res.Findings)
		}

		// Directory path, remote URL, and missing file must all emit W116 advisories.
		badDir := writeBundle(t, map[string]string{
			"index.md":            "---\nokf_version: \"0.3\"\n---\n",
			"queries/placeholder": "x\n",
			"skills/run.md":       "---\ntype: Skill\n---\nRun\n",
			"attesters/check.py":  "# attester\n",
			"comp-dir.md":         "---\ntype: Attested Computation\nruntime: bigquery\ncomputation: /queries\nexecutor:\n  resource: /skills/run.md\n  receipt: [job_id]\nattester:\n  resource: /attesters/check.py\n---\n# Dir\n",
			"comp-url.md":         "---\ntype: Attested Computation\nruntime: bigquery\ncomputation: https://example.com/rev.sql\nexecutor:\n  resource: /skills/run.md\n  receipt: [job_id]\nattester:\n  resource: /attesters/check.py\n---\n# URL\n",
		})
		res, err = validate.Bundle(badDir, native.New(), "")
		if err != nil {
			t.Fatal(err)
		}
		w116 := 0
		for _, f := range res.Advisories() {
			if f.Code == "W116" {
				w116++
			}
		}
		if !res.Conformant() || w116 != 2 {
			t.Errorf("external computation dir/URL: conformant=%v W116=%d findings=%+v, want conformant + 2 W116", res.Conformant(), w116, res.Findings)
		}
	})

	t.Run("superseded_by cycles and valid multi-hop chains (§5.4, W123)", func(t *testing.T) {
		dir := writeBundle(t, map[string]string{
			"index.md": "---\nokf_version: \"0.3\"\n---\n",
			"v1.md":    "---\ntype: Metric\nstatus: deprecated\nsuperseded_by: /v2.md\n---\n# v1\n",
			"v2.md":    "---\ntype: Metric\nstatus: deprecated\nsuperseded_by: /v3.md\n---\n# v2\n",
			"v3.md":    "---\ntype: Metric\nstatus: stable\n---\n# v3\n",
			"a.md":     "---\ntype: Metric\nstatus: deprecated\nsuperseded_by: /b.md\n---\n# a\n",
			"b.md":     "---\ntype: Metric\nstatus: deprecated\nsuperseded_by: /a.md\n---\n# b\n",
			"stray.md": "---\ntype: Metric\nstatus: stable\nsuperseded_by: /v3.md\n---\n# stray\n",
		})
		res, err := validate.Bundle(dir, native.New(), "")
		if err != nil {
			t.Fatal(err)
		}
		if !res.Conformant() {
			t.Fatalf("superseded_by cycles/chains must be advisories, got errors: %+v", res.Errors())
		}
		var hasChainWarn, hasCycle, hasStray bool
		for _, f := range res.Advisories() {
			if f.Code == "W123" && f.ConceptID == "v1" {
				hasChainWarn = true
			}
			if f.Code == "W123" && (f.ConceptID == "a" || f.ConceptID == "b") && strings.Contains(f.Message, "cycle") {
				hasCycle = true
			}
			if f.Code == "W123" && f.ConceptID == "stray" && strings.Contains(f.Message, "not 'deprecated'") {
				hasStray = true
			}
		}
		if hasChainWarn {
			t.Errorf("valid multi-hop deprecation chain v1->v2->v3 should not emit W123; got %+v", res.Advisories())
		}
		if !hasCycle || !hasStray {
			t.Errorf("expected W123 cycle and non-deprecated advisories; got %+v", res.Advisories())
		}
	})
}

func TestValidateNeverRejectsOptional(t *testing.T) {
	// Unknown keys, unknown type values, broken links, and total trust absence
	// are all tolerated (spec §11): a minimal but well-formed concept is conformant.
	dir := writeBundle(t, map[string]string{
		"a.md":     "---\ntype: SomethingNovel\nweird_key: 1\n---\n\n[broken](nowhere.md)\n",
		"index.md": "---\nokf_version: \"0.2\"\n---\n\n# Concepts\n",
	})
	res, err := validate.Bundle(dir, native.New(), okf.DefaultSpecVersion)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Conformant() {
		t.Fatalf("unknown keys/types/broken links must not reject: %v", res.Errors())
	}
}

func writeBundle(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
