package native

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/ghchinoy/binder/internal/okfrules"
	"github.com/ghchinoy/binder/pkg/okf"
)

const goldenBundles = "../../../testdata/upstream-golden"

// TestRoundTripByteFaithful is the core §3.2 guarantee: parsing a real OKF
// concept and serializing it back with no edits reproduces the source bytes
// exactly — including nested-mapping key order and scalar quoting/folding style
// that a decode→re-encode round-trip could not preserve. It runs over every
// concept in the vendored golden bundles.
func TestRoundTripByteFaithful(t *testing.T) {
	c := New()
	var checked int
	err := filepath.Walk(goldenBundles, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".md") {
			return err
		}
		rel, _ := filepath.Rel(goldenBundles, p)
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if c.IsReservedFile(rel) {
			return nil // reserved files need not carry parseable frontmatter
		}
		if !strings.HasPrefix(string(raw), "---\n") {
			return nil // non-concept fixture files (e.g. ATTRIBUTION.md)
		}
		con, err := c.ParseConcept(rel, raw)
		if err != nil {
			t.Errorf("%s: parse: %v", rel, err)
			return nil
		}
		out, err := c.Serialize(con)
		if err != nil {
			t.Errorf("%s: serialize: %v", rel, err)
			return nil
		}
		if string(out) != string(raw) {
			t.Errorf("%s: round-trip not byte-faithful\n--- want ---\n%q\n--- got ---\n%q", rel, raw, out)
			return nil
		}
		checked++
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if checked == 0 {
		t.Fatal("no golden concepts checked; fixtures missing?")
	}
	t.Logf("byte-faithful round-trip verified on %d golden concepts", checked)
}

func TestParseConceptPreservesOrderAndTrust(t *testing.T) {
	raw := []byte("---\n" +
		"type: BigQuery Table\n" +
		"title: Orders\n" +
		"description: One row per order.\n" +
		"tags:\n" +
		"- sales\n" +
		"- orders\n" +
		"generated:\n" +
		"  by: binder/0.1.0\n" +
		"  at: '2026-01-01T00:00:00Z'\n" +
		"sources:\n" +
		"- id: s1\n" +
		"  title: Source One\n" +
		"custom_key: kept\n" +
		"---\n\n# Orders\n\nbody\n")

	c := New()
	con, err := c.ParseConcept("tables/orders.md", raw)
	if err != nil {
		t.Fatal(err)
	}
	if con.ID != "tables/orders" {
		t.Fatalf("ID = %q", con.ID)
	}
	if con.Type != "BigQuery Table" {
		t.Fatalf("Type = %q", con.Type)
	}
	wantOrder := []string{"type", "title", "description", "tags", "generated", "sources", "custom_key"}
	if got := con.Frontmatter.Keys(); !equalStrings(got, wantOrder) {
		t.Fatalf("top-level order = %v, want %v", got, wantOrder)
	}
	if con.Trust.Generated == nil || con.Trust.Generated.By != "binder/0.1.0" {
		t.Fatalf("generated not projected: %+v", con.Trust.Generated)
	}
	if con.Trust.Generated.At != "2026-01-01T00:00:00Z" {
		t.Fatalf("timestamp not kept as string: %q", con.Trust.Generated.At)
	}
	if len(con.Trust.Sources) != 1 || con.Trust.Sources[0].ID != "s1" {
		t.Fatalf("sources not projected: %+v", con.Trust.Sources)
	}
	if v, _ := con.Frontmatter.Get("custom_key"); v != "kept" {
		t.Fatalf("unknown key dropped: %v", v)
	}
}

func TestParseConceptErrors(t *testing.T) {
	c := New()
	cases := map[string][]byte{
		"no frontmatter": []byte("# Just markdown\n"),
		"unterminated":   []byte("---\ntype: Note\nno closing fence\n"),
		"invalid yaml":   []byte("---\ntype: [unterminated\n---\n"),
		"not a mapping":  []byte("---\n- just\n- a list\n---\n"),
	}
	for name, raw := range cases {
		if _, err := c.ParseConcept("x.md", raw); err == nil {
			t.Errorf("%s: expected error, got nil", name)
		}
	}
}

