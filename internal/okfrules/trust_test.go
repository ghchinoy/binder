package okfrules

import (
	"testing"

	"github.com/ghchinoy/binder/pkg/okf"
)

func fmFrom(pairs ...any) *okf.OrderedMap {
	m := NewOrderedMap()
	for i := 0; i+1 < len(pairs); i += 2 {
		m.Set(pairs[i].(string), pairs[i+1])
	}
	return m
}

func TestProjectTrustBareVerifiedMappingBecomesList(t *testing.T) {
	// Spec §5.2 / §11: a bare { by, at } mapping MUST be treated as a one-element list.
	fm := fmFrom("verified", map[string]any{"by": "human:alice", "at": "2026-01-01T00:00:00Z"})
	ts := ProjectTrust(fm, "Metric")
	if len(ts.Verified) != 1 {
		t.Fatalf("bare verified mapping should normalize to 1-element list, got %d", len(ts.Verified))
	}
	if ts.Verified[0].By != "human:alice" {
		t.Fatalf("unexpected verifier: %+v", ts.Verified[0])
	}
}

func TestProjectTrustVerifiedList(t *testing.T) {
	fm := fmFrom("verified", []any{
		map[string]any{"by": "human:alice", "at": "2026-01-01T00:00:00Z"},
		map[string]any{"by": "process:nightly", "at": "2026-01-02T00:00:00Z"},
	})
	ts := ProjectTrust(fm, "Metric")
	if len(ts.Verified) != 2 {
		t.Fatalf("want 2 verifiers, got %d", len(ts.Verified))
	}
}

func TestProjectTrustGeneratedAndSources(t *testing.T) {
	fm := fmFrom(
		"generated", map[string]any{"by": "binder/0.1.0", "at": "2026-01-01T00:00:00Z"},
		"status", "draft",
		"stale_after", "2026-09-23",
		"sources", []any{map[string]any{"id": "s1", "resource": "https://x", "title": "T", "author": "team:a"}},
	)
	ts := ProjectTrust(fm, "Note")
	if ts.Generated == nil || ts.Generated.By != "binder/0.1.0" {
		t.Fatalf("generated not projected: %+v", ts.Generated)
	}
	if ts.Status != "draft" || ts.StaleAfter != "2026-09-23" {
		t.Fatalf("status/stale_after not projected: %q %q", ts.Status, ts.StaleAfter)
	}
	if len(ts.Sources) != 1 || ts.Sources[0].ID != "s1" || ts.Sources[0].Author != "team:a" {
		t.Fatalf("sources not projected: %+v", ts.Sources)
	}
}

