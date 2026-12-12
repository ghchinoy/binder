// Package okfrules holds binder's trust/spec derivation logic and markdown
// helpers over the okf domain model. These are the DEFER/KEEP-INTERNAL
// identifiers from the Phase-2 export trace (packaging/phase2/okf-export-trace.md):
// used across binder's capability packages but deliberately NOT part of the
// narrow published okf surface (design Decision 2 / OQ2). Keeping them here lets
// convert/graph/lint/review/enrich/validate and the native codec share one
// implementation without widening the public okf vocabulary beyond its confirmed
// MUST list.
package okfrules

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/ghchinoy/binder/pkg/okf"
)

// Trust logic is binder-owned (factile has none). These functions are pure
// projections/derivations over Frontmatter and are identical regardless of which
// Codec parsed the concept (design-v2 §2.3/§3).

// Tier is a derived trust level (spec §5.3). It is never stored, only computed.
type Tier string

const (
	TierUnverified       Tier = "unverified"
	TierMachineConfirmed Tier = "machine-confirmed"
	TierHumanReviewed    Tier = "human-reviewed"
)

// Severity classifies a validation Finding.
type Severity string

const (
	// SeverityError marks a hard conformance violation (spec §11.1).
	SeverityError Severity = "error"
	// SeverityAdvisory marks trust/lifecycle well-formedness guidance that MUST
	// NOT reject a bundle (spec §11).
	SeverityAdvisory Severity = "advisory"
)

// Finding is one validation result.
type Finding struct {
	ConceptID string   `json:"concept_id"`
	Severity  Severity `json:"severity"`
	// Code is a structured upstream-aligned OKF finding code (e.g. E002–E007,
	// W101–W124, I205; matching open-knowledge-format okf-generate validate.py).
	Code string `json:"code,omitempty"`
	// Line is the 1-based line number in the file where the finding occurs
	// (1 for frontmatter-level findings; exact line for body footnotes,
	// duplicate YAML keys, and log.md date headings).
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
}

func (f Finding) String() string {
	id := f.ConceptID
	if id == "" {
		id = "<bundle>"
	}
	loc := id
	if f.Line > 0 {
		loc = fmt.Sprintf("%s:%d", id, f.Line)
	}
	if f.Code != "" {
		return fmt.Sprintf("[%s %s] %s: %s", f.Severity, f.Code, loc, f.Message)
	}
	return fmt.Sprintf("[%s] %s: %s", f.Severity, loc, f.Message)
}

// AttestedComputationType is the concept type carrying a sanctioned computation (spec §10).
const AttestedComputationType = "Attested Computation"

// Supported OKF spec revision tokens (kept in internal/okfrules so pkg/okf's
// published MUST surface stays narrow).
const (
	SpecV02 okf.SpecVersion = "0.2"
	SpecV03 okf.SpecVersion = "0.3"
)

// CompareSpecVersion compares two OKF "major.minor" spec versions, returning
// -1 if a < b, 0 if a == b, or 1 if a > b.
func CompareSpecVersion(a, b okf.SpecVersion) int {
	pa := parseMajorMinor(string(a))
	pb := parseMajorMinor(string(b))
	if pa[0] != pb[0] {
		if pa[0] < pb[0] {
			return -1
		}
		return 1
	}
	if pa[1] < pb[1] {
		return -1
	}
	if pa[1] > pb[1] {
		return 1
	}
	return 0
}

func parseMajorMinor(v string) [2]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	parts := strings.SplitN(v, ".", 3)
	var out [2]int
	if len(parts) > 0 {
		fmt.Sscanf(parts[0], "%d", &out[0])
	}
	if len(parts) > 1 {
		fmt.Sscanf(parts[1], "%d", &out[1])
	}
	return out
}

// IsProtectedTrustKey reports whether key is a trust/attestation-carrying key
// that --overwrite-keys must refuse (see okf.ProtectedTrustKeys).
func IsProtectedTrustKey(key string) bool {
	for _, k := range okf.ProtectedTrustKeys() {
		if k == key {
			return true
		}
	}
	return false
}