func TestParseConceptCyclicAliasDoesNotStackOverflow(t *testing.T) {
	c := New()
	// Issue #198: a self-referential YAML anchor must be rejected cleanly as a
	// frontmatter parse error rather than recursing infinitely in nodeToValue.
	cyclicCases := map[string]string{
		"cyclic_mapping":  "---\na: &x\n  b: *x\n---\n\n# Doc\n",
		"cyclic_sequence": "---\na: &x\n  - *x\n---\n\n# Doc\n",
	}
	for name, raw := range cyclicCases {
		t.Run(name, func(t *testing.T) {
			if _, err := c.ParseConcept("x.md", []byte(raw)); err == nil {
				t.Fatalf("ParseConcept(%q) = nil, want cyclic alias error", name)
			} else if !strings.Contains(err.Error(), "contains itself") {
				t.Errorf("ParseConcept(%q) error = %q, want substring 'contains itself'", name, err.Error())
			}
		})
	}

	// Non-cyclic (diamond/repeated) alias must still succeed.
	diamond := "---\ntype: Note\nbase: &b\n  k: v\nfirst: *b\nsecond: *b\n---\n\n# Doc\n"
	con, err := c.ParseConcept("ok.md", []byte(diamond))
	if err != nil {
		t.Fatalf("non-cyclic shared alias should parse cleanly, got: %v", err)
	}
	first, _ := con.Frontmatter.Get("first")
	second, _ := con.Frontmatter.Get("second")
	if m1, ok := first.(map[string]any); !ok || m1["k"] != "v" {
		t.Errorf("first alias = %#v, want map[k:v]", first)
	}
	if m2, ok := second.(map[string]any); !ok || m2["k"] != "v" {
		t.Errorf("second alias = %#v, want map[k:v]", second)
	}
}

func TestParseDuplicateKeysAndNestingDepth(t *testing.T) {
	c := New()

	// Top-level duplicate key must be rejected with E007-class error and file line.
	topDup := "---\ntype: Note\ntitle: First\ntitle: Second\n---\n\n# Doc\n"
	if _, err := c.ParseConcept("dup.md", []byte(topDup)); err == nil {
		t.Fatal("top-level duplicate key should fail ParseConcept")
	} else if !strings.Contains(err.Error(), `duplicate key "title"`) || !strings.Contains(err.Error(), "line 4") {
		t.Errorf("top-level duplicate key error = %q, want duplicate key \"title\" at line 4", err.Error())
	}

	// Nested mapping duplicate key must also be rejected (prevents verified/generated shadowing).
	nestedDup := "---\ntype: Note\ngenerated:\n  by: tool/1.0\n  by: evil/1.0\n---\n\n# Doc\n"
	if _, err := c.ParseConcept("nested.md", []byte(nestedDup)); err == nil {
		t.Fatal("nested duplicate key should fail ParseConcept")
	} else if !strings.Contains(err.Error(), `duplicate key "by"`) {
		t.Errorf("nested duplicate key error = %q, want duplicate key \"by\"", err.Error())
	}

	// Excessive nesting depth must be rejected cleanly without stack overflow.
	var sb strings.Builder
	sb.WriteString("---\ntype: Note\ndeep: ")
	for range 80 {
		sb.WriteString("[")
	}
	sb.WriteString("1")
	for range 80 {
		sb.WriteString("]")
	}
	sb.WriteString("\n---\n\n# Doc\n")
	if _, err := c.ParseConcept("deep.md", []byte(sb.String())); err == nil {
		t.Fatal("80-deep nested YAML should fail ParseConcept with nesting depth error")
	} else if !strings.Contains(err.Error(), "nesting depth") {
		t.Errorf("deep nesting error = %q, want substring 'nesting depth'", err.Error())
	}

	// Reasonable nesting (depth 8) succeeds cleanly.
	okNested := "---\ntype: Note\nmeta:\n  a:\n    b:\n      c:\n        d: ok\n---\n\n# Doc\n"
	if _, err := c.ParseConcept("ok.md", []byte(okNested)); err != nil {
		t.Fatalf("reasonable nested YAML should succeed, got: %v", err)
	}

	// Non-cyclic exponential alias DAG ("billion laughs") must be rejected by
	// maxYAMLExpandedNodes even when well under maxYAMLNestingDepth.
	aliasBomb := "---\ntype: Note\n" +
		"a: &a [1, 2, 3, 4]\n" +
		"b: &b [*a, *a, *a, *a]\n" +
		"c: &c [*b, *b, *b, *b]\n" +
		"d: &d [*c, *c, *c, *c]\n" +
		"e: &e [*d, *d, *d, *d]\n" +
		"f: &f [*e, *e, *e, *e]\n" +
		"g: &g [*f, *f, *f, *f]\n" +
		"h: &h [*g, *g, *g, *g]\n" +
		"i: [*h, *h, *h, *h]\n" +
		"---\n\n# Doc\n"
	if _, err := c.ParseConcept("bomb.md", []byte(aliasBomb)); err == nil {
		t.Fatal("exponential YAML alias bomb should fail ParseConcept")
	} else if !strings.Contains(err.Error(), "expanded node count") {
		t.Errorf("alias bomb error = %q, want substring 'expanded node count'", err.Error())
	}

	// Non-scalar mapping keys must be rejected cleanly instead of colliding on "".
	nonScalarKey := "---\ntype: Note\n[a, b]: 1\n---\n\n# Doc\n"
	if _, err := c.ParseConcept("nonscalar.md", []byte(nonScalarKey)); err == nil {
		t.Fatal("non-scalar mapping key should fail ParseConcept")
	} else if !strings.Contains(err.Error(), "non-scalar mapping key") {
		t.Errorf("non-scalar key error = %q, want substring 'non-scalar mapping key'", err.Error())
	}
}

