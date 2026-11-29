package convert_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ghchinoy/binder/pkg/binder"
	"github.com/ghchinoy/binder/pkg/okf/native"
)

// TestIndexPreservesRootFrontmatterV03 proves OKF v0.3 §8.1 MUST: regenerating
// index.md via `binder index` preserves existing root index.md frontmatter
// (okf_version, title, description, license, and x-* extension keys) verbatim.
func TestIndexPreservesRootFrontmatterV03(t *testing.T) {
	dir := t.TempDir()
	rootFM := "---\n" +
		"okf_version: \"0.3\"\n" +
		"title: Acme Retail Analytics\n" +
		"description: Tables, metrics, and sanctioned computations.\n" +
		"license: CC-BY-4.0\n" +
		"x-acme-owner: data-platform\n" +
		"---\n\n" +
		"# Old Nav\n"
	if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte(rootFM), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "revenue.md"), []byte("---\ntype: Metric\ntitle: Revenue\n---\n\n# Revenue\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := binder.New(native.New())
	if _, err := svc.Index(t.Context(), binder.IndexRequest{Root: dir}); err != nil {
		t.Fatalf("Index: %v", err)
	}

	gotBytes, err := os.ReadFile(filepath.Join(dir, "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(gotBytes)
	for _, want := range []string{
		`okf_version: "0.3"`,
		"title: Acme Retail Analytics",
		"description: Tables, metrics, and sanctioned computations.",
		"license: CC-BY-4.0",
		"x-acme-owner: data-platform",
		"[Revenue](revenue.md)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("regenerated root index.md lost %q:\n%s", want, got)
		}
	}
}
