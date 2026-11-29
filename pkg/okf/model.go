// Package okf is the binder-OWNED OKF domain model and boundary.
//
// It defines the typed domain (Bundle, Concept, Link, TrustSignals), the Codec
// interface the rest of binder depends on, and the spec-version registry. The
// trust-vocabulary logic and the LinkGraph interface live in the internal
// okfrules package, not here — this package is the published domain surface, so
// it carries only the MUST set. Nothing above this package (internal/convert,
// cmd) may import a concrete codec (factileadapter) or factile directly; they
// depend only on the interfaces declared here. See design-v2 §2.2/§2.3.
package okf

// OrderedMap is an insertion-order-preserving string-keyed map. It is the
// authoritative representation of a concept's frontmatter: every key present in
// the source survives round-trip, in order, including keys binder does not
// understand (spec §4 "consumers SHOULD preserve unknown keys").
type OrderedMap struct {
	keys []string
	vals map[string]any
}

// Get returns the value for key and whether it was present.
func (m *OrderedMap) Get(key string) (any, bool) {
	if m == nil || m.vals == nil {
		return nil, false
	}
	v, ok := m.vals[key]
	return v, ok
}

// Set inserts or updates key, preserving first-insertion order.
func (m *OrderedMap) Set(key string, value any) {
	if m.vals == nil {
		m.vals = map[string]any{}
	}
	if _, exists := m.vals[key]; !exists {
		m.keys = append(m.keys, key)
	}
	m.vals[key] = value
}

// Has reports whether key is present.
func (m *OrderedMap) Has(key string) bool {
	if m == nil || m.vals == nil {
		return false
	}
	_, ok := m.vals[key]
	return ok
}

// Keys returns the keys in insertion order (a copy).
func (m *OrderedMap) Keys() []string {
	if m == nil {
		return nil
	}
	return append([]string(nil), m.keys...)
}

// Len returns the number of keys.
func (m *OrderedMap) Len() int {
	if m == nil {
		return 0
	}
	return len(m.keys)
}

// Delete removes key from the map and from the insertion-order key list,
// preserving the relative order of all remaining keys (issue #230). It returns
// whether key was present.
func (m *OrderedMap) Delete(key string) bool {
	if m == nil || m.vals == nil {
		return false
	}
	if _, exists := m.vals[key]; !exists {
		return false
	}
	delete(m.vals, key)
	for i, k := range m.keys {
		if k == key {
			m.keys = append(m.keys[:i], m.keys[i+1:]...)
			break
		}
	}
	return true
}

// SpecVersion identifies an OKF spec revision (e.g. "0.2"). Registry-driven; see spec.go.
type SpecVersion string

// Bundle is a converted/loaded OKF bundle rooted at a filesystem directory.
type Bundle struct {
	Root       string
	OKFVersion SpecVersion // declared ONLY in root index.md (spec §12)
	// VersionDeclared reports whether the root index.md explicitly declared
	// okf_version. When false, OKFVersion holds the default and consumers may
	// apply §12.1 v0.2 compatibility fallbacks.
	VersionDeclared bool
	// RootMetadata holds the parsed frontmatter of the bundle-root index.md
	// (okf_version, title, description, license, and x-* extension keys; spec
	// §8.1), so producers regenerating index.md preserve it verbatim.
	RootMetadata *OrderedMap
	// RootOriginalFrontmatter holds the raw bytes of the root index.md
	// frontmatter block when parsed from disk, for byte-faithful preservation on
	// index regeneration (spec §8.1 MUST).
	RootOriginalFrontmatter []byte
	Concepts                []*Concept

	// SkippedNonConcepts lists non-reserved .md files (such as README.md,
	// AGENTS.md, or SKILL.md) that carried no frontmatter or no non-empty type
	// and were skipped as non-concepts on load (spec §3.2). Sorted by rel path.
	SkippedNonConcepts []string

	// Unparsed lists the non-reserved concept files whose original frontmatter
	// could not be parsed. Each such file is NOT dropped: the loader recovers it
	// as a body-only concept (with the recovery marker stamped, mirroring
	// `binder convert`) so it still appears in Concepts, and records the drop here
	// so every read-side surface can disclose it rather than silently computing
	// over a set that excludes it (never-reject WITH disclosure, spec §11 / #161).
	// Empty (nil) when every concept parsed.
	Unparsed []UnparsedConcept

	// RootVersionUnparsed is set when the bundle-root index.md exists but its
	// frontmatter could not be parsed as YAML, so its declared okf_version was NOT
	// adopted (OKFVersion keeps the default). It is a disclosure, not a rejection:
	// the loader never scrapes a version out of unparseable or body text (#163).
	// nil when the root index.md is absent, or parsed cleanly.
	RootVersionUnparsed *UnparsedConcept
}