func TestSerializeNestedOrderedMapAndForeignNodeGuard(t *testing.T) {
	c := New()
	nested := okfrules.NewOrderedMap()
	nested.Set("zeta", "last-alpha-first-order")
	nested.Set("alpha", "first-alpha-second-order")

	item := okfrules.NewOrderedMap()
	item.Set("type", "exactMatch")
	item.Set("target", "/soc/15-1252.md")
	item.Set("props", nested)

	fm := okfrules.NewOrderedMap()
	fm.Set("type", "Note")
	fm.Set("relations", []any{item})

	con := &okf.Concept{ID: "ord", RelPath: "ord.md", Type: "Note", Frontmatter: fm, Body: "Body\n"}
	out, err := c.Serialize(con)
	if err != nil {
		t.Fatalf("Serialize nested OrderedMap: %v", err)
	}
	got := string(out)
	zIdx := strings.Index(got, "zeta:")
	aIdx := strings.Index(got, "alpha:")
	if zIdx < 0 || aIdx < 0 || zIdx > aIdx {
		t.Errorf("nested OrderedMap key order not preserved:\n%s", got)
	}
	tIdx := strings.Index(got, "type: exactMatch")
	tgtIdx := strings.Index(got, "target: /soc/15-1252.md")
	pIdx := strings.Index(got, "props:")
	if tIdx < 0 || tgtIdx < 0 || pIdx < 0 || !(tIdx < tgtIdx && tgtIdx < pIdx) {
		t.Errorf("list-item OrderedMap key order not preserved:\n%s", got)
	}

	// Native *go.yaml.in/yaml/v3.Node must NOT be flagged as foreign.
	if _, foreign := foreignYAMLNodeType(&yaml.Node{Kind: yaml.ScalarNode, Value: "ok"}); foreign {
		t.Error("native *yaml.Node should not be flagged as foreign")
	}
	// Foreign yaml.Node package paths (both upstream and google3) must be detected.
	for _, pkg := range []string{"gopkg.in/yaml.v3", "google3/third_party/golang/gopkg_in/yaml/v3/yaml"} {
		if !isForeignYAMLNodeMeta(pkg, "Node", reflect.Struct) {
			t.Errorf("expected foreign YAML Node detection for pkg %q", pkg)
		}
	}
}

