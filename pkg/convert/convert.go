// Package convert is the novel Phase-1 work: it walks a plain-markdown corpus
// and emits a conformant OKF v0.2 bundle. It depends only on the binder-owned
// okf interfaces (never on a concrete codec or factile). See design-v2 §4.
//
// Phase-1 scope: one concept per non-reserved .md; type defaulting; title
// derivation; standard markdown-link extraction + bundle-relative rewrite;
// reserved-file collision handling; a root index.md carrying okf_version; a
// generated provenance stamp; and lossless preservation of all existing
// frontmatter (including trust / Attested-Computation families): every authored
// key and value survives, and none is silently dropped or re-derived (spec §4.1,
// §10.5). Wikilinks, tags, frontmatter-refs and per-directory indexes are
// deferred to Phase 2.
package convert

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/ghchinoy/binder/internal/okfrules"
	"github.com/ghchinoy/binder/pkg/okf"
)

// Options configures a conversion run.
type Options struct {
	Codec       okf.Codec         // required
	DefaultType string            // fallback type; defaults to "Note"
	TypeMap     map[string]string // per-directory type overrides
	FMRefKeys   []string          // frontmatter keys treated as relationship edges (§4.2)
	Version     string            // binder version, used in generated.by
	Now         time.Time         // clock for generated.at; controls determinism
	DryRun      bool              // when true, write nothing

	// WorkspaceRoot bounds file:// URI resolution (issue #6). A file:// target
	// whose absolute path falls inside this root is treated as an internal edge
	// candidate; targets outside stay external. Defaults to the corpus <src>
	// root. Relative values are resolved against the process working directory.
	WorkspaceRoot string

	// ExternalRoots declares known sibling-workspace roots (issue #25). A file://
	// target that resolves OUTSIDE WorkspaceRoot but under one of these roots
	// stays external exactly as it does today — it is never internalized or
	// rewritten — but its "resolves outside the workspace root" advisory is
	// suppressed. This gives established multi-repo trees a clean --strict CI
	// story without changing any emitted bundle bytes. Values are made absolute
	// and cleaned; they are NOT required to exist on the converting machine (the
	// whole point is declaring siblings that live outside this checkout).
	// Empty (the default) preserves today's behavior: every external link advises.
	ExternalRoots []string

	// Trust-mapping options (design-v2 §3.2 / Phase-2 point 7). All are OFF by
	// default and deterministic; binder never fabricates provenance.
	MapCitations bool     // map a body "# Citations" list to sources entries
	SourceKeys   []string // frontmatter keys to map into sources entries
	MapDraft     bool     // map a `draft: true` marker to status: draft

	// Declarative lifecycle/trust flags (issues #7). All OFF by default and
	// deterministic; each sets a value ONLY when the frontmatter key is absent
	// (never clobbers authored values). See ParseStatusMap / ParseStaleAfterMap.
	StatusMap     map[string]string // directory-prefix → status value
	StatusDefault string            // status for files matching no prefix (the special default= key)
	StaleAfterMap map[string]string // directory-prefix → validated relative-date spec (+Nd/+Nm/+Ny)
	VerifiedBy    string            // actor to append as a verified actorstamp (empty = no stamp)

	// VerifiedByExplicit records that VerifiedBy came from an EXPLICIT
	// per-invocation act (a --verified-by flag, or an MCP tool input), as opposed
	// to the user-set global config exception. It governs Residual A (never-co-sign):
	// an explicit actor MAY co-sign a concept another identity already attested; a
	// global config actor MUST NOT — that concept is skipped instead. The CLI decides
	// this via config.PermitsStampWithoutFlag; empty (the default) means "not
	// explicit".
	VerifiedByExplicit bool
	// VerifiedBySource is the disclosure token for the resolved actor's origin
	// ("flag" | "config" | "input" (MCP) | "none"), surfaced in the report's trust
	// disclosure (Residual B). Empty is treated as "none".
	VerifiedBySource string
	// VerifiedByNote discloses a resolved-but-unhonored verifier: a verified_by
	// resolved from BINDER_VERIFIED_BY or a repo-local .binder.yaml, neither of which
	// authorizes a stamp (Residual B). It is written straight into
	// report.Verified.Note so the report is COMPLETE after Convert/Analyze and no
	// adapter patches it. Empty (the default) leaves the note absent, keeping output
	// byte-identical. The text is produced once by binder.ResolveTrust.
	VerifiedByNote string

	// StatusNotes are pre-computed, deterministically-ordered status-vocabulary
	// messages (issue #23): non-conformant --status-map values and any opt-in
	// canonicalization rewrites, resolved once at the CLI/MCP boundary by
	// ResolveStatusVocabulary. They are surfaced additively in the report and
	// never alter emitted bundle bytes. Empty (the default) keeps output
	// byte-identical.
	StatusNotes []string

	// Index-catalog options (issue #9). All OFF by default → generated index.md
	// output is byte-identical to before. See IndexOptions.
	GroupByType      bool // append the additive "# Catalog" to the root index.md
	IncludeBacklinks bool // annotate catalog entries with inbound resolved edges
	IncludeGraph     bool // annotate catalog entries with outbound resolved edges

	// Spec selects the OKF spec version emitted in root index.md (defaults to
	// okf.DefaultSpecVersion = "0.3"; pass okf.SpecV02 for legacy v0.2 output).
	Spec okf.SpecVersion
	// Optional OKF v0.3 §8.1 bundle metadata written to root index.md frontmatter.
	BundleTitle       string
	BundleDescription string
	BundleLicense     string
}