// UnparsedConcept records a file whose frontmatter could not be parsed, so the
// fact of the parse failure is recoverable by any caller rather than lost. ID is
// the path-derived concept id (empty for a reserved file such as index.md);
// RelPath is the bundle-relative path; Err is the codec's parse-error text.
type UnparsedConcept struct {
	ID      string `json:"id,omitempty"`
	RelPath string `json:"rel_path"`
	Err     string `json:"error"`
}

// Concept is a single OKF concept document.
//
// Frontmatter is authoritative: Type and Trust are typed projections derived
// from it, never a competing source of truth. Unknown/forward keys live only in
// Frontmatter and are never dropped.
type Concept struct {
	ID          string      // bundle-relative path minus ".md" (spec §2)
	RelPath     string      // bundle-relative path, e.g. "tables/orders.md"
	Type        string      // REQUIRED, non-empty (the only hard field, spec §11)
	Frontmatter *OrderedMap // ALL keys preserved, order-stable (spec §4/§11)
	Body        string      // markdown after frontmatter

	// OriginalFrontmatter holds the exact bytes of the source frontmatter block
	// (between the "---" fences), if the concept was parsed from an existing OKF
	// document. It is codec-agnostic (opaque bytes) and lets Serialize re-emit
	// unmodified frontmatter verbatim, including nested-mapping key order and
	// scalar quoting/folding style, which a decode→re-encode round-trip cannot
	// preserve (design-v2 §3.2). Re-emitting the source is an internal mechanism
	// for staying lossless over families binder does not model well enough to
	// re-encode; it is not a byte-fidelity guarantee binder owes its users, and a
	// codec that reaches losslessness another way may leave this nil. It is
	// likewise nil for concepts synthesised by the converter from plain markdown.
	OriginalFrontmatter []byte

	Links []Link // extracted edges (spec §6)
	Trust TrustSignals
}

// Link is a directed edge from one concept to a link target (spec §6).
type Link struct {
	RawTarget string // target exactly as written in the source
	TargetID  string // resolved bundle-relative concept ID, or "" if unresolved
	Text      string // link text (relationship label by convention)
	Resolved  bool   // whether TargetID names a concept in the bundle
	// Origin distinguishes body Markdown links ("" or "link") from §6.4
	// frontmatter path-field edges ("path_field:<key>", e.g.
	// "path_field:superseded_by"), so downstream consumers such as knot can
	// separate prose edges from typed lifecycle/provenance fields.
	Origin string
}

// TrustSignals is a typed projection of the OKF trust vocabulary (spec §5/§10).
// It is derived from Frontmatter on parse; Frontmatter stays authoritative so
// unknown/forward keys are never lost.
type TrustSignals struct {
	Sources      []Source
	UsageWindow  *DateRange
	Generated    *Actorstamp
	Verified     []Actorstamp
	Status       string // draft|stable|deprecated ("" ⇒ stable, spec §5.4)
	SupersededBy string // optional forwarding path when status == deprecated (spec §5.4)
	StaleAfter   string // RFC 3339 date-time or full-date (spec §5.5), "" if absent
	Attested     bool   // type == "Attested Computation" with runtime + attester (spec §10.2)
}

// Actorstamp is a { by, at } pair used by generated and verified (spec §5.2).
type Actorstamp struct {
	By string // actor convention (spec §7)
	At string // ISO 8601 datetime
}

// Source is one entry of the sources provenance family (spec §5.1).
type Source struct {
	ID           string
	Resource     string
	Title        string
	Author       string
	UsageCount   string
	LastModified string
}

// DateRange is a { from, to } window (spec §5.1 usage_window).
type DateRange struct {
	From string
	To   string
}

// Span is a half-open [Start,End) byte range within a body. It is part of the
// published okf vocabulary (MUST seam): the code-region helpers that produce
// spans live in the internal okfrules package, but the value type they return
// crosses into okf.Bundle-adjacent surfaces, so the type itself is public.
type Span struct {
	Start int
	End   int
}