// ProjectTrust derives a typed TrustSignals view from frontmatter. It never
// mutates fm and never fails: malformed families project to whatever can be read
// and are reported (advisory) by ValidateTrust, never rejected.
func ProjectTrust(fm *okf.OrderedMap, conceptType string) okf.TrustSignals {
	ts := okf.TrustSignals{
		Status:       asString(mapGet(fm, "status")),
		SupersededBy: asString(mapGet(fm, "superseded_by")),
		StaleAfter:   asString(mapGet(fm, "stale_after")),
		Attested:     conceptType == AttestedComputationType && hasAttestedContract(fm),
	}
	if g := asStringMap(mapGet(fm, "generated")); g != nil {
		ts.Generated = &okf.Actorstamp{By: asString(g["by"]), At: asString(g["at"])}
	}
	ts.Verified = projectActorstamps(mapGet(fm, "verified"))
	ts.Sources = projectSources(mapGet(fm, "sources"))
	if w := asStringMap(mapGet(fm, "usage_window")); w != nil {
		ts.UsageWindow = &okf.DateRange{From: asString(w["from"]), To: asString(w["to"])}
	}
	return ts
}

// hasAttestedContract reports whether fm satisfies OKF v0.3 §10.2's minimum
// attestation requirement: non-empty runtime AND an attester mapping with a
// non-empty resource. Consumers MUST NOT show a value as attested without both.
func hasAttestedContract(fm *okf.OrderedMap) bool {
	if fm == nil {
		return false
	}
	if strings.TrimSpace(asString(mapGet(fm, "runtime"))) == "" {
		return false
	}
	att := asStringMap(mapGet(fm, "attester"))
	if att == nil {
		return false
	}
	return strings.TrimSpace(asString(att["resource"])) != ""
}

// CurrentVerifications splits c.Trust.Verified into current events (eligible to
// determine the active trust tier under OKF v0.3 §5.3) and historical events
// (predating generated.at).
//
// Per OKF v0.3 §5.2 & §11.2, each verification event requires BOTH `by` and
// `at` (a valid RFC 3339 timestamp); incomplete or unparseable events are
// ignored for tier derivation. An event is current when its `at` is >=
// `generated.at`, or whenever `generated` (or `generated.at`) is absent.
func CurrentVerifications(c *okf.Concept) (current, historical []okf.Actorstamp) {
	if c == nil || len(c.Trust.Verified) == 0 {
		return nil, nil
	}
	var genTime time.Time
	hasGenTime := false
	if c.Trust.Generated != nil && strings.TrimSpace(c.Trust.Generated.At) != "" {
		if t, ok := ParseOKFTimestamp(c.Trust.Generated.At); ok {
			genTime = t
			hasGenTime = true
		}
	}
	for _, v := range c.Trust.Verified {
		if strings.TrimSpace(v.By) == "" || strings.TrimSpace(v.At) == "" {
			continue
		}
		verTime, ok := ParseOKFTimestamp(v.At)
		if !ok {
			continue
		}
		if hasGenTime && verTime.Before(genTime) {
			historical = append(historical, v)
			continue
		}
		current = append(current, v)
	}
	return current, historical
}

// TrustTier derives the trust tier from a concept's CURRENT verified events
// (OKF v0.3 §5.3). Older verifications predating generated.at are preserved as
// history and do not elevate the active tier.
func TrustTier(c *okf.Concept) Tier {
	current, _ := CurrentVerifications(c)
	if len(current) == 0 {
		return TierUnverified
	}
	for _, v := range current {
		if hasHumanPrefix(v.By) {
			return TierHumanReviewed
		}
	}
	return TierMachineConfirmed
}

