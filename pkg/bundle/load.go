// Package bundle loads an on-disk OKF bundle into the binder-owned okf model,
// using an injected okf.Codec/okfrules.LinkGraph. It is the read side shared by the
// index, review, and graph commands. Like every package above internal/okf, it
// depends only on the binder-owned interfaces, never on a concrete codec
// (dependency rule, design-v2 §2.2).
package bundle

import (
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/ghchinoy/binder/internal/okfrules"
	"github.com/ghchinoy/binder/pkg/okf"
)

// Load parses every non-reserved concept .md under root into a concept,
// extracting body links and §6.4 concept-resolving path-field edges. Reserved
// files (index.md/log.md), dot-files/dot-directories (§3.2 rule 4), and
// symlinks escaping the bundle root (§3.2 rule 5) are skipped. Concepts are
// returned sorted by RelPath for determinism.
//
// In OKF v0.3 bundles, non-reserved .md files without frontmatter or without a
// non-empty type (such as README.md, AGENTS.md, or SKILL.md) are skipped as
// non-concepts and disclosed in Bundle.SkippedNonConcepts (§3.2 rule 2).
//
// A file whose frontmatter opens a "---" fence but fails to parse as YAML is
// never dropped (never-reject WITH disclosure, spec §11 / #161): it is
// RECOVERED as a body-only concept with the recovery marker stamped so it still
// appears in Concepts, and recorded in Bundle.Unparsed.
func Load(root string, codec okf.Codec) (*okf.Bundle, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, &os.PathError{Op: "load", Path: root, Err: os.ErrInvalid}
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if evalRoot, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = evalRoot
	}

	var rels []string
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// Spec §3.2 rule 4: files and directories starting with '.' are not part of the bundle.
		if p != root && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		// Spec §3.2 rule 5 & §6: do not follow symlinks escaping the bundle root.
		if d.Type()&os.ModeSymlink != 0 {
			target, serr := filepath.EvalSymlinks(p)
			if serr != nil || !isWithinRoot(absRoot, target) {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(d.Name()), ".md") {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rels = append(rels, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(rels)

	lg, _ := codec.(okfrules.LinkGraph)
	b := &okf.Bundle{Root: root, OKFVersion: okf.DefaultSpecVersion}

	// Pass 1: read root index.md metadata FIRST so we know the declared
	// okf_version before applying version-aware §3.2 / §12.1 rules.
	for _, rel := range rels {
		if rel == "index.md" {
			loadRootIndexMetadata(codec, filepath.Join(root, "index.md"), b)
			break
		}
	}

	// Skip non-concept .md files cleanly in v0.3 bundles (spec §3.2 rule 2).
	skipNonConcepts := b.VersionDeclared && okfrules.CompareSpecVersion(b.OKFVersion, okfrules.SpecV03) >= 0

	for _, rel := range rels {
		if codec.IsReservedFile(rel) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return nil, err
		}
		if skipNonConcepts && !hasFrontmatterFence(raw) {
			b.SkippedNonConcepts = append(b.SkippedNonConcepts, rel)
			continue
		}
		c, err := codec.ParseConcept(rel, raw)
		if err != nil {
			// Never-reject WITH disclosure (#161): recover the file as a body-only
			// concept and stamp the recovery marker (mirroring `binder convert`).
			c = recoveredConcept(codec, rel, raw)
			b.Unparsed = append(b.Unparsed, okf.UnparsedConcept{ID: c.ID, RelPath: rel, Err: err.Error()})
		} else if skipNonConcepts && strings.TrimSpace(c.Type) == "" {
			b.SkippedNonConcepts = append(b.SkippedNonConcepts, rel)
			continue
		}
		if lg != nil {
			c.Links = lg.ExtractLinks(c.ID, c.Body)
		}
		b.Concepts = append(b.Concepts, c)
	}

	// Pass 2: extract §6.4 concept-resolving path-field edges (resource,
	// superseded_by, computation, executor.resource, attester.resource,
	// sources[].resource) with §12.1 v0.2 bare-path fallback when unversioned or <= 0.2.
	knownIDs := make(map[string]bool, len(b.Concepts))
	for _, c := range b.Concepts {
		knownIDs[c.ID] = true
	}
	allowV02Fallback := !b.VersionDeclared || okfrules.CompareSpecVersion(b.OKFVersion, okfrules.SpecV02) <= 0
	for _, c := range b.Concepts {
		if allowV02Fallback {
			applyV02LinkFallback(c, knownIDs)
		}
		pfEdges := extractPathFieldEdges(c, knownIDs, allowV02Fallback)
		if len(pfEdges) > 0 {
			c.Links = append(c.Links, pfEdges...)
		}
	}

	return b, nil
}

func isWithinRoot(absRoot, target string) bool {
	rel, err := filepath.Rel(absRoot, target)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func hasFrontmatterFence(raw []byte) bool {
	text := strings.TrimPrefix(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\uFEFF")
	// Split on LF or lone CR.
	firstLine := text
	if idx := strings.IndexAny(text, "\r\n"); idx >= 0 {
		firstLine = text[:idx]
	}
	return firstLine == "---"
}

// recoveredConcept builds a body-only concept for a file whose frontmatter would
// not parse: an empty frontmatter block, the raw text (fence and all) preserved
// verbatim as body, and the recovery marker stamped so the read side reports it
// the same way `binder convert` does (design-v2 §4.6).
func recoveredConcept(codec okf.Codec, rel string, raw []byte) *okf.Concept {
	id, _ := codec.ConceptIDFromRel(rel)
	fm := okfrules.NewOrderedMap()
	okfrules.MarkRecovered(fm, "unparseable-frontmatter")
	return &okf.Concept{
		ID:          id,
		RelPath:     rel,
		Frontmatter: fm,
		Body:        strings.ReplaceAll(string(raw), "\r\n", "\n"),
	}
}

// loadRootIndexMetadata reads frontmatter from the bundle-root index.md
// (spec §8.1, §12). A version is adopted ONLY from a frontmatter block that
// actually parses as YAML (#163); unparseable frontmatter is disclosed via
// Bundle.RootVersionUnparsed.
func loadRootIndexMetadata(codec okf.Codec, p string, b *okf.Bundle) {
	raw, err := os.ReadFile(p)
	if err != nil {
		return
	}
	// A root index.md with no frontmatter block is legal (§8.1); nothing failed.
	if !hasFrontmatterFence(raw) {
		return
	}
	c, err := codec.ParseConcept("index.md", raw)
	if err != nil {
		b.RootVersionUnparsed = &okf.UnparsedConcept{RelPath: "index.md", Err: err.Error()}
		return
	}
	b.RootMetadata = c.Frontmatter
	if len(c.OriginalFrontmatter) > 0 {
		b.RootOriginalFrontmatter = append([]byte(nil), c.OriginalFrontmatter...)
	}
	if v, ok := c.Frontmatter.Get("okf_version"); ok {
		if s := strings.TrimSpace(okfrules.AsString(v)); s != "" {
			b.OKFVersion = okf.SpecVersion(s)
			b.VersionDeclared = true
		}
	}
}

var pathSchemeRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)

func applyV02LinkFallback(c *okf.Concept, knownIDs map[string]bool) {
	for i := range c.Links {
		l := &c.Links[i]
		if l.Resolved && knownIDs[l.TargetID] {
			continue
		}
		if id, ok := resolvePathTarget(c.ID, l.RawTarget, knownIDs, true); ok {
			l.TargetID = id
			l.Resolved = true
		}
	}
}

// extractPathFieldEdges extracts concept-resolving §6.2 path fields as directed
// bundle-graph edges per OKF v0.3 §6.4, tagging each edge with Origin =
// "path_field:<field>" so downstream consumers (such as knot) can distinguish
// prose links from lifecycle/provenance pointers.
func extractPathFieldEdges(c *okf.Concept, knownIDs map[string]bool, allowV02Fallback bool) []okf.Link {
	if c == nil || c.Frontmatter == nil {
		return nil
	}
	var out []okf.Link
	add := func(field, raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return
		}
		targetID, ok := resolvePathTarget(c.ID, raw, knownIDs, allowV02Fallback)
		if !ok {
			return
		}
		out = append(out, okf.Link{
			RawTarget: raw,
			TargetID:  targetID,
			Text:      field,
			Resolved:  true,
			Origin:    "path_field:" + field,
		})
	}

	getStr := func(key string) string {
		v, _ := c.Frontmatter.Get(key)
		return okfrules.AsString(v)
	}
	getNestedResource := func(key string) string {
		v, _ := c.Frontmatter.Get(key)
		if m, ok := v.(map[string]any); ok {
			return okfrules.AsString(m["resource"])
		}
		return ""
	}

	add("resource", getStr("resource"))
	add("superseded_by", c.Trust.SupersededBy)
	add("computation", getStr("computation"))
	add("executor.resource", getNestedResource("executor"))
	add("attester.resource", getNestedResource("attester"))
	for _, s := range c.Trust.Sources {
		add("sources.resource", s.Resource)
	}
	return out
}

func resolvePathTarget(fromID, rawTarget string, knownIDs map[string]bool, allowV02Fallback bool) (string, bool) {
	target := strings.TrimSpace(rawTarget)
	if hash := strings.IndexByte(target, '#'); hash >= 0 {
		target = target[:hash]
	}
	if target == "" || pathSchemeRE.MatchString(target) {
		return "", false
	}
	if unescaped, err := url.PathUnescape(target); err == nil {
		target = unescaped
	}
	if !strings.HasSuffix(target, ".md") {
		return "", false
	}
	fromRel := fromID + ".md"
	var id string
	if strings.HasPrefix(target, "/") {
		cleaned := path.Clean(target)
		id = strings.TrimPrefix(strings.TrimSuffix(cleaned, ".md"), "/")
	} else {
		joined := path.Join(path.Dir(fromRel), target)
		cleaned := path.Clean(joined)
		if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
			return "", false
		}
		id = strings.TrimPrefix(strings.TrimSuffix(cleaned, ".md"), "/")
	}
	if id != "" && knownIDs[id] {
		return id, true
	}
	if allowV02Fallback && !strings.HasPrefix(target, "/") {
		cleaned := path.Clean("/" + target)
		rootID := strings.TrimPrefix(strings.TrimSuffix(cleaned, ".md"), "/")
		if rootID != "" && knownIDs[rootID] {
			return rootID, true
		}
	}
	return "", false
}