// Convert runs the corpus→bundle conversion. With DryRun set it writes nothing.
// Given identical input and the same Options.Now, output is byte-identical
// (deterministic).
//
// Convert is Analyze followed by writeBundle: the in-memory pipeline (walk,
// parse, default, resolve, tally) lives in Analyze so read-only consumers such as
// `binder lint` (issue #8) can reuse the EXACT same resolved concepts and report
// without a second walk/parse/resolve — the drift the #9 edge-parity work
// eliminated. This split is behavior-preserving: Convert's output and Report are
// byte-identical to before (a regression test asserts it).
func Convert(src, out string, opts Options) (*Report, error) {
	concepts, _, report, err := Analyze(src, opts)
	if err != nil {
		return nil, err
	}
	// Out is not needed by the read-only analysis; set it here so the Report
	// (prose + --json) is identical to the pre-refactor single-function version.
	report.Out = out

	if opts.DryRun {
		return report, nil
	}

	spec := opts.Spec
	if spec == "" {
		spec = okf.DefaultSpecVersion
	}
	if err := writeBundle(out, concepts, opts.Codec, spec, IndexOptions{
		GroupByType:      opts.GroupByType,
		IncludeBacklinks: opts.IncludeBacklinks,
		IncludeGraph:     opts.IncludeGraph,
		Title:            opts.BundleTitle,
		Description:      opts.BundleDescription,
		License:          opts.BundleLicense,
	}); err != nil {
		return nil, err
	}
	return report, nil
}

