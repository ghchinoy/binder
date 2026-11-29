package bundle_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ghchinoy/binder/pkg/bundle"
	"github.com/ghchinoy/binder/pkg/okf"
	"github.com/ghchinoy/binder/pkg/okf/native"
)

// TestLoadV03NonConceptsDotPathsSymlinksAndPathFieldEdges verifies OKF v0.3:
//   - dot-directories and dot-files are ignored (§3.2 rule 4)
//   - symlinks escaping the bundle root are skipped (§3.2 rule 5, §6)
//   - non-concept .md files (README.md, SKILL.md) are skipped into SkippedNonConcepts (§3.2 rule 2)
//   - concept-resolving §6.2 path fields emit §6.4 graph edges tagged with Origin="path_field:<key>"
//   - RFC 3986 percent-encoded targets resolve cleanly (§6)
func TestLoadV03NonConceptsDotPathsSymlinksAndPathFieldEdges(t *testing.T) {
	root := t.TempDir()
	write(t, root, "index.md", "---\nokf_version: \"0.3\"\ntitle: Finance\nlicense: CC-BY-4.0\n---\n")
	write(t, root, ".git/config.md", "---\ntype: Secret\n---\n")
	write(t, root, ".hidden.md", "---\ntype: Secret\n---\n")
	write(t, root, "README.md", "# Readme\n\nPlain repo readme.\n")
	write(t, root, "SKILL.md", "---\nname: okf-skill\ndescription: Missing type\n---\n")
	write(t, root, "metrics/old.md", "---\ntype: Metric\nstatus: deprecated\nsuperseded_by: /metrics/gross%20margin.md\n---\n# Old\n")
	write(t, root, "metrics/gross margin.md", "---\ntype: Metric\ntitle: Gross Margin\n---\n# Gross Margin\n")

	outsideDir := t.TempDir()
	outsideFile := filepath.Join(outsideDir, "escaped.md")
	if err := os.WriteFile(outsideFile, []byte("---\ntype: Secret\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(root, "escape.md")); err != nil {
		t.Fatal(err)
	}

	b, err := bundle.Load(root, native.New())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if b.OKFVersion != "0.3" || !b.VersionDeclared {
		t.Fatalf("OKFVersion = %q (declared=%v), want 0.3/true", b.OKFVersion, b.VersionDeclared)
	}
	if !reflect.DeepEqual(b.SkippedNonConcepts, []string{"README.md", "SKILL.md"}) {
		t.Errorf("SkippedNonConcepts = %v, want [README.md SKILL.md]", b.SkippedNonConcepts)
	}
	if len(b.Concepts) != 2 {
		t.Fatalf("len(Concepts) = %d, want 2 (dot-files, symlink, non-concepts excluded)", len(b.Concepts))
	}

	var old *okf.Concept
	for _, c := range b.Concepts {
		if c.ID == "metrics/old" {
			old = c
		}
	}
	if old == nil {
		t.Fatal("missing metrics/old concept")
	}
	if old.Trust.SupersededBy != "/metrics/gross%20margin.md" {
		t.Errorf("SupersededBy = %q", old.Trust.SupersededBy)
	}
	foundSuperseded := false
	for _, l := range old.Links {
		if l.Origin == "path_field:superseded_by" && l.TargetID == "metrics/gross margin" && l.Resolved {
			foundSuperseded = true
		}
	}
	if !foundSuperseded {
		t.Errorf("missing resolved path_field:superseded_by edge; links = %+v", old.Links)
	}
}

// TestLoadV02BarePathFallbackGatedByVersion proves OKF v0.3 §12.1: bare
// root-relative path fields resolve via fallback when okf_version is "0.2" (or
// omitted), and do NOT fall back to the bundle root when okf_version is "0.3".
func TestLoadV02BarePathFallbackGatedByVersion(t *testing.T) {
	loadVer := func(t *testing.T, ver string) *okf.Bundle {
		t.Helper()
		root := t.TempDir()
		if ver != "" {
			write(t, root, "index.md", "---\nokf_version: \""+ver+"\"\n---\n")
		}
		write(t, root, "tables/orders.md", "---\ntype: Table\n---\n# Orders\n")
		write(t, root, "metrics/rev.md", "---\ntype: Metric\nsources:\n  - resource: tables/orders.md\n---\n# Rev\n")
		b, err := bundle.Load(root, native.New())
		if err != nil {
			t.Fatalf("Load(%s): %v", ver, err)
		}
		return b
	}

	hasSourceEdge := func(b *okf.Bundle) bool {
		for _, c := range b.Concepts {
			if c.ID == "metrics/rev" {
				for _, l := range c.Links {
					if l.Origin == "path_field:sources.resource" && l.TargetID == "tables/orders" && l.Resolved {
						return true
					}
				}
			}
		}
		return false
	}

	if !hasSourceEdge(loadVer(t, "0.2")) {
		t.Error("v0.2 bundle did not resolve bare root-relative path field via §12.1 fallback")
	}
	if !hasSourceEdge(loadVer(t, "")) {
		t.Error("unversioned bundle did not resolve bare root-relative path field via §12.1 fallback")
	}
	if hasSourceEdge(loadVer(t, "0.3")) {
		t.Error("v0.3 bundle unexpectedly resolved bare path field from bundle root (§6.2 forbids it)")
	}
}
