package review

import (
	"slices"
	"strings"
	"testing"

	"github.com/ghchinoy/binder/internal/okfrules"
	"github.com/ghchinoy/binder/pkg/okf"
)

func TestReviewCountsTypesTiersOrphansUnresolved(t *testing.T) {
	intro := concept("intro", "Note", "Intro", edge("guide"), okf.Link{RawTarget: "missing.md", Resolved: false})
	guide := concept("guide", "Guide", "Guide")
	// human-reviewed, and stale as of the review date.
	guide.Trust = okf.TrustSignals{
		Verified:   []okf.Actorstamp{{By: "human:alice", At: "2026-01-01T00:00:00Z"}},
		StaleAfter: "2026-06-01",
	}
	// machine-confirmed.
	table := concept("orders", "BigQuery Table", "Orders")
	table.Trust = okf.TrustSignals{Verified: []okf.Actorstamp{{By: "binder/0.1.0", At: "2026-01-01T00:00:00Z"}}}
	// attested computation.
	calc := concept("calc", okfrules.AttestedComputationType, "Calc")
	calc.Trust = okf.TrustSignals{Attested: true}

	b := &okf.Bundle{Root: "/b", Concepts: []*okf.Concept{intro, guide, table, calc}}
	r := Review(b, "2026-08-15", nil)

	if r.NumConcepts != 4 {
		t.Fatalf("NumConcepts = %d, want 4", r.NumConcepts)
	}
	if r.ByType["Note"] != 1 || r.ByType["Guide"] != 1 || r.ByType["BigQuery Table"] != 1 {
		t.Errorf("ByType = %v", r.ByType)
	}
	if r.Tiers[okfrules.TierHumanReviewed] != 1 {
		t.Errorf("human-reviewed = %d, want 1", r.Tiers[okfrules.TierHumanReviewed])
	}
	if r.Tiers[okfrules.TierMachineConfirmed] != 1 {
		t.Errorf("machine-confirmed = %d, want 1", r.Tiers[okfrules.TierMachineConfirmed])
	}
	if r.Tiers[okfrules.TierUnverified] != 2 {
		t.Errorf("unverified = %d, want 2 (intro, calc)", r.Tiers[okfrules.TierUnverified])
	}

	// guide has an inbound edge from intro, so it is neither orphan nor entrypoint.
	// intro has outbound (to guide) but no inbound → ENTRYPOINT, not an orphan
	// (issue #24). orders and calc have no edges at all → true ORPHANS.
	orphans := strings.Join(r.Orphans, ",")
	if strings.Contains(orphans, "guide") {
		t.Errorf("guide should not be an orphan (intro links to it): %q", orphans)
	}
	if slices.Contains(r.Orphans, "intro") {
		t.Errorf("intro links out (to guide) so it is an entrypoint, not an orphan: %v", r.Orphans)
	}
	if !slices.Contains(r.Entrypoints, "intro") {
		t.Errorf("Review().Entrypoints = %v, want intro present", r.Entrypoints)
	}
	for _, id := range []string{"orders", "calc"} {
		if !slices.Contains(r.Orphans, id) {
			t.Errorf("Review().Orphans = %v, want %q present", r.Orphans, id)
		}
		if slices.Contains(r.Entrypoints, id) {
			t.Errorf("%q has no edges; it is a true orphan, not an entrypoint: %v", id, r.Entrypoints)
		}
	}

	if !slices.Contains(r.Stale, "guide") {
		t.Errorf("guide should be stale as of 2026-08-15: %v", r.Stale)
	}
	if !slices.Contains(r.Attested, "calc") {
		t.Errorf("calc should be reported attested: %v", r.Attested)
	}
	if len(r.Unresolved) != 1 || r.Unresolved[0].From != "intro" || r.Unresolved[0].RawTarget != "missing.md" {
		t.Errorf("Unresolved = %+v, want one intro->missing.md", r.Unresolved)
	}
}

func TestReviewIgnoresLinksToReservedFiles(t *testing.T) {
	c := concept("tools/binder", "Tool", "binder",
		okf.Link{RawTarget: "../index.md", Text: "bundle index", Resolved: false},
		okf.Link{RawTarget: "/log.md#2026", Text: "changelog", Resolved: false},
		okf.Link{RawTarget: "sub/index.md", Text: "section index", Resolved: false},
	)
	b := &okf.Bundle{Root: "/b", Concepts: []*okf.Concept{c}}
	r := Review(b, "2026-08-15", nil)
	if len(r.Unresolved) != 0 {
		t.Fatalf("links to reserved files (index.md, log.md) must not be unresolved, got %+v", r.Unresolved)
	}
}