func TestSerializeSynthesisedFrontmatter(t *testing.T) {
	// A concept the converter built from plain markdown: no OriginalFrontmatter,
	// so Serialize canonically encodes, top-level order preserved.
	fm := okfrules.NewOrderedMap()
	fm.Set("type", "Note")
	fm.Set("title", "Hello")
	fm.Set("generated", map[string]any{"by": "binder/0.1.0", "at": "2026-01-01T00:00:00Z"})
	con := &okf.Concept{ID: "hello", RelPath: "hello.md", Type: "Note", Frontmatter: fm, Body: "# Hello\n"}

	out, err := New().Serialize(con)
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	// Deterministic and re-parseable.
	reparsed, err := New().ParseConcept("hello.md", out)
	if err != nil {
		t.Fatalf("serialized output does not re-parse: %v", err)
	}
	if !equalStrings(reparsed.Frontmatter.Keys(), []string{"type", "title", "generated"}) {
		t.Fatalf("top-level order not preserved on encode: %v", reparsed.Frontmatter.Keys())
	}
	if !strings.HasPrefix(got, "---\ntype: Note\ntitle: Hello\n") {
		t.Fatalf("unexpected canonical encoding:\n%s", got)
	}
	if !strings.Contains(got, "---\n\n# Hello\n") {
		t.Fatalf("body spacing wrong:\n%s", got)
	}
}

func TestSerializeIsIdempotent(t *testing.T) {
	fm := okfrules.NewOrderedMap()
	fm.Set("type", "Note")
	fm.Set("generated", map[string]any{"by": "binder/0.1.0", "at": "2026-01-01T00:00:00Z"})
	con := &okf.Concept{ID: "x", RelPath: "x.md", Type: "Note", Frontmatter: fm, Body: "body\n"}
	c := New()
	first, _ := c.Serialize(con)
	reparsed, err := c.ParseConcept("x.md", first)
	if err != nil {
		t.Fatal(err)
	}
	second, _ := c.Serialize(reparsed)
	if string(first) != string(second) {
		t.Fatalf("serialize not idempotent:\n%q\nvs\n%q", first, second)
	}
}

func TestConceptIDAndReserved(t *testing.T) {
	c := New()
	if id, ok := c.ConceptIDFromRel("tables/orders.md"); !ok || id != "tables/orders" {
		t.Fatalf("ConceptIDFromRel = %q,%v", id, ok)
	}
	if _, ok := c.ConceptIDFromRel("index.md"); ok {
		t.Fatal("index.md must not be a concept")
	}
	if _, ok := c.ConceptIDFromRel("a/../../etc.md"); ok {
		t.Fatal("path traversal must be rejected")
	}
	if !c.IsReservedFile("sub/log.md") || !c.IsReservedFile("index.md") {
		t.Fatal("index.md/log.md must be reserved")
	}
	if c.IsReservedFile("notes.md") {
		t.Fatal("notes.md is not reserved")
	}
	if rel, err := c.RelFromConceptID("tables/orders"); err != nil || rel != "tables/orders.md" {
		t.Fatalf("RelFromConceptID = %q,%v", rel, err)
	}
}

func TestExtractAndResolveLinks(t *testing.T) {
	c := New()
	body := "See [orders](tables/orders.md) and [ext](https://x) and code:\n\n" +
		"```\n[fake](trap.md)\n```\n\ninline `[also](trap.md)` here.\n"
	links := c.ExtractLinks("intro", body)
	// The two links in code (fenced + inline span) must NOT appear.
	for _, l := range links {
		if strings.Contains(l.RawTarget, "trap.md") {
			t.Fatalf("link inside code was extracted: %+v", links)
		}
	}
	var foundOrders bool
	for _, l := range links {
		if l.RawTarget == "tables/orders.md" {
			foundOrders = true
			if !l.Resolved || l.TargetID != "tables/orders" {
				t.Fatalf("orders link should resolve: %+v", l)
			}
		}
	}
	if !foundOrders {
		t.Fatalf("expected orders link, got %+v", links)
	}

	if id, ok := c.ResolveLink("tables/orders", "../intro.md"); !ok || id != "intro" {
		t.Fatalf("parent-relative resolve = %q,%v", id, ok)
	}
	if _, ok := c.ResolveLink("intro", "https://example.com"); ok {
		t.Fatal("external link must not resolve")
	}
	if _, ok := c.ResolveLink("intro", "pic.png"); ok {
		t.Fatal("non-.md link must not resolve")
	}
	for _, reserved := range []string{"index.md", "../index.md", "/index.md", "sub/index.md", "log.md", "../log.md#2026"} {
		if id, ok := c.ResolveLink("tables/orders", reserved); ok {
			t.Fatalf("reserved file link %q must not resolve as a concept ID, got %q", reserved, id)
		}
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