// ParseRequiredTier validates a --require-tier value ("unverified",
// "machine-confirmed", or "human-reviewed", or "" for no tier floor;
// issues #243, #247).
func ParseRequiredTier(s string) (Tier, error) {
	s = strings.TrimSpace(s)
	switch Tier(s) {
	case "":
		return "", nil
	case TierUnverified, TierMachineConfirmed, TierHumanReviewed:
		return Tier(s), nil
	default:
		return "", fmt.Errorf("invalid --require-tier %q (want %q, %q, or %q)", s, TierUnverified, TierMachineConfirmed, TierHumanReviewed)
	}
}

// BelowTier reports whether got is strictly below the required minimum tier req
// (unverified < machine-confirmed < human-reviewed). When req is empty, no
// concept is below it.
func BelowTier(got, req Tier) bool {
	return tierRank(got) < tierRank(req)
}

// TierShortfallReason returns a concise human-readable reason explaining why a
// concept fell short of req (issue #247 / OKF v0.3 §5.3), or "" when c meets
// or exceeds req.
func TierShortfallReason(c *okf.Concept, req Tier) string {
	got := TrustTier(c)
	if !BelowTier(got, req) {
		return ""
	}
	if len(c.Trust.Verified) == 0 {
		return "no verified entry"
	}
	current, historical := CurrentVerifications(c)
	if len(current) == 0 {
		if len(historical) > 0 {
			return "no current verification (prior verification(s) predate generated.at)"
		}
		return "verified entry is missing 'by' or valid 'at'"
	}
	var actors []string
	for _, v := range current {
		if strings.TrimSpace(v.By) != "" {
			actors = append(actors, v.By)
		}
	}
	if len(actors) == 0 {
		return "verified entry is missing 'by'"
	}
	return fmt.Sprintf("verified only by non-human actor(s): %s", strings.Join(actors, ", "))
}

func tierRank(t Tier) int {
	switch t {
	case TierHumanReviewed:
		return 2
	case TierMachineConfirmed:
		return 1
	default:
		return 0
	}
}

// IsStale reports whether the concept is stale as of today (RFC 3339 full-date
// YYYY-MM-DD or date-time), i.e. today >= stale_after (OKF v0.3 §5.5).
//
// Per §5, a bare full-date means UTC midnight (00:00:00Z). Per §5.5 / §11.2,
// a concept without stale_after is never stale, and an UNPARSEABLE stale_after
// MUST NOT be treated as fresh (fails closed by returning true).
func IsStale(c *okf.Concept, today string) bool {
	sa := strings.TrimSpace(c.Trust.StaleAfter)
	if sa == "" {
		return false
	}
	saTime, ok := ParseOKFTimestamp(sa)
	if !ok {
		return true // fail closed per OKF v0.3 §5.5
	}
	todayTime, ok := ParseOKFTimestamp(today)
	if !ok {
		return true
	}
	return !todayTime.Before(saTime)
}