func TestReviewStringIsDeterministic(t *testing.T) {
	b := &okf.Bundle{Root: "/b", Concepts: []*okf.Concept{
		concept("b", "Note", "B"),
		concept("a", "Note", "A", edge("b")),
	}}
	s1 := Review(b, "2026-08-15", nil).String()
	s2 := Review(b, "2026-08-15", nil).String()
	if s1 != s2 {
		t.Fatal("review output is not deterministic")
	}
	for _, want := range []string{"binder review", "concepts: 2", "trust tiers:", "orphans", "unresolved links: 0"} {
		if !strings.Contains(s1, want) {
			t.Errorf("review output missing %q:\n%s", want, s1)
		}
	}
}

func TestReviewOnlyReportsBrokenConceptRefs(t *testing.T) {
	c := concept("a", "Note", "A",
		okf.Link{RawTarget: "https://example.com/x", Resolved: false}, // external
		okf.Link{RawTarget: "#section", Resolved: false},              // anchor
		okf.Link{RawTarget: "mailto:x@example.com", Resolved: false},  // mailto
		okf.Link{RawTarget: "assets/logo.png", Resolved: false},       // non-concept file
		okf.Link{RawTarget: "scripts/run.sh", Resolved: false},        // non-concept file
		okf.Link{RawTarget: "missing.md", Resolved: false},            // the only broken concept ref
		okf.Link{RawTarget: "gone.md#h", Resolved: false},             // broken concept ref w/ fragment
	)
	b := &okf.Bundle{Root: "/b", Concepts: []*okf.Concept{c}}
	r := Review(b, "2026-08-15", nil)
	if len(r.Unresolved) != 2 {
		t.Fatalf("Unresolved = %+v, want 2 (missing.md, gone.md#h)", r.Unresolved)
	}
	if r.Unresolved[0].RawTarget != "gone.md#h" || r.Unresolved[1].RawTarget != "missing.md" {
		t.Errorf("Unresolved = %+v, want the two .md refs (sorted)", r.Unresolved)
	}
}

func TestReviewReportsResolvedButNonexistentTarget(t *testing.T) {
	// The codec optimistically marks an in-bundle .md link resolved even if the
	// target concept does not exist; review must catch it via existence check.
	c := concept("a", "Note", "A", okf.Link{TargetID: "ghost", RawTarget: "ghost.md", Resolved: true})
	b := &okf.Bundle{Root: "/b", Concepts: []*okf.Concept{c}}
	r := Review(b, "2026-08-15", nil)
	if len(r.Unresolved) != 1 || r.Unresolved[0].RawTarget != "ghost.md" {
		t.Errorf("Unresolved = %+v, want ghost.md (resolved shape, no such concept)", r.Unresolved)
	}
}

func TestReviewDetectsRecoveredFrontmatterBody(t *testing.T) {
	// NOTE (#161): this test exercises ONLY the persisted-marker source of the
	// unparsed_frontmatter disclosure. It is deliberately BLIND to the I-2 defect
	// it superficially resembles: it builds concepts in memory and stamps
	// okfrules.MarkRecovered by hand, so it never puts a genuinely-unparseable file on
	// disk and never goes through bundle.Load — the exact path where the defect
	// lived (Load dropped the file, so it never reached review at all). Keep this
	// test for what it does prove (marker-driven reporting is uniform and does not
	// false-positive on a thematic-break body), but the end-to-end regression is
	// covered by TestReviewDiscloseUnparsedFromBundleField below and by the
	// cmd-level TestReviewStrictGatesOnUnparseableConcept — do NOT trust this one
	// to guard the load-time drop.

	// Recovery is reported from the persisted marker `binder convert` stamps, NOT
	// from body shape — so it is uniform across recovery kinds and never fires on a
	// clean file whose body merely opens with a "---" rule and a colon-bearing line.

	// Closed fence with invalid YAML (recovered as body): body kept verbatim + marker.
	recovered := concept("bad", "Note", "Bad")
	recovered.Body = "---\ntitle: thing: bad colon\ngoal: x\n---\n\n# Real\nBody.\n"
	okfrules.MarkRecovered(recovered.Frontmatter, "unparseable-frontmatter")
	// UNTERMINATED fence (recovered as body) — same marker, surfaced uniformly.
	unterm := concept("unterm", "Note", "Unterm")
	unterm.Body = "---\ntitle: never closed\ntags: [a, b]\n\n# Heading After\n\nStill body.\n"
	okfrules.MarkRecovered(unterm.Frontmatter, "unparseable-frontmatter")

	clean := concept("ok", "Note", "OK")
	clean.Body = "# OK\n\nJust markdown.\n"
	// FALSE-POSITIVE GUARD: a cleanly-parsed file whose BODY opens with a "---"
	// thematic break followed by a "key:"-looking callout. No marker => must NOT be
	// reported as recovered. A body-shape heuristic would wrongly flag this.
	callout := concept("callout", "Guide", "Deploy")
	callout.Body = "---\n\nWarning: this API is deprecated.\n"

	b := &okf.Bundle{Root: "/b", Concepts: []*okf.Concept{recovered, unterm, clean, callout}}
	r := Review(b, "2026-08-15", nil)
	// Concepts are visited sorted by ID: "bad" then "unterm"; "callout"/"ok" excluded.
	if len(r.UnparsedFrontmatter) != 2 ||
		r.UnparsedFrontmatter[0] != "bad" || r.UnparsedFrontmatter[1] != "unterm" {
		t.Errorf("UnparsedFrontmatter = %v, want [bad unterm] (marker-driven, no false positive)", r.UnparsedFrontmatter)
	}
}