func TestTrustTier(t *testing.T) {
	const at = "2026-06-01T00:00:00Z"
	cases := []struct {
		name string
		fm   *okf.OrderedMap
		want Tier
	}{
		{"no verified", NewOrderedMap(), TierUnverified},
		{"machine only", fmFrom("verified", []any{map[string]any{"by": "process:nightly", "at": at}}), TierMachineConfirmed},
		{"agent only", fmFrom("verified", []any{map[string]any{"by": "reference_agent/gemini", "at": at}}), TierMachineConfirmed},
		{"team only (non-human per §7)", fmFrom("verified", []any{map[string]any{"by": "team:finance", "at": at}}), TierMachineConfirmed},
		{"has human", fmFrom("verified", []any{
			map[string]any{"by": "process:nightly", "at": at},
			map[string]any{"by": "human:alice", "at": at},
		}), TierHumanReviewed},
		{"bare human mapping", fmFrom("verified", map[string]any{"by": "human:alice", "at": at}), TierHumanReviewed},
		// OKF v0.3 §5.2/§5.3: missing 'at' is ignored; historical human review predating generated.at does not elevate active tier.
		{"missing at ignored (§5.2)", fmFrom("verified", map[string]any{"by": "human:alice"}), TierUnverified},
		{"historical human + current process -> machine-confirmed (§5.3)", fmFrom(
			"generated", map[string]any{"by": "reference_agent/gemini-2.5-pro", "at": "2026-09-02T10:00:00Z"},
			"verified", []any{
				map[string]any{"by": "human:jsmith", "at": "2026-08-25T09:00:00Z"},
				map[string]any{"by": "process:finance-nightly", "at": "2026-09-03T02:00:00Z"},
			},
		), TierMachineConfirmed},
		{"only historical human -> unverified (§5.3)", fmFrom(
			"generated", map[string]any{"by": "reference_agent/gemini-2.5-pro", "at": "2026-09-02T10:00:00Z"},
			"verified", []any{
				map[string]any{"by": "human:jsmith", "at": "2026-08-25T09:00:00Z"},
			},
		), TierUnverified},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &okf.Concept{Trust: ProjectTrust(tc.fm, "Metric")}
			if got := TrustTier(c); got != tc.want {
				t.Fatalf("TrustTier = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestIsStale(t *testing.T) {
	cases := []struct {
		staleAfter string
		today      string
		want       bool
	}{
		{"", "2026-12-31", false},                                   // no stale_after ⇒ never stale
		{"2026-09-23", "2026-09-22", false},                         // before (bare date)
		{"2026-09-23", "2026-09-23", true},                          // on the day (today >= stale_after)
		{"2026-09-23", "2026-09-24", true},                          // after
		{"2026-09-23T00:00:00Z", "2026-09-22", false},               // before (RFC 3339 datetime)
		{"2026-09-23T00:00:00Z", "2026-09-23", true},                // at UTC midnight boundary
		{"2026-09-23T14:30:00+00:00", "2026-09-23", false},          // after UTC midnight on same day
		{"2026-09-23T14:30:00+00:00", "2026-09-23T14:30:00Z", true}, // exact instant match
		{"2026-09-23T00:00:00Z", "2026-09-24", true},                // after (RFC 3339 datetime)
		{"TBD", "2026-09-23", true},                                 // unparseable fails closed (v0.3 §5.5)
		{"2026-09-24T12:00:00", "2026-09-23", true},                 // offset-less datetime fails closed (v0.3 §5)
	}
	for _, tc := range cases {
		c := &okf.Concept{Trust: okf.TrustSignals{StaleAfter: tc.staleAfter}}
		if got := IsStale(c, tc.today); got != tc.want {
			t.Fatalf("IsStale(%q, today=%q) = %v, want %v", tc.staleAfter, tc.today, got, tc.want)
		}
	}
}

func TestValidateTrustIsAdvisoryOnly(t *testing.T) {
	fm := fmFrom(
		"type", AttestedComputationType,
		"generated", map[string]any{"at": "2026-01-01T00:00:00Z"}, // missing by
		"verified", []any{map[string]any{"at": "2026-01-01T00:00:00Z"}}, // missing by
		// no runtime on an Attested Computation
	)
	c := &okf.Concept{ID: "c", Type: AttestedComputationType, Frontmatter: fm, Trust: ProjectTrust(fm, AttestedComputationType)}
	findings := ValidateTrust(c, okf.DefaultSpecVersion)
	if len(findings) == 0 {
		t.Fatal("expected advisory findings")
	}
	for _, f := range findings {
		if f.Severity != SeverityAdvisory {
			t.Fatalf("ValidateTrust must only emit advisories, got %q: %s", f.Severity, f.Message)
		}
	}
}

func TestValidateTrustCleanConcept(t *testing.T) {
	fm := fmFrom(
		"type", "Note",
		"generated", map[string]any{"by": "binder/0.1.0", "at": "2026-01-01T00:00:00Z"},
		"verified", []any{map[string]any{"by": "human:alice", "at": "2026-02-01T09:00:00Z"}},
		"status", "stable",
		"stale_after", "2027-01-01",
		"sources", []any{map[string]any{
			"id": "s1", "resource": "https://x", "author": "team:finance", "last_modified": "2026-06-15",
		}},
		"usage_window", map[string]any{"from": "2026-06-01", "to": "2026-06-30"},
	)
	c := &okf.Concept{ID: "c", Type: "Note", Frontmatter: fm, Trust: ProjectTrust(fm, "Note")}
	if findings := ValidateTrust(c, okf.DefaultSpecVersion); len(findings) != 0 {
		t.Fatalf("expected no findings on a well-formed concept, got %v", findings)
	}

	// Upstream OKF PR #6 unified timestamp-valued keys to ISO 8601 datetimes with
	// explicit UTC offsets (e.g. 2026-09-23T00:00:00Z). Both forms must validate
	// cleanly with zero advisories.
	fmDT := fmFrom(
		"type", "Note",
		"generated", map[string]any{"by": "binder/0.1.0", "at": "2026-01-01T00:00:00Z"},
		"verified", []any{map[string]any{"by": "human:alice", "at": "2026-02-01T09:00:00Z"}},
		"status", "stable",
		"stale_after", "2027-01-01T00:00:00Z",
		"sources", []any{map[string]any{
			"id": "s1", "resource": "https://x", "author": "team:finance", "last_modified": "2026-06-15T00:00:00Z",
		}},
		"usage_window", map[string]any{"from": "2026-06-01T00:00:00Z", "to": "2026-06-30T00:00:00Z"},
	)
	cDT := &okf.Concept{ID: "c-dt", Type: "Note", Frontmatter: fmDT, Trust: ProjectTrust(fmDT, "Note")}
	if findings := ValidateTrust(cDT, okf.DefaultSpecVersion); len(findings) != 0 {
		t.Fatalf("expected no findings on an ISO 8601 datetime concept, got %v", findings)
	}
}

func TestIsValidISODateTime(t *testing.T) {
	if !isValidISODateTime("2026-06-30T14:00:00Z") {
		t.Error("RFC3339 datetime should be valid")
	}
	if !isValidISODateTime("2026-06-30") {
		t.Error("date-only content stamp should be tolerated as a datetime")
	}
	if isValidISODateTime("2026-06-30T14:00:00") {
		t.Error("offset-less datetime must be rejected per OKF v0.3 §5")
	}
	if isValidISODateTime("yesterday") {
		t.Error("garbage datetime should be invalid")
	}
}

func TestV03ValidateTrustAttestedSupersededSourcesAndActors(t *testing.T) {
	// Single-item bare mapping sources coercion (§11.2).
	singleSrcFM := fmFrom("type", "Metric", "sources", map[string]any{"id": "s1", "resource": "https://example.com"})
	ts := ProjectTrust(singleSrcFM, "Metric")
	if len(ts.Sources) != 1 || ts.Sources[0].ID != "s1" {
		t.Fatalf("bare single-mapping sources not coerced to 1-element list: %+v", ts.Sources)
	}

	// Custom lowercase <scheme>:<id> actors valid (§7); uppercase near-miss invalid.
	if !okf.IsValidActor("service:billing") {
		t.Error("custom lowercase scheme 'service:billing' must be valid per OKF v0.3 §7")
	}
	if okf.IsValidActor("Human:bob") {
		t.Error("uppercase near-miss scheme 'Human:bob' must be invalid")
	}

	// superseded_by on non-deprecated concept advises (§5.4).
	supFM := fmFrom("type", "Metric", "status", "stable", "superseded_by", "/metrics/new.md")
	supC := &okf.Concept{ID: "m", Type: "Metric", Frontmatter: supFM, Trust: ProjectTrust(supFM, "Metric")}
	var supJoined string
	for _, f := range ValidateTrust(supC, SpecV03) {
		supJoined += f.Message + "\n"
	}
	if !contains(supJoined, "superseded_by") {
		t.Errorf("expected superseded_by advisory on stable concept, got:\n%s", supJoined)
	}

	// Malformed Attested Computation advisories (§10.2 / §10.3): map-shaped
	// parameters, scalar executor/attester, and missing # Computation heading.
	attFM := fmFrom(
		"type", AttestedComputationType,
		"runtime", "bigquery",
		"parameters", map[string]any{"horizon": "3.5"},
		"executor", "process:sql-runner",
		"attester", "process:sql-attester",
	)
	attC := &okf.Concept{
		ID:          "comp/bad",
		Type:        AttestedComputationType,
		Frontmatter: attFM,
		Body:        "# Definition\n\nSELECT 1\n",
		Trust:       ProjectTrust(attFM, AttestedComputationType),
	}
	if attC.Trust.Attested {
		t.Error("scalar attester must not satisfy Trust.Attested (spec §10.2)")
	}
	var attJoined string
	for _, f := range ValidateTrust(attC, SpecV03) {
		attJoined += f.Message + "\n"
	}
	for _, want := range []string{
		"'attester' must be a mapping",
		"'executor' must be a mapping",
		"parameters must be a list",
		"# Computation",
	} {
		if !contains(attJoined, want) {
			t.Errorf("missing Attested Computation advisory %q; got:\n%s", want, attJoined)
		}
	}

	// Missing executor.receipt triggers §10.2 advisory (parity with upstream validate.py W114).
	noReceiptFM := fmFrom(
		"type", AttestedComputationType,
		"runtime", "bigquery",
		"parameters", []any{map[string]any{"name": "year", "type": "integer", "required": true}},
		"executor", map[string]any{"resource": "/skills/run-bq.md"},
		"attester", map[string]any{"resource": "/attesters/sql.py"},
	)
	noReceiptC := &okf.Concept{
		ID:          "comp/no-receipt",
		Type:        AttestedComputationType,
		Frontmatter: noReceiptFM,
		Body:        "# Computation\n\n```sql\nSELECT 1\n```\n",
		Trust:       ProjectTrust(noReceiptFM, AttestedComputationType),
	}
	var nrJoined string
	for _, f := range ValidateTrust(noReceiptC, SpecV03) {
		nrJoined += f.Message + "\n"
	}
	if !contains(nrJoined, "executor.receipt") {
		t.Errorf("expected executor.receipt advisory when receipt is absent, got:\n%s", nrJoined)
	}

	// Positive control: fully valid v0.3 Attested Computation produces 0 advisories.
	goodAttFM := fmFrom(
		"type", AttestedComputationType,
		"runtime", "bigquery",
		"parameters", []any{map[string]any{"name": "year", "type": "integer", "required": true}},
		"executor", map[string]any{"resource": "/skills/run-bq.md", "receipt": []any{"job_id", "executed_sql", "result"}},
		"attester", map[string]any{"resource": "/attesters/sql.py"},
	)
	goodAttC := &okf.Concept{
		ID:          "comp/good",
		Type:        AttestedComputationType,
		Frontmatter: goodAttFM,
		Body:        "# Computation\n\n```sql\nSELECT 1\n```\n",
		Trust:       ProjectTrust(goodAttFM, AttestedComputationType),
	}
	if !goodAttC.Trust.Attested {
		t.Error("valid Attested Computation must derive Attested=true")
	}
	if got := ValidateTrust(goodAttC, SpecV03); len(got) != 0 {
		t.Errorf("valid Attested Computation produced unexpected advisories: %v", got)
	}

	// Body footnote provenance checks (§5.1, parity with upstream W108):
	// unmatched prose footnote advises; matching sources[].id, fenced code, and
	// inline code spans do not trigger false positives.
	fnFM := fmFrom("type", "Metric", "sources", []any{
		map[string]any{"id": "rev-policy", "resource": "https://example.com/policy"},
	})
	fnC := &okf.Concept{
		ID:          "m/fn",
		Type:        "Metric",
		Frontmatter: fnFM,
		Body: "Recognized revenue [^rev-policy] with typo [^missing-src] and inline `[^code-ignored]`.\n\n" +
			"```markdown\n[^fenced-ignored]\n```\n\n" +
			"[^rev-policy]: Revenue policy\n",
		Trust: ProjectTrust(fnFM, "Metric"),
	}
	fnFindings := ValidateTrust(fnC, SpecV03)
	if len(fnFindings) != 1 || !contains(fnFindings[0].Message, "[^missing-src]") {
		t.Errorf("footnote findings = %+v, want exactly 1 advisory for [^missing-src]", fnFindings)
	}
}

func TestValidateTrustShapeAdvisories(t *testing.T) {
	fm := fmFrom(
		"type", "Metric",
		"generated", map[string]any{"by": "not-an-actor", "at": "whenever"},
		"verified", []any{
			map[string]any{"by": "alice", "at": "2026-01-01T00:00:00Z"},
			map[string]any{"by": "human:bob"}, // missing at (issue #243)
		},
		"status", "wip",
		"stale_after", "31-12-2026",
		"sources", []any{map[string]any{"id": "s1", "author": "somebody", "last_modified": "nope"}}, // missing resource
		"usage_window", map[string]any{"from": "2026-06-01", "to": "later"},
	)
	c := &okf.Concept{ID: "c", Type: "Metric", Frontmatter: fm, Trust: ProjectTrust(fm, "Metric")}
	findings := ValidateTrust(c, okf.DefaultSpecVersion)
	wantSubstrings := []string{
		"generated.by", "generated.at", "verified[0].by", "verified[1] is missing 'at'",
		"status", "stale_after",
		"sources[0] is missing required 'resource'", "sources[0].author", "sources[0].last_modified",
		"usage_window.to",
	}
	joined := ""
	for _, f := range findings {
		if f.Severity != SeverityAdvisory {
			t.Fatalf("all findings must be advisory, got %q", f.Severity)
		}
		joined += f.Message + "\n"
	}
	for _, want := range wantSubstrings {
		if !contains(joined, want) {
			t.Errorf("missing advisory containing %q; got:\n%s", want, joined)
		}
	}
}

func TestParseRequiredTierAndBelowTier(t *testing.T) {
	for _, tc := range []struct {
		in      string
		want    Tier
		wantErr bool
	}{
		{"", "", false},
		{"unverified", TierUnverified, false},
		{"machine-confirmed", TierMachineConfirmed, false},
		{"human-reviewed", TierHumanReviewed, false},
		{"bogus", "", true},
	} {
		got, err := ParseRequiredTier(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("ParseRequiredTier(%q) err = %v, wantErr %v", tc.in, err, tc.wantErr)
		}
		if got != tc.want {
			t.Errorf("ParseRequiredTier(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	if !BelowTier(TierUnverified, TierMachineConfirmed) {
		t.Error("unverified must be below machine-confirmed")
	}
	if !BelowTier(TierMachineConfirmed, TierHumanReviewed) {
		t.Error("machine-confirmed must be below human-reviewed")
	}
	if BelowTier(TierHumanReviewed, TierHumanReviewed) {
		t.Error("human-reviewed must not be below human-reviewed")
	}
	if BelowTier(TierUnverified, TierUnverified) {
		t.Error("unverified must not be below unverified")
	}
	if BelowTier(TierUnverified, "") {
		t.Error("nothing is below an empty required tier")
	}

	// TierShortfallReason distinguishes missing verified entries from non-human actors (#247).
	unv := &okf.Concept{ID: "u"}
	if got := TierShortfallReason(unv, TierMachineConfirmed); got != "no verified entry" {
		t.Errorf("unverified vs machine-confirmed reason = %q, want %q", got, "no verified entry")
	}
	if got := TierShortfallReason(unv, TierUnverified); got != "" {
		t.Errorf("unverified vs unverified reason = %q, want empty", got)
	}

	const at = "2026-06-01T00:00:00Z"
	mc := &okf.Concept{
		ID: "m",
		Trust: okf.TrustSignals{
			Verified: []okf.Actorstamp{{By: "binder/0.8.0", At: at}, {By: "process:nightly", At: at}},
		},
	}
	if got := TierShortfallReason(mc, TierMachineConfirmed); got != "" {
		t.Errorf("machine-confirmed vs machine-confirmed reason = %q, want empty", got)
	}
	wantMC := "verified only by non-human actor(s): binder/0.8.0, process:nightly"
	if got := TierShortfallReason(mc, TierHumanReviewed); got != wantMC {
		t.Errorf("machine-confirmed vs human-reviewed reason = %q, want %q", got, wantMC)
	}

	hr := &okf.Concept{
		ID: "h",
		Trust: okf.TrustSignals{
			Verified: []okf.Actorstamp{{By: "human:alice", At: at}},
		},
	}
	if got := TierShortfallReason(hr, TierHumanReviewed); got != "" {
		t.Errorf("human-reviewed vs human-reviewed reason = %q, want empty", got)
	}

	// Historical verification predating generated.at yields a clear v0.3 shortfall reason.
	hist := &okf.Concept{
		ID: "stale-review",
		Trust: okf.TrustSignals{
			Generated: &okf.Actorstamp{By: "reference_agent/gemini-2.5-pro", At: "2026-09-02T10:00:00Z"},
			Verified:  []okf.Actorstamp{{By: "human:alice", At: "2026-08-25T09:00:00Z"}},
		},
	}
	if got := TierShortfallReason(hist, TierHumanReviewed); !contains(got, "predate generated.at") {
		t.Errorf("historical verification shortfall = %q, want message mentioning predate generated.at", got)
	}
}

func contains(haystack, needle string) bool {
	return len(needle) == 0 || (len(haystack) >= len(needle) && indexOf(haystack, needle) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func TestIsProtectedTrustKey(t *testing.T) {
	// IsProtectedTrustKey agrees with the authoritative okf.ProtectedTrustKeys()
	// slice for every protected key, and never protects a refreshable lifecycle key.
	refreshable := map[string]bool{"status": true, "stale_after": true}
	for _, k := range okf.ProtectedTrustKeys() {
		if !IsProtectedTrustKey(k) {
			t.Errorf("IsProtectedTrustKey(%q) = false, want true", k)
		}
	}
	for k := range refreshable {
		if IsProtectedTrustKey(k) {
			t.Errorf("IsProtectedTrustKey(%q) = true, want false (lifecycle key)", k)
		}
	}
}