// Analyze runs the read-only corpus→concepts pipeline and returns the resolved
// concepts, the per-source-file facts captured BEFORE type/title defaulting (so a
// missing authored title or type is visible, not masked), and the run Report. It
// NEVER writes: Convert calls it and then persists, `binder lint` calls it and
// only inspects. Given identical input it is deterministic. The returned Report's
// Out is left empty (only Convert knows the output path).
func Analyze(src string, opts Options) (concepts []*okf.Concept, facts []SourceFacts, rep *Report, err error) {
	if opts.Codec == nil {
		return nil, nil, nil, fmt.Errorf("convert: codec is required")
	}
	if strings.TrimSpace(opts.DefaultType) == "" {
		opts.DefaultType = "Note"
	}
	if strings.TrimSpace(opts.Version) == "" {
		opts.Version = "dev"
	}
	if opts.Now.IsZero() {
		opts.Now = time.Now()
	}

	info, err := os.Stat(src)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("convert: source %q: %w", src, err)
	}
	if !info.IsDir() {
		return nil, nil, nil, fmt.Errorf("convert: source %q is not a directory", src)
	}

	files, err := walkCorpus(src)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("convert: walking source: %w", err)
	}

	// Absolute corpus source root and workspace boundary for file:// resolution
	// (issue #6). WorkspaceRoot defaults to the corpus <src> root; both are made
	// absolute and cleaned so path comparisons in rewriteLinks are unambiguous.
	absSrc, err := filepath.Abs(src)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("convert: resolving source path %q: %w", src, err)
	}
	absSrc = filepath.Clean(absSrc)
	absWorkspace := absSrc
	if ws := strings.TrimSpace(opts.WorkspaceRoot); ws != "" {
		absWorkspace, err = filepath.Abs(ws)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("convert: resolving workspace root %q: %w", ws, err)
		}
		absWorkspace = filepath.Clean(absWorkspace)
	}

	// Declared sibling-workspace roots (issue #25): resolve each to an absolute,
	// cleaned path so the segment-safe prefix match in linkResolver is
	// unambiguous. Existence is NOT checked — a declared sibling may live outside
	// this checkout (e.g. absent in CI); requiring it to exist would defeat the
	// flag's purpose. Empty values are dropped defensively (the CLI already
	// rejects them as usage errors); ordering is irrelevant to the any-match.
	var externalRoots []string
	for _, er := range opts.ExternalRoots {
		if strings.TrimSpace(er) == "" {
			continue
		}
		absER, aerr := filepath.Abs(er)
		if aerr != nil {
			return nil, nil, nil, fmt.Errorf("convert: resolving external root %q: %w", er, aerr)
		}
		externalRoots = append(externalRoots, filepath.Clean(absER))
	}

	// Initialize the report slices so an empty run serializes to [] rather than
	// null in --json mode (#13 empty-slice policy). Prose output is unaffected.
	// StatusNotes is always emitted (issue #23); a nil opts value becomes [] so
	// the envelope shape is stable and never marshals to null.
	statusNotes := opts.StatusNotes
	if statusNotes == nil {
		statusNotes = []string{}
	}
	report := &Report{
		Src:         src,
		DryRun:      opts.DryRun,
		Concepts:    []ConceptReport{},
		Warnings:    []string{},
		Unresolved:  []UnresolvedLink{},
		StatusNotes: statusNotes,
		Verified:    NewVerifiedStampReport(),
	}
	// Trust disclosure metadata (Residual B): the actor and its origin are known
	// before the walk; per-concept stamped/skipped tallies accrue during it.
	report.Verified.Actor = opts.VerifiedBy
	if opts.VerifiedBySource != "" {
		report.Verified.Source = opts.VerifiedBySource
	}
	// A resolved-but-unhonored verifier (a refused env/repo-local value) is disclosed
	// here so the report is COMPLETE — the field the CLI used to patch after the call.
	report.Verified.Note = opts.VerifiedByNote

	// Phase 1: resolve output paths, renaming reserved-name source files so they
	// are never dropped (spec §3.1).
	srcToOut, renameWarnings := planOutputPaths(files, opts.Codec)
	for _, w := range renameWarnings {
		report.addWarning("%s", w)
	}

	// Pass 1: parse every file, apply type/title defaulting, and record its
	// identity. Titles must be resolved for ALL files before any body is rewritten
	// because wikilinks resolve against the corpus's titles (design-v2 §4.2).
	type staged struct {
		src        string // source-relative path (for relative link resolution)
		out        string // output-relative path
		c          *okf.Concept
		normalized []string // #124 boundary-normalization notes (empty when none)
	}
	var items []staged
	entries := make([]indexEntry, 0, len(files))
	facts = make([]SourceFacts, 0, len(files))
	for _, f := range files {
		outRel := srcToOut[f.rel]
		raw, rerr := os.ReadFile(f.abs)
		if rerr != nil {
			return nil, nil, nil, fmt.Errorf("convert: reading %q: %w", f.rel, rerr)
		}
		c, norm, notes, perr := toConcept(opts.Codec, outRel, raw)
		recovered := false
		recoverErr := ""
		if perr != nil {
			// Never-reject (spec §11 / design-v2): a source file whose frontmatter
			// will not parse must not abort the whole conversion, nor be dropped.
			// Preserve it losslessly as a plain-markdown concept — the NORMALIZED
			// text (BOM stripped, lone CR→LF; the same bytes the detector saw, #124)
			// becomes the body — and report it, so the run completes and no content
			// is lost.
			c = plainConcept(opts.Codec, outRel, norm)
			recovered = true
			recoverErr = perr.Error()
			report.NumRecovered++
			report.addWarning("%s: frontmatter did not parse (%v); converted as plain markdown (original text preserved in body)", f.rel, perr)
		}

		// The colon-space advisory (#93) is derived ONLY for a file the codec could
		// not parse. That is the whole of its never-gates guarantee, and it is a
		// property of this wiring rather than a claim about YAML's quoting rules:
		// `recovered` is the same flag lint derives the invalid-frontmatter
		// SchemaViolation from, so the advisory cannot outlive the violation that
		// subsumes it. It also means colonSpaceKeys never runs on the overwhelmingly
		// common clean file — convert, enrich and the MCP tools stop paying for a
		// fact only lint reads. Do NOT call it unconditionally; see colonSpaceKeys.
		var colonKeys []string
		if recovered {
			colonKeys = colonSpaceKeys(norm)
		}

		// Capture the authored source state BEFORE ensureType/ensureTitle default
		// it away (issue #8). `binder lint` reads these to report missing titles
		// and schema violations that convert legitimately masks by defaulting.
		facts = append(facts, SourceFacts{
			RelPath:      f.rel,
			ConceptID:    c.ID,
			TitlePresent: authoredTitlePresent(c.Frontmatter, c.Body),
			TypePresent:  authoredTypePresent(c.Frontmatter),
			Recovered:    recovered,
			RecoverErr:   recoverErr,
			// Read from the NORMALIZED source bytes, not the parsed frontmatter: a
			// colon-space plain scalar is precisely what stops the frontmatter from
			// parsing, so by the time there is an OrderedMap the evidence is gone.
			ColonSpaceKeys: colonKeys,
		})

		typ := ensureType(c.Frontmatter, outRel, opts.TypeMap, opts.DefaultType)
		ensureTitle(c.Frontmatter, outRel, c.Body)
		c.Type = typ
		if recovered {
			// Stamp an explicit, persisted recovery marker (design-v2 §4.6). Both
			// --report (the warning above) and `binder review` derive "recovered"
			// from this single fact, so they can never disagree — and no fragile
			// body-shape heuristic is needed.
			okfrules.MarkRecovered(c.Frontmatter, "unparseable-frontmatter")
		}

		items = append(items, staged{src: f.rel, out: outRel, c: c, normalized: notes})
		entries = append(entries, indexEntry{srcRel: f.rel, outRel: outRel, title: conceptTitle(c)})
	}
	index := buildCorpusIndex(entries)

	// Pass 2: extract every relationship signal, merge tags, map trust where
	// configured, stamp provenance, and project the typed trust view.
	resolver := &linkResolver{
		srcToOut:      srcToOut,
		srcRoot:       absSrc,
		wsRoot:        absWorkspace,
		externalRoots: externalRoots,
		warn:          report.addWarning,
	}
	for _, it := range items {
		c := it.c

		// Standard markdown links (P1, incl. file:// URIs) + wikilinks (P2), both
		// rewritten to bundle-relative-absolute form; unresolved links left in place.
		body, links := resolver.rewrite(c.Body, it.src)
		body, wlinks := rewriteWikilinks(body, path.Dir(it.out), index)
		c.Body = body
		links = append(links, wlinks...)

		// Frontmatter-ref edges (§4.2): additive, original frontmatter key/value
		// preserved. Each resolved target is ALSO materialized as a real markdown
		// link in a stable trailing "## Related" section so the relationship
		// survives reload and is visible to `binder graph`/`binder review` — which
		// rebuild edges only from persisted body links. Unresolved refs are omitted
		// from the block and reported like any other unresolved edge.
		fmEdges := frontmatterRefEdges(c.Frontmatter, it.out, opts.FMRefKeys, index)
		links = append(links, fmEdges...)
		c.Body = appendRelatedSection(c.Body, fmEdges)
		c.Links = links

		// Hashtags + frontmatter tags merge/dedupe (spec §4).
		mergeTags(c.Frontmatter, extractHashtags(c.Body))

		// Corpus-native provenance → trust signals, where configured (§3.2).
		mapTrust(c, opts)

		// Declarative lifecycle stamps (issue #7): status/stale_after per directory
		// prefix, additive and set-when-absent; off by default → byte-identical.
		applyLifecycleMaps(c, it.out, opts)
		// Optional verified actorstamp (issue #7): appended (dedup by by,at) only
		// when a --verified-by / config verified_by actor is configured. A
		// spec-invalid scalar verified value is preserved unchanged and surfaced as
		// a warning (never silently dropped) — the shared preserve-or-advise fix.
		vres := applyVerifiedBy(c, opts)
		if vres.Advisory != "" {
			report.addWarning("%s: %s", it.out, vres.Advisory)
		}
		if vres.Stamped {
			report.Verified.Stamped = append(report.Verified.Stamped, it.out)
		}
		if vres.Skipped {
			report.Verified.Skipped = append(report.Verified.Skipped,
				VerifiedSkip{Path: it.out, ExistingActor: vres.ExistingActor})
		}

		stampGenerated(c.Frontmatter, opts.Version, opts.Now)
		c.Trust = okfrules.ProjectTrust(c.Frontmatter, c.Type)

		concepts = append(concepts, c)
		cr := conceptReport(c)
		if len(it.normalized) > 0 {
			// Disclose the boundary-normalization non-optionally (#124, design §4.4):
			// a per-concept `normalized` signal AND a top-level advisory, so neither
			// a structured consumer nor a headless one can miss that binder changed
			// the input's encoding before recognising its frontmatter. This reports
			// what binder DID to the input; it is not a byte-fidelity verdict.
			cr.Normalized = it.normalized
			report.addWarning("%s: input normalized before frontmatter recognition (%s); the source encoding is not carried through to the output",
				it.out, strings.Join(it.normalized, ", "))
		}
		report.Concepts = append(report.Concepts, cr)
		report.addUnresolved(c)
	}

	// Trust disclosure tallies (Residual B): concepts are visited in deterministic
	// (sorted) walk order, so Stamped/Skipped are already ordered.
	report.Verified.NumStamped = len(report.Verified.Stamped)
	report.Verified.NumSkipped = len(report.Verified.Skipped)

	// Tally.
	report.NumConcepts = len(concepts)
	for _, c := range concepts {
		for _, l := range c.Links {
			report.NumLinks++
			if l.Resolved {
				report.NumResolved++
			} else {
				report.NumUnresolved++
			}
		}
	}

	return concepts, facts, report, nil
}