// TestReviewDiscloseUnparsedFromBundleField is the review-side #161 regression
// the blind test above misses: it proves review reports a file the LOADER
// recorded as unparsed (Bundle.Unparsed) even when the concept carries NO
// persisted recovery marker. This is the genuinely-unparseable-file case — the
// file that used to be dropped before it could ever reach review. Before the fix,
// UnparsedFrontmatter was populated ONLY from the marker, so a bundle with an
// Unparsed entry but no marker reported an empty list; this test fails then and
// passes now.
func TestReviewDiscloseUnparsedFromBundleField(t *testing.T) {
	// A recovered concept as the loader produces it: no marker set here, to prove
	// the disclosure does not depend on the marker being present.
	rec := concept("bad", "", "")
	rec.Frontmatter = okfrules.NewOrderedMap() // deliberately unmarked
	b := &okf.Bundle{
		Root:     "/b",
		Concepts: []*okf.Concept{rec},
		Unparsed: []okf.UnparsedConcept{{ID: "bad", RelPath: "bad.md", Err: "invalid frontmatter"}},
	}
	r := Review(b, "2026-08-15", nil)
	if len(r.UnparsedFrontmatter) != 1 || r.UnparsedFrontmatter[0] != "bad" {
		t.Fatalf("UnparsedFrontmatter = %v, want [bad] (from Bundle.Unparsed, marker-independent)", r.UnparsedFrontmatter)
	}
}

// TestReviewUnparsedDedupesMarkerAndField proves a load-time recovery — which is
// BOTH recorded in Bundle.Unparsed AND marker-stamped by the loader — is counted
// exactly once, so --strict's finding count is not inflated by double-reporting.
func TestReviewUnparsedDedupesMarkerAndField(t *testing.T) {
	rec := concept("bad", "", "")
	okfrules.MarkRecovered(rec.Frontmatter, "unparseable-frontmatter")
	b := &okf.Bundle{
		Root:     "/b",
		Concepts: []*okf.Concept{rec},
		Unparsed: []okf.UnparsedConcept{{ID: "bad", RelPath: "bad.md", Err: "invalid frontmatter"}},
	}
	r := Review(b, "2026-08-15", nil)
	if len(r.UnparsedFrontmatter) != 1 || r.UnparsedFrontmatter[0] != "bad" {
		t.Fatalf("UnparsedFrontmatter = %v, want [bad] counted once (marker+field dedup)", r.UnparsedFrontmatter)
	}
}

func TestReviewReportsResidualWikilinkAsUnresolved(t *testing.T) {
	// A [[...]] left in a persisted body is by construction unresolved: convert
	// rewrites resolved wikilinks to markdown links and leaves only broken ones.
	c := concept("a", "Note", "A")
	c.Body = "# A\n\nSee [[Nonexistent Topic]] and [[Other|alias]].\n\n" +
		"In code it is ignored: `[[Not A Link]]`.\n"
	b := &okf.Bundle{Root: "/b", Concepts: []*okf.Concept{c}}
	r := Review(b, "2026-08-15", nil)
	if len(r.Unresolved) != 2 {
		t.Fatalf("Unresolved = %+v, want 2 residual wikilinks", r.Unresolved)
	}
	// Sorted by (from, raw target): [[Nonexistent Topic]] < [[Other]].
	if r.Unresolved[0].RawTarget != "[[Nonexistent Topic]]" || r.Unresolved[1].RawTarget != "[[Other]]" {
		t.Errorf("Unresolved = %+v, want the two residual wikilinks", r.Unresolved)
	}
	if !strings.Contains(r.String(), "unresolved links: 2") {
		t.Errorf("review output should report 2 unresolved links:\n%s", r.String())
	}
}

