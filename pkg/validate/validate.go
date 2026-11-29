// Package validate checks an OKF bundle for spec §11 conformance using a
// binder-owned Codec. It checks:
//  1. Every concept frontmatter block parses as a YAML mapping (§11.1);
//  2. Reserved files (index.md, log.md) conform to §8/§9 (no frontmatter on
//     subdirectory index.md or log.md; parseable mapping on root index.md if
//     present; ISO 8601 YYYY-MM-DD date headings in log.md);
//  3. In OKF v0.3 bundles, non-reserved .md files without frontmatter or
//     without a non-empty type are skipped as non-concepts with a validator
//     advisory warning (§3.2 rule 2, §11.1); in v0.2 / unversioned bundles,
//     missing frontmatter or missing type remains a hard conformance error;
//  4. Trust/lifecycle/computation well-formedness is reported as advisories.
//
// It MUST NEVER reject a bundle for missing optional fields, unknown keys,
// unknown type values, broken cross-links, or trust-family absence (spec §11).
package validate

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/ghchinoy/binder/internal/okfrules"
	"github.com/ghchinoy/binder/pkg/okf"
)

// Result is the outcome of validating a bundle.
type Result struct {
	Root        string             `json:"root"`
	NumConcepts int                `json:"num_concepts"`
	NumReserved int                `json:"num_reserved"`
	Findings    []okfrules.Finding `json:"findings"`

	// ReservedStructureChecked reports whether the structure of reserved files
	// (index.md, log.md; spec §8/§9) was examined. True as of OKF v0.3 support
	// (issue #94): root index.md frontmatter, disallowed frontmatter on
	// subdirectory index.md / log.md, and ISO YYYY-MM-DD date headings in log.md
	// are verified.
	ReservedStructureChecked bool `json:"reserved_structure_checked"`
}

// Conformant reports whether the bundle satisfies the hard conformance rules
// (no error-severity findings).
func (r *Result) Conformant() bool {
	for _, f := range r.Findings {
		if f.Severity == okfrules.SeverityError {
			return false
		}
	}
	return true
}

// Errors returns only the hard-violation findings.
func (r *Result) Errors() []okfrules.Finding {
	var out []okfrules.Finding
	for _, f := range r.Findings {
		if f.Severity == okfrules.SeverityError {
			out = append(out, f)
		}
	}
	return out
}

// Advisories returns only the advisory findings.
func (r *Result) Advisories() []okfrules.Finding {
	var out []okfrules.Finding
	for _, f := range r.Findings {
		if f.Severity == okfrules.SeverityAdvisory {
			out = append(out, f)
		}
	}
	return out
}

// Bundle validates the bundle rooted at root. When spec is empty, the validator
// inspects the root index.md's declared okf_version (defaulting to okf.SpecV02
// for unversioned bundles so §12.1 / v0.2 expectations remain intact).
func Bundle(root string, codec okf.Codec, spec okf.SpecVersion) (*Result, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, &os.PathError{Op: "validate", Path: root, Err: os.ErrInvalid}
	}

	files, skippedSymlinks, err := okfrules.WalkMarkdownFilesChecked(root)
	if err != nil {
		return nil, err
	}
	var symlinkAdvisories []okfrules.Finding
	for _, rel := range skippedSymlinks {
		symlinkAdvisories = append(symlinkAdvisories, okfrules.Finding{
			ConceptID: rel,
			Severity:  okfrules.SeverityAdvisory,
			Message:   "skipped symlink resolving outside bundle root (spec §3.2)",
		})
	}

	// Detect effective spec version from root index.md if caller did not pin one.
	effectiveSpec := spec
	if effectiveSpec == "" {
		if declared := detectRootVersion(root, codec); declared != "" {
			effectiveSpec = declared
		} else {
			effectiveSpec = okfrules.SpecV02
		}
	}
	v03Mode := okfrules.CompareSpecVersion(effectiveSpec, okfrules.SpecV03) >= 0

	// Initialize Findings so a conformant bundle serializes to [] not null (#13).
	result := &Result{
		Root:                     root,
		Findings:                 []okfrules.Finding{},
		ReservedStructureChecked: true,
	}
	result.Findings = append(result.Findings, symlinkAdvisories...)

	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if evalRoot, serr := filepath.EvalSymlinks(absRoot); serr == nil {
		absRoot = evalRoot
	}

	for _, rel := range files {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return nil, err
		}
		if codec.IsReservedFile(rel) {
			result.NumReserved++
			result.Findings = append(result.Findings, validateReservedFile(absRoot, rel, raw, codec)...)
			continue
		}

		// Check whether the file opens a frontmatter block at all.
		if !hasFrontmatterFence(raw) {
			if v03Mode {
				// Spec §3.2 rule 2 & §11.1: non-concept .md file (e.g. README.md,
				// AGENTS.md, SKILL.md) is skipped with a validator warning and
				// does NOT fail bundle conformance.
				result.Findings = append(result.Findings, okfrules.Finding{
					ConceptID: strings.TrimSuffix(rel, ".md"),
					Severity:  okfrules.SeverityAdvisory,
					Message:   "skipped non-concept markdown file: no frontmatter (spec §3.2)",
				})
				continue
			}
			result.NumConcepts++
			result.Findings = append(result.Findings, okfrules.Finding{
				ConceptID: strings.TrimSuffix(rel, ".md"),
				Severity:  okfrules.SeverityError,
				Message:   "unparseable or missing YAML frontmatter (spec §11.1): missing frontmatter: document does not start with '---'",
			})
			continue
		}

		c, err := codec.ParseConcept(rel, raw)
		if err != nil {
			result.NumConcepts++
			result.Findings = append(result.Findings, okfrules.Finding{
				ConceptID: strings.TrimSuffix(rel, ".md"),
				Severity:  okfrules.SeverityError,
				Message:   "unparseable or missing YAML frontmatter (spec §11.1): " + err.Error(),
			})
			continue
		}

		if strings.TrimSpace(c.Type) == "" {
			if v03Mode {
				result.Findings = append(result.Findings, okfrules.Finding{
					ConceptID: c.ID,
					Severity:  okfrules.SeverityAdvisory,
					Message:   "skipped non-concept markdown file: missing non-empty 'type' (spec §3.2)",
				})
				continue
			}
			result.NumConcepts++
			result.Findings = append(result.Findings, okfrules.Finding{
				ConceptID: c.ID,
				Severity:  okfrules.SeverityError,
				Message:   "missing non-empty 'type' (spec §11.2)",
			})
			result.Findings = append(result.Findings, okfrules.ValidateTrust(c, effectiveSpec)...)
			continue
		}

		result.NumConcepts++
		// Trust well-formedness and §6.2 path-field resolution are advisory only;
		// never a rejection reason (§11).
		result.Findings = append(result.Findings, okfrules.ValidateTrust(c, effectiveSpec)...)
		result.Findings = append(result.Findings, validatePathFields(absRoot, c, !v03Mode)...)
	}
	return result, nil
}