// ValidateTrust returns advisory findings about trust-signal well-formedness. It
// NEVER returns an error and NEVER emits SeverityError: absence of any optional
// family is not a violation (spec §11). Every check here is a fidelity/shape
// advisory over already-present values; a missing family is silent.
func ValidateTrust(c *okf.Concept, v okf.SpecVersion) []Finding {
	var out []Finding
	add := func(code string, line int, msg string) {
		out = append(out, Finding{
			ConceptID: c.ID,
			Severity:  SeverityAdvisory,
			Code:      code,
			Line:      line,
			Message:   msg,
		})
	}

	// generated: by REQUIRED (§5.2); by is an actor (§7); at is an RFC 3339 timestamp (§5).
	if c.Trust.Generated != nil {
		if c.Trust.Generated.By == "" {
			add("W102", 1, "generated is present but generated.by is empty (spec §5.2 requires by)")
		} else if !okf.IsValidActor(c.Trust.Generated.By) {
			add("W103", 1, fmt.Sprintf("generated.by %q does not follow the actor convention (spec §7)", c.Trust.Generated.By))
		}
		if c.Trust.Generated.At != "" && !isValidISODateTime(c.Trust.Generated.At) {
			add("W101", 1, fmt.Sprintf("generated.at %q is not an RFC 3339 timestamp or YYYY-MM-DD date (spec §5)", c.Trust.Generated.At))
		}
	}

	// verified[]: by REQUIRED and an actor; at REQUIRED and an RFC 3339 timestamp (§5.2/§5.3/§7).
	for i, ver := range c.Trust.Verified {
		switch {
		case ver.By == "":
			add("W104", 1, fmt.Sprintf("verified[%d] is missing 'by' (spec §5.2)", i))
		case !okf.IsValidActor(ver.By):
			add("W103", 1, fmt.Sprintf("verified[%d].by %q does not follow the actor convention (spec §7)", i, ver.By))
		}
		switch {
		case ver.At == "":
			add("W104", 1, fmt.Sprintf("verified[%d] is missing 'at' (spec §5.2)", i))
		case !isValidISODateTime(ver.At):
			add("W101", 1, fmt.Sprintf("verified[%d].at %q is not an RFC 3339 timestamp or YYYY-MM-DD date (spec §5)", i, ver.At))
		}
	}

	// status: enum draft|stable|deprecated, absent ⇒ stable (§5.4).
	if s := c.Trust.Status; s != "" && s != "draft" && s != "stable" && s != "deprecated" {
		add("W105", 1, fmt.Sprintf("status %q is not one of draft|stable|deprecated (spec §5.4)", s))
	}

	// superseded_by: meaningful only with status: deprecated (§5.4).
	if c.Trust.SupersededBy != "" && c.Trust.Status != "deprecated" {
		add("W123", 1, "superseded_by is set on a concept whose status is not 'deprecated' (spec §5.4)")
	}

	// stale_after: RFC 3339 date-time or full-date YYYY-MM-DD (§5/§5.5).
	if sa := c.Trust.StaleAfter; sa != "" && !isValidISODateTime(sa) {
		add("W101", 1, fmt.Sprintf("stale_after %q is not an RFC 3339 timestamp or YYYY-MM-DD date (spec §5.5)", sa))
	}

	// sources[]: resource REQUIRED within an entry (§5.1); author is an actor;
	// last_modified is an RFC 3339 date-time or YYYY-MM-DD date.
	for i, s := range c.Trust.Sources {
		if s.Resource == "" {
			add("W106", 1, fmt.Sprintf("sources[%d] is missing required 'resource' (spec §5.1)", i))
		}
		if s.Author != "" && !okf.IsValidActor(s.Author) {
			add("W103", 1, fmt.Sprintf("sources[%d].author %q does not follow the actor convention (spec §7)", i, s.Author))
		}
		if s.LastModified != "" && !isValidISODateTime(s.LastModified) {
			add("W101", 1, fmt.Sprintf("sources[%d].last_modified %q is not an RFC 3339 timestamp or YYYY-MM-DD date (spec §5.1)", i, s.LastModified))
		}
	}

	// usage_window: a { from, to } RFC 3339 datetime or date range (§5.1).
	if w := c.Trust.UsageWindow; w != nil {
		if w.From != "" && !isValidISODateTime(w.From) {
			add("W101", 1, fmt.Sprintf("usage_window.from %q is not an RFC 3339 timestamp or YYYY-MM-DD date (spec §5.1)", w.From))
		}
		if w.To != "" && !isValidISODateTime(w.To) {
			add("W101", 1, fmt.Sprintf("usage_window.to %q is not an RFC 3339 timestamp or YYYY-MM-DD date (spec §5.1)", w.To))
		}
	}

	// Attested Computation contract checks (§10.2, §10.3).
	if c.Type == AttestedComputationType {
		validateAttestedComputation(c, add)
	}

	// Body footnote provenance checks (§5.1, parity with upstream validate.py W108):
	// every [^label] in prose (outside fenced code blocks and inline code) should
	// match a sources[].id entry on the same concept.
	validateFootnotes(c, add)

	return out
}