func TestApplyRequiredTierShortfalls(t *testing.T) {
	unv := concept("calc", "Note", "Calc")
	mc := concept("orders", "BigQuery Table", "Orders")
	mc.Trust = okf.TrustSignals{Verified: []okf.Actorstamp{{By: "binder/0.1.0", At: "2026-01-01T00:00:00Z"}}}
	hr := concept("guide", "Guide", "Guide")
	hr.Trust = okf.TrustSignals{Verified: []okf.Actorstamp{{By: "human:alice", At: "2026-01-01T00:00:00Z"}}}

	b := &okf.Bundle{Root: "/b", Concepts: []*okf.Concept{unv, mc, hr}}
	r := Review(b, "2026-08-15", nil)
	r.ApplyRequiredTier(b, okfrules.TierHumanReviewed)

	if r.RequiredTier != okfrules.TierHumanReviewed {
		t.Fatalf("RequiredTier = %q, want %q", r.RequiredTier, okfrules.TierHumanReviewed)
	}
	if len(r.BelowRequiredTier) != 2 {
		t.Fatalf("BelowRequiredTier = %+v, want 2 entries (calc, orders)", r.BelowRequiredTier)
	}
	if r.BelowRequiredTier[0].Concept != "calc" || r.BelowRequiredTier[0].Reason != "no verified entry" {
		t.Errorf("BelowRequiredTier[0] = %+v, want calc with 'no verified entry'", r.BelowRequiredTier[0])
	}
	wantOrdersReason := "verified only by non-human actor(s): binder/0.1.0"
	if r.BelowRequiredTier[1].Concept != "orders" || r.BelowRequiredTier[1].Reason != wantOrdersReason {
		t.Errorf("BelowRequiredTier[1] = %+v, want orders with %q", r.BelowRequiredTier[1], wantOrdersReason)
	}
	prose := r.String()
	for _, want := range []string{
		"below required tier (human-reviewed): 2",
		"calc (unverified: no verified entry)",
		"orders (machine-confirmed: verified only by non-human actor(s): binder/0.1.0)",
	} {
		if !strings.Contains(prose, want) {
			t.Errorf("prose missing %q:\n%s", want, prose)
		}
	}
}

func TestReviewHistoricalVerifiedDisclosureAndShortfall(t *testing.T) {
	rewritten := concept("metrics/rev", "Metric", "Revenue")
	rewritten.Trust = okf.TrustSignals{
		Generated: &okf.Actorstamp{By: "reference_agent/gemini-2.5-pro", At: "2026-09-02T10:00:00Z"},
		Verified:  []okf.Actorstamp{{By: "human:alice", At: "2026-08-25T09:00:00Z"}},
	}
	clean := concept("metrics/clean", "Metric", "Clean")
	clean.Trust = okf.TrustSignals{
		Generated: &okf.Actorstamp{By: "reference_agent/gemini-2.5-pro", At: "2026-09-02T10:00:00Z"},
		Verified:  []okf.Actorstamp{{By: "human:alice", At: "2026-09-03T09:00:00Z"}},
	}

	b := &okf.Bundle{Root: "/b", Concepts: []*okf.Concept{rewritten, clean}}
	r := Review(b, "2026-09-10", nil)
	r.ApplyRequiredTier(b, okfrules.TierHumanReviewed)

	if len(r.HistoricalVerified) != 1 || r.HistoricalVerified[0] != "metrics/rev" {
		t.Fatalf("HistoricalVerified = %v, want [metrics/rev]", r.HistoricalVerified)
	}
	if len(r.BelowRequiredTier) != 1 || r.BelowRequiredTier[0].Concept != "metrics/rev" {
		t.Fatalf("BelowRequiredTier = %+v, want [metrics/rev]", r.BelowRequiredTier)
	}
	if !strings.Contains(r.BelowRequiredTier[0].Reason, "predate generated.at") {
		t.Errorf("shortfall reason = %q, want message mentioning predate generated.at", r.BelowRequiredTier[0].Reason)
	}

	// Negative control: clean bundle omits HistoricalVerified.
	rClean := Review(&okf.Bundle{Root: "/b", Concepts: []*okf.Concept{clean}}, "2026-09-10", nil)
	if len(rClean.HistoricalVerified) != 0 {
		t.Errorf("clean bundle reported HistoricalVerified = %v, want empty", rClean.HistoricalVerified)
	}
}

// concept is a tiny helper to build a concept with a title and links.
func concept(id, typ, title string, links ...okf.Link) *okf.Concept {
	fm := okfrules.NewOrderedMap()
	if title != "" {
		fm.Set("title", title)
	}
	return &okf.Concept{ID: id, RelPath: id + ".md", Type: typ, Frontmatter: fm, Links: links}
}

func edge(to string) okf.Link {
	return okf.Link{TargetID: to, RawTarget: to, Resolved: true}
}