func detectRootVersion(root string, codec okf.Codec) okf.SpecVersion {
	raw, err := os.ReadFile(filepath.Join(root, "index.md"))
	if err != nil || !hasFrontmatterFence(raw) {
		return ""
	}
	c, err := codec.ParseConcept("index.md", raw)
	if err != nil || c.Frontmatter == nil {
		return ""
	}
	if v, ok := c.Frontmatter.Get("okf_version"); ok {
		if s := strings.TrimSpace(okfrules.AsString(v)); s != "" {
			return okf.SpecVersion(s)
		}
	}
	return ""
}

var (
	logDateHeadingRE = regexp.MustCompile(`^##[ \t]+(.+?)[ \t]*$`)
	spdxExprRE       = regexp.MustCompile(`^[A-Za-z0-9.+-]+( (AND|OR|WITH) [A-Za-z0-9.+-]+)*$`)
	uriSchemeRE      = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
)

// validateReservedFile validates reserved index.md (§8, §8.1) and log.md (§9)
// conformance rules per spec §11.1 item 2 (issue #94):
//   - Root index.md MAY have frontmatter; when present, it MUST parse as a YAML mapping,
//     and license (when present) SHOULD be an SPDX expression or an existing bundle file (§8.1).
//   - Subdirectory index.md MUST NOT have frontmatter (§8).
//   - log.md MUST NOT have frontmatter (§9), its ## date headings MUST use YYYY-MM-DD,
//     and entries SHOULD be ordered newest-first (§9).
func validateReservedFile(absRoot, rel string, raw []byte, codec okf.Codec) []okfrules.Finding {
	var out []okfrules.Finding
	base := path.Base(rel)

	if base == "index.md" {
		if rel == "index.md" {
			if hasFrontmatterFence(raw) {
				c, err := codec.ParseConcept(rel, raw)
				if err != nil {
					out = append(out, okfrules.Finding{
						ConceptID: rel,
						Severity:  okfrules.SeverityError,
						Message:   "root index.md frontmatter failed to parse (spec §8.1/§11.1): " + err.Error(),
					})
				} else if c != nil && c.Frontmatter != nil {
					if rawLic, ok := c.Frontmatter.Get("license"); ok && rawLic != nil {
						lic := strings.TrimSpace(okfrules.AsString(rawLic))
						if lic != "" && !spdxExprRE.MatchString(lic) && !pathFieldResolves(absRoot, rel, lic, false) {
							out = append(out, okfrules.Finding{
								ConceptID: rel,
								Severity:  okfrules.SeverityAdvisory,
								Message:   fmt.Sprintf("root index.md license %q is not an SPDX expression or an existing file in the bundle (spec §8.1)", lic),
							})
						}
					}
				}
			}
			return out
		}
		if hasFrontmatterFence(raw) {
			out = append(out, okfrules.Finding{
				ConceptID: rel,
				Severity:  okfrules.SeverityError,
				Message:   "subdirectory index.md must not contain frontmatter (spec §8/§11.1)",
			})
		}
		return out
	}

	if base == "log.md" {
		if hasFrontmatterFence(raw) {
			out = append(out, okfrules.Finding{
				ConceptID: rel,
				Severity:  okfrules.SeverityError,
				Message:   "log.md must not contain frontmatter (spec §9/§11.1)",
			})
		}
		text := strings.TrimPrefix(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\uFEFF")
		inFence := false
		var prevDate string
		for _, line := range strings.Split(text, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
				inFence = !inFence
				continue
			}
			if inFence {
				continue
			}
			m := logDateHeadingRE.FindStringSubmatch(trimmed)
			if m == nil {
				continue
			}
			heading := strings.TrimSpace(m[1])
			if _, err := time.Parse("2006-01-02", heading); err != nil {
				out = append(out, okfrules.Finding{
					ConceptID: rel,
					Severity:  okfrules.SeverityError,
					Message:   fmt.Sprintf("log.md date heading %q does not use ISO 8601 YYYY-MM-DD form (spec §9/§11.1)", heading),
				})
				continue
			}
			if prevDate != "" && heading > prevDate {
				out = append(out, okfrules.Finding{
					ConceptID: rel,
					Severity:  okfrules.SeverityAdvisory,
					Message:   fmt.Sprintf("log.md date headings should be newest-first (spec §9): %s follows %s", heading, prevDate),
				})
			}
			prevDate = heading
		}
	}
	return out
}