var (
	footnoteLabelRE = regexp.MustCompile(`\[\^([^\]\s]+)\]`)
	inlineCodeRE    = regexp.MustCompile("`[^`]*`")
)

// bodyStartLine estimates the 1-based Markdown line number where c.Body starts
// based on OriginalFrontmatter (opening "---" + frontmatter lines + closing "---").
func bodyStartLine(c *okf.Concept) int {
	if len(c.OriginalFrontmatter) == 0 {
		return 1
	}
	fm := strings.ReplaceAll(string(c.OriginalFrontmatter), "\r\n", "\n")
	// Opening "---\n" (1) + lines in OriginalFrontmatter + closing "---\n" (1).
	// OriginalFrontmatter normally ends with '\n', so Count("\n") equals the
	// number of YAML lines; if not, add 1.
	n := strings.Count(fm, "\n")
	if !strings.HasSuffix(fm, "\n") {
		n++
	}
	return 2 + n + 1
}

func validateFootnotes(c *okf.Concept, add func(string, int, string)) {
	if strings.TrimSpace(c.Body) == "" {
		return
	}
	sourceIDs := make(map[string]bool, len(c.Trust.Sources))
	for _, s := range c.Trust.Sources {
		if id := strings.TrimSpace(s.ID); id != "" {
			sourceIDs[id] = true
		}
	}
	reported := map[string]bool{}
	startLine := bodyStartLine(c)
	lines := strings.Split(strings.ReplaceAll(c.Body, "\r\n", "\n"), "\n")
	inFence := false
	fenceChar := byte(0)
	fenceLen := 0
	for idx, line := range lines {
		trimmed := strings.TrimLeft(line, " \t")
		if len(trimmed) >= 3 && (trimmed[0] == '`' || trimmed[0] == '~') {
			ch := trimmed[0]
			n := 0
			for n < len(trimmed) && trimmed[n] == ch {
				n++
			}
			if !inFence {
				inFence = true
				fenceChar = ch
				fenceLen = n
				continue
			}
			if ch == fenceChar && n >= fenceLen && strings.TrimSpace(trimmed[n:]) == "" {
				inFence = false
				continue
			}
		}
		if inFence {
			continue
		}
		prose := inlineCodeRE.ReplaceAllString(line, "")
		for _, m := range footnoteLabelRE.FindAllStringSubmatch(prose, -1) {
			label := m[1]
			if !sourceIDs[label] && !reported[label] {
				reported[label] = true
				add("W108", startLine+idx, fmt.Sprintf("footnote [^%s] has no sources entry with that id (spec §5.1)", label))
			}
		}
	}
}