// toConcept parses raw into a Concept. Files without frontmatter (the common
// plain-markdown case) become a concept with an empty frontmatter block and the
// whole file as the body.
// toConcept parses raw into a Concept. A file that opens a "---" fence is routed
// to the codec parser; any parse error it returns (invalid YAML in a closed
// fence, or an unterminated fence) is a frontmatter-parse failure the caller
// recovers from by preserving the file as plain markdown (never-reject). A file
// with no opening fence is plain markdown and never errors here — so the only
// error toConcept can return is a frontmatter-parse failure, never I/O.
//
// Input is normalized ONCE at this read boundary (#124, design §4.4): a leading
// UTF-8 BOM is stripped and lone CRs translated to LF BEFORE fence detection, so
// a BOM-prefixed or lone-CR-delimited frontmatter file is recognised and parsed
// rather than silently demoted to body. toConcept returns the normalized bytes
// (so the caller's never-reject fallback preserves the SAME bytes the detector
// saw) and the machine-readable notes describing what changed (empty when
// nothing did), which the caller discloses in the report.
func toConcept(codec okf.Codec, outRel string, raw []byte) (c *okf.Concept, norm []byte, notes []string, err error) {
	norm, notes = NormalizeInput(raw)
	if opensFrontmatterFence(norm) {
		c, err = codec.ParseConcept(outRel, norm)
		return c, norm, notes, err
	}
	return plainConcept(codec, outRel, norm), norm, notes, nil
}