// validatePathFields checks OKF §6.2 path fields on a concept (resource,
// superseded_by, computation, sources[].resource, executor.resource,
// attester.resource), emitting advisories when a non-URI path does not resolve
// to an existing file inside the bundle root (parity with upstream W116).
func validatePathFields(absRoot string, c *okf.Concept, allowV02Fallback bool) []okfrules.Finding {
	if c == nil || c.Frontmatter == nil {
		return nil
	}
	var out []okfrules.Finding
	check := func(field, raw string) {
		val := strings.TrimSpace(raw)
		if val == "" || strings.HasPrefix(val, "#") || uriSchemeRE.MatchString(val) {
			return
		}
		if !pathFieldResolves(absRoot, c.RelPath, val, allowV02Fallback) {
			out = append(out, okfrules.Finding{
				ConceptID: c.ID,
				Severity:  okfrules.SeverityAdvisory,
				Message:   fmt.Sprintf("%s %q does not resolve to a file in the bundle (spec §6.2)", field, val),
			})
		}
	}

	for _, k := range []string{"resource", "superseded_by", "computation"} {
		if v, ok := c.Frontmatter.Get(k); ok && v != nil {
			check(k, okfrules.AsString(v))
		}
	}
	for i, s := range c.Trust.Sources {
		check(fmt.Sprintf("sources[%d].resource", i), s.Resource)
	}
	for _, k := range []string{"executor", "attester"} {
		if v, ok := c.Frontmatter.Get(k); ok && v != nil {
			if m, ok := v.(map[string]any); ok {
				check(k+".resource", okfrules.AsString(m["resource"]))
			} else if om, ok := v.(*okf.OrderedMap); ok {
				if rv, rok := om.Get("resource"); rok {
					check(k+".resource", okfrules.AsString(rv))
				}
			}
		}
	}
	return out
}

func pathFieldResolves(absRoot, declRel, target string, allowV02Fallback bool) bool {
	t := target
	if idx := strings.IndexByte(t, '#'); idx >= 0 {
		t = t[:idx]
	}
	if t == "" {
		return true
	}
	if unescaped, err := url.PathUnescape(t); err == nil {
		t = unescaped
	}
	tryRel := func(rel string) bool {
		cleaned := path.Clean(rel)
		if cleaned == "" || cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
			return false
		}
		full := filepath.Join(absRoot, filepath.FromSlash(cleaned))
		resolved, err := filepath.EvalSymlinks(full)
		if err != nil {
			return false
		}
		relToRoot, err := filepath.Rel(absRoot, resolved)
		if err != nil || relToRoot == ".." || strings.HasPrefix(relToRoot, ".."+string(filepath.Separator)) {
			return false
		}
		_, err = os.Stat(resolved)
		return err == nil
	}

	if strings.HasPrefix(t, "/") {
		return tryRel(strings.TrimPrefix(t, "/"))
	}
	if tryRel(path.Join(path.Dir(declRel), t)) {
		return true
	}
	if allowV02Fallback {
		return tryRel(t)
	}
	return false
}

func hasFrontmatterFence(raw []byte) bool {
	text := strings.TrimPrefix(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\uFEFF")
	firstLine := text
	if idx := strings.IndexAny(text, "\r\n"); idx >= 0 {
		firstLine = text[:idx]
	}
	return firstLine == "---"
}