func validateAttestedComputation(c *okf.Concept, add func(string, int, string)) {
	fm := c.Frontmatter
	if strings.TrimSpace(asString(mapGet(fm, "runtime"))) == "" {
		add("W111", 1, "Attested Computation is missing required 'runtime' (spec §10.2)")
	}
	if rawAtt, ok := fmGet(fm, "attester"); ok && rawAtt != nil {
		att := asStringMap(rawAtt)
		if att == nil {
			add("W114", 1, "Attested Computation 'attester' must be a mapping with 'resource' (spec §10.2)")
		} else if strings.TrimSpace(asString(att["resource"])) == "" {
			add("W114", 1, "Attested Computation 'attester' is missing 'resource' (spec §10.2)")
		}
	} else {
		add("I205", 1, "Attested Computation is missing 'attester' and cannot be shown as attested (spec §10.2)")
	}
	if rawExec, ok := fmGet(fm, "executor"); ok && rawExec != nil {
		exec := asStringMap(rawExec)
		if exec == nil {
			add("W114", 1, "Attested Computation 'executor' must be a mapping with 'resource' (spec §10.2)")
		} else {
			if strings.TrimSpace(asString(exec["resource"])) == "" {
				add("W114", 1, "Attested Computation 'executor' is missing 'resource' (spec §10.2)")
			}
			if _, ok := exec["receipt"].([]any); !ok {
				add("W114", 1, "Attested Computation 'executor.receipt' must be a list of fields returned by a run (spec §10.2)")
			}
		}
	}
	if rawParams, ok := fmGet(fm, "parameters"); ok && rawParams != nil {
		switch pt := rawParams.(type) {
		case []any:
			for i, item := range pt {
				m := asStringMap(item)
				if m == nil {
					add("W113", 1, fmt.Sprintf("parameters[%d] must be a { name, type } mapping (spec §10.2)", i))
					continue
				}
				if strings.TrimSpace(asString(m["name"])) == "" {
					add("W113", 1, fmt.Sprintf("parameters[%d] is missing required 'name' (spec §10.2)", i))
				}
				if strings.TrimSpace(asString(m["type"])) == "" {
					add("W113", 1, fmt.Sprintf("parameters[%d] is missing required 'type' (spec §10.2)", i))
				}
			}
		case map[string]any:
			// Single-item coercion (§11.2) only applies if the mapping looks like a
			// { name, type } parameter definition; a map of paramName -> defaultValue
			// is the malformed shape caught in okf-bundles.
			if strings.TrimSpace(asString(pt["name"])) == "" || strings.TrimSpace(asString(pt["type"])) == "" {
				add("W113", 1, "parameters must be a list of { name, type, required? } mappings, not a key-value map (spec §10.2)")
			}
		default:
			add("W113", 1, "parameters must be a list of { name, type, required? } mappings (spec §10.2)")
		}
	}
	// Spec §10.3: if computation path is absent, body must contain a fenced code
	// block under a heading named "Computation". When computation path is set,
	// do not also include a competing fenced block under # Computation (W112).
	hasCompPath := strings.TrimSpace(asString(mapGet(fm, "computation"))) != ""
	hasCompBlock := HasFencedComputationBlock(c.Body)
	if !hasCompPath && !hasCompBlock {
		add("W112", 1, "Attested Computation has no 'computation' path and no fenced code block under a '# Computation' heading (spec §10.3)")
	} else if hasCompPath && hasCompBlock {
		add("W112", 1, "Attested Computation specifies both 'computation' path and an inline '# Computation' fenced block (spec §10.3)")
	}
}

// HasFencedComputationBlock reports whether body contains an ATX heading titled
// "Computation" (at any level 1-6) followed by at least one fenced code block
// before the next heading of the same or higher level (OKF v0.3 §10.3).
func HasFencedComputationBlock(body string) bool {
	inComp := false
	compLevel := 0
	inFence := false
	fenceChar := byte(0)
	fenceLen := 0

	for _, rawLine := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(rawLine)
		if inFence {
			if run := fenceRun(trimmed); run >= fenceLen && trimmed[0] == fenceChar && strings.TrimSpace(trimmed[run:]) == "" {
				inFence = false
				fenceChar, fenceLen = 0, 0
			}
			continue
		}
		if run := fenceRun(trimmed); run >= 3 {
			if inComp {
				return true
			}
			inFence = true
			fenceChar, fenceLen = trimmed[0], run
			continue
		}
		if lvl, title, ok := parseATXHeading(trimmed); ok {
			if inComp && lvl <= compLevel {
				inComp = false
			}
			if strings.EqualFold(strings.TrimSpace(title), "Computation") {
				inComp = true
				compLevel = lvl
			}
		}
	}
	return false
}

func fenceRun(s string) int {
	if s == "" || (s[0] != '`' && s[0] != '~') {
		return 0
	}
	n := 0
	for n < len(s) && s[n] == s[0] {
		n++
	}
	return n
}