// plainConcept builds a concept from raw bytes treated as plain markdown: an
// empty frontmatter block plus the whole file as the body. It is used for files
// with no frontmatter and, as a never-reject fallback, for files whose
// frontmatter will not parse (the raw text, fence and all, is preserved as body).
func plainConcept(codec okf.Codec, outRel string, raw []byte) *okf.Concept {
	id, _ := codec.ConceptIDFromRel(outRel)
	return &okf.Concept{
		ID:          id,
		RelPath:     outRel,
		Frontmatter: okfrules.NewOrderedMap(),
		Body:        strings.ReplaceAll(string(raw), "\r\n", "\n"),
	}
}

// planOutputPaths maps each source path to its output path, renaming files whose
// base name is reserved (index.md/log.md) to "<stem>-note.md" with collision
// suffixes, so no content is silently dropped.
func planOutputPaths(files []sourceFile, codec okf.Codec) (map[string]string, []string) {
	srcToOut := make(map[string]string, len(files))
	taken := map[string]bool{}
	var warnings []string

	for _, f := range files {
		if !codec.IsReservedFile(f.rel) {
			srcToOut[f.rel] = f.rel
			taken[f.rel] = true
		}
	}
	for _, f := range files {
		if !codec.IsReservedFile(f.rel) {
			continue
		}
		dir := path.Dir(f.rel)
		stem := strings.TrimSuffix(path.Base(f.rel), ".md")
		candidate := joinRel(dir, stem+"-note.md")
		for n := 2; taken[candidate]; n++ {
			candidate = joinRel(dir, fmt.Sprintf("%s-note-%d.md", stem, n))
		}
		srcToOut[f.rel] = candidate
		taken[candidate] = true
		warnings = append(warnings, fmt.Sprintf(
			"reserved filename %q renamed to %q (spec §3.1); binder generates its own index.md",
			f.rel, candidate))
	}
	return srcToOut, warnings
}

