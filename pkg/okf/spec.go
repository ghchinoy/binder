package okf

// SpecVersion registry (design-v2 §2.5). v0.2 is the only entry today. Adding a
// future v0.3 = one entry here plus TrustSignals/validation extensions; the
// converter, CLI, and codecs are untouched. Unknown/forward frontmatter keys
// round-trip losslessly regardless, because Frontmatter is authoritative and
// TrustSignals is only a view.
//
// SpecVersion itself is part of the published okf vocabulary; the spec-rule
// introspection (specRules/rules/knownVersion) is a keep-internal implementation
// detail (design Decision 2 / Phase-2 trace), so only DefaultSpecVersion is
// exported alongside the type.

// specV02 and specV03 are the supported OKF spec revisions.
const (
	specV02 SpecVersion = "0.2"
	specV03 SpecVersion = "0.3"
)

// DefaultSpecVersion is the version binder emits by default (OKF v0.3).
const DefaultSpecVersion = specV03

// specRules declares the per-version conventions binder enforces on emit and
// checks (advisory) on validate.
type specRules struct {
	Version        SpecVersion
	RequiredFields []string // hard-required frontmatter keys (spec §11)
	ReservedFiles  []string // reserved filenames (spec §3.1)
	TrustFields    []string // the trust/provenance/lifecycle family (spec §5/§10)
	// ProvenanceStamp/VersionKey record the emit rules that distinguish v0.2+
	// from v0.1 (spec §13.1): use generated.at not timestamp; declare
	// okf_version in the root index.md.
	ProvenanceStamp string
	VersionKey      string
}

var registry = map[SpecVersion]specRules{
	specV02: {
		Version:        specV02,
		RequiredFields: []string{"type"},
		ReservedFiles:  []string{"index.md", "log.md"},
		TrustFields: []string{
			"sources", "usage_window", "generated", "verified",
			"status", "stale_after",
			"runtime", "parameters", "computation", "executor", "attester",
		},
		ProvenanceStamp: "generated",
		VersionKey:      "okf_version",
	},
	specV03: {
		Version:        specV03,
		RequiredFields: []string{"type"},
		ReservedFiles:  []string{"index.md", "log.md"},
		TrustFields: []string{
			"sources", "usage_window", "generated", "verified",
			"status", "superseded_by", "stale_after",
			"runtime", "parameters", "computation", "executor", "attester",
		},
		ProvenanceStamp: "generated",
		VersionKey:      "okf_version",
	},
}

// rules returns the specRules for v and whether the version is known.
func rules(v SpecVersion) (specRules, bool) {
	r, ok := registry[v]
	return r, ok
}