func parseATXHeading(trimmed string) (int, string, bool) {
	hashes := 0
	for hashes < len(trimmed) && trimmed[hashes] == '#' {
		hashes++
	}
	if hashes == 0 || hashes > 6 || hashes >= len(trimmed) || (trimmed[hashes] != ' ' && trimmed[hashes] != '\t') {
		return 0, "", false
	}
	title := strings.TrimSpace(trimmed[hashes+1:])
	title = strings.TrimRight(title, "# \t")
	return hashes, strings.TrimSpace(title), true
}

// ParseOKFTimestamp parses an OKF v0.3 §5 timestamp: either an RFC 3339
// date-time (with explicit UTC offset) or an RFC 3339 full-date (YYYY-MM-DD,
// interpreted as UTC midnight 00:00:00Z). Offset-less datetimes are rejected.
func ParseOKFTimestamp(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	if len(s) == 10 {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

// isValidISODateTime reports whether s is a valid RFC 3339 date-time or
// full-date timestamp per OKF v0.3 §5.
func isValidISODateTime(s string) bool {
	_, ok := ParseOKFTimestamp(s)
	return ok
}

// IsHumanActor reports whether actor carries the "human:" prefix that promotes a
// verified stamp to the human-reviewed tier (spec §5.3). It is the SINGLE
// predicate TrustTier and any downstream projection (e.g. the property-graph
// NodeVerified.is_human column) share, so the frozen tier and the emitted
// attestations can never disagree about what counts as human review.
func IsHumanActor(actor string) bool {
	const p = "human:"
	return len(actor) >= len(p) && actor[:len(p)] == p
}

func hasHumanPrefix(actor string) bool {
	return IsHumanActor(actor)
}

func fmGet(fm *okf.OrderedMap, key string) (any, bool) {
	if fm == nil {
		return nil, false
	}
	return fm.Get(key)
}

func mapGet(fm *okf.OrderedMap, key string) any {
	if fm == nil {
		return nil
	}
	v, _ := fm.Get(key)
	return v
}

// AsString renders a frontmatter scalar value as a string, the same way trust
// projection reads it. Codecs use it to read simple fields (e.g. type) without
// re-implementing the conversion.
func AsString(v any) string { return asString(v) }

func asString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case time.Time:
		return t.UTC().Format(time.RFC3339)
	default:
		return fmt.Sprint(t)
	}
}

// asStringMap normalizes a frontmatter mapping value to map[string]any.
func asStringMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return nil
}

// projectActorstamps handles both a list of {by,at} and a bare {by,at} mapping,
// which the spec mandates be treated as a one-element list (spec §5.2).
func projectActorstamps(v any) []okf.Actorstamp {
	switch t := v.(type) {
	case map[string]any:
		return []okf.Actorstamp{{By: asString(t["by"]), At: asString(t["at"])}}
	case []any:
		out := make([]okf.Actorstamp, 0, len(t))
		for _, item := range t {
			if m := asStringMap(item); m != nil {
				out = append(out, okf.Actorstamp{By: asString(m["by"]), At: asString(m["at"])})
			}
		}
		return out
	default:
		return nil
	}
}

// projectSources handles both a list of source mappings and a bare single
// mapping as a 1-element list (OKF v0.3 §11.2 rule 2).
func projectSources(v any) []okf.Source {
	toSource := func(m map[string]any) okf.Source {
		return okf.Source{
			ID:           asString(m["id"]),
			Resource:     asString(m["resource"]),
			Title:        asString(m["title"]),
			Author:       asString(m["author"]),
			UsageCount:   asString(m["usage_count"]),
			LastModified: asString(m["last_modified"]),
		}
	}
	switch t := v.(type) {
	case map[string]any:
		return []okf.Source{toSource(t)}
	case []any:
		out := make([]okf.Source, 0, len(t))
		for _, item := range t {
			if m := asStringMap(item); m != nil {
				out = append(out, toSource(m))
			}
		}
		return out
	default:
		return nil
	}
}