func joinRel(dir, name string) string {
	if dir == "." || dir == "" {
		return name
	}
	return dir + "/" + name
}

func writeBundle(out string, concepts []*okf.Concept, codec okf.Codec, spec okf.SpecVersion, idxOpts IndexOptions) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return fmt.Errorf("convert: creating output %q: %w", out, err)
	}
	for _, c := range concepts {
		data, err := codec.Serialize(c)
		if err != nil {
			return fmt.Errorf("convert: serializing %q: %w", c.RelPath, err)
		}
		dst := filepath.Join(out, filepath.FromSlash(c.RelPath))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return fmt.Errorf("convert: creating dir for %q: %w", c.RelPath, err)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return fmt.Errorf("convert: writing %q: %w", c.RelPath, err)
		}
	}
	for rel, data := range GenerateIndexes(concepts, spec, idxOpts) {
		dst := filepath.Join(out, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return fmt.Errorf("convert: creating dir for %q: %w", rel, err)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return fmt.Errorf("convert: writing %q: %w", rel, err)
		}
	}
	return nil
}

func conceptReport(c *okf.Concept) ConceptReport {
	cr := ConceptReport{RelPath: c.RelPath, Type: c.Type, NumLinks: len(c.Links)}
	if v, ok := c.Frontmatter.Get("title"); ok {
		cr.Title, _ = v.(string)
	}
	for _, l := range c.Links {
		if !l.Resolved {
			cr.NumUnresolved++
		}
	}
	return cr
}

// ParseTypeMap parses a --type-map value of the form "dir=Type,dir2=Type2".
func ParseTypeMap(s string) (map[string]string, error) {
	return parseKVPairs(s, "--type-map", "dir=Type")
}
