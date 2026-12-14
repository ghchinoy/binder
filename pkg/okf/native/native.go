// Package native is binder's own OKF v0.3 / v0.2 codec, reproduced from the spec
// with go.yaml.in/yaml/v3 (standard YAML frontmatter) and goldmark (markdown links).
// It implements okf.Codec and okfrules.LinkGraph and is the default codec, selected
// once at the composition root (cmd/root.go) and injected as an interface.
//
// It is the SOLE Phase-1 codec (design decision A / R-2 reversed): a
// community-core adapter over an external OKF library is a deferred, optional
// slot behind the same interfaces, to be added only if it is first validated
// against real-world YAML (the check that ruled factile out of Phase 1). The bar
// such an adapter must clear is LOSSLESSNESS — unknown keys and authored
// attestation values survive a round-trip and are never silently dropped (spec
// §4.1, §10.5, §11) — not byte-identity. Byte-identity is the mechanism THIS
// codec happens to use to reach that bar safely; it is not a requirement OKF
// imposes, nor a promise binder makes to its users.
//
// Frontmatter preservation (design-v2 §3.2 — an internal property of this codec,
// not a project guarantee): parsing preserves every key/value and the top-level
// key order. Unmodified frontmatter is re-emitted from the original source bytes
// verbatim, so nested-mapping key order and scalar quoting/folding style survive
// exactly. Re-emitting the source bytes is how the codec stays lossless over
// families it does not model well enough to re-encode (the trust and Attested
// Computation families above all), and it keeps rewrites diffable. When the
// converter changes or adds a TOP-LEVEL key (e.g. a `generated` stamp), the
// mapping is rebuilt from the original order-preserving *yaml.Node: every
// unchanged top-level key reuses its source subtree verbatim, so nested-map key
// order and list-item order are preserved at every level; only the added/changed
// values are encoded fresh, deterministically.
package native

import (
	"bytes"
	"fmt"
	"net/url"
	"path"
	"reflect"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/ghchinoy/binder/internal/okfrules"
	"github.com/ghchinoy/binder/pkg/okf"
)

// Codec implements okf.Codec and okfrules.LinkGraph.
type Codec struct{}

// New returns the native OKF v0.2 codec.
func New() *Codec { return &Codec{} }

var (
	_ okf.Codec          = (*Codec)(nil)
	_ okfrules.LinkGraph = (*Codec)(nil)
)

// ParseConcept splits the frontmatter/body of raw, parses the frontmatter with
// yaml.v3 (preserving top-level key order and every key/value), retains the
// original frontmatter bytes so Serialize can re-emit them verbatim, and
// projects TrustSignals. It errors only for structural non-conformance (spec
// §11.1): missing or unterminated frontmatter, or invalid YAML.
func (c *Codec) ParseConcept(relPath string, raw []byte) (*okf.Concept, error) {
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	fmText, body, err := splitFrontmatter(text)
	if err != nil {
		return nil, err
	}

	// Issue #123, Option C2, edit 2 of 2: normalise a lone "\r" to "\n" ONLY
	// within the frontmatter region. CRLF was already collapsed above, so every
	// remaining "\r" in fmText is a lone CR. yaml.v3 counts a lone CR as a line
	// break but spliceFrontmatter's line model (SplitAfter on "\n") does not, so
	// the two disagree on line numbers and the splice silently corrupts or bricks
	// the file. Normalising here makes the one line model the codec relies on
	// hold by construction, and keeps the byte-preserving splice untouched.
	//
	// The BODY is deliberately NOT normalised: body bytes, lone CRs included,
	// survive verbatim. That is precisely what distinguishes C2 from C1 (which
	// normalised the whole document). See TestLoneCRBody_PreservedUnderC2. This
	// extends the already-ratified CRLF→LF frontmatter normalisation to the one
	// line ending the codec previously forgot; it is a disclosed residual bound,
	// not an accident.
	fmText = strings.ReplaceAll(fmText, "\r", "\n")

	fm, err := parseFrontmatter(fmText)
	if err != nil {
		return nil, err
	}

	id, _ := c.ConceptIDFromRel(relPath)
	typ := okfrules.AsString(mapGet(fm, "type"))
	con := &okf.Concept{
		ID:                  id,
		RelPath:             relPath,
		Type:                typ,
		Frontmatter:         fm,
		OriginalFrontmatter: []byte(fmText),
		Body:                body,
	}
	con.Trust = okfrules.ProjectTrust(fm, typ)
	return con, nil
}

// Serialize renders a Concept to bytes. Unmodified frontmatter is emitted
// verbatim from OriginalFrontmatter; modified or synthesised frontmatter is
// re-encoded deterministically with a 2-space indent.
func (c *Codec) Serialize(con *okf.Concept) ([]byte, error) {
	fmBytes, err := c.encodeFrontmatter(con)
	if err != nil {
		return nil, err
	}
	body := strings.ReplaceAll(con.Body, "\r\n", "\n")

	var b bytes.Buffer
	b.WriteString("---\n")
	b.Write(fmBytes)
	if !bytes.HasSuffix(fmBytes, []byte("\n")) {
		b.WriteString("\n")
	}
	b.WriteString("---\n")
	// Emit the body exactly as it arrived. The body already carries its own
	// leading separator from the source (splitFrontmatter returns everything after
	// the closing fence, blank line included when present), so for a PARSED concept
	// re-encoding must add nothing here: inserting a blank line corrupts the
	// frontmatter/body boundary on every rewrite — a value overwrite, an appended
	// key, even a pure round-trip — turning a body that abutted the fence into one
	// preceded by a spurious blank. The insertion below is a synthesis convenience
	// for converter-built concepts ONLY (OriginalFrontmatter nil, e.g. plain
	// markdown with no fence), where a blank conventionally separates the
	// synthesised frontmatter from the body. The `== nil` gate is LOAD-BEARING, not
	// redundant: dropping it re-introduces the round-trip corruption, and deleting
	// the whole block regresses six converter-synthesis test artifacts that rely on
	// that conventional blank. See TestByteFaithfulBodyBoundary.
	if con.OriginalFrontmatter == nil && body != "" && !strings.HasPrefix(body, "\n") {
		b.WriteString("\n")
	}
	b.WriteString(body)
	return b.Bytes(), nil
}

func (c *Codec) encodeFrontmatter(con *okf.Concept) ([]byte, error) {
	// No source frontmatter (converter-synthesised concept): encode the ordered
	// map deterministically.
	if len(con.OriginalFrontmatter) == 0 {
		return encodeOrderedMap(con.Frontmatter)
	}

	// Re-parse the original block to its order-preserving *yaml.Node tree (plus a
	// plain-value OrderedMap for equality checks). If it is no longer a mapping we
	// can round-trip, fall back to a clean encode.
	origRoot, origOM, err := parseFrontmatterNode(string(con.OriginalFrontmatter))
	if err != nil {
		return encodeOrderedMap(con.Frontmatter)
	}

	// Fast path: nothing the converter touched changed the frontmatter — emit the
	// original bytes verbatim, so scalar quoting/folding style is preserved too.
	if orderedMapEqual(origOM, con.Frontmatter) {
		return con.OriginalFrontmatter, nil
	}

	// Something changed at the TOP level (e.g. a synthesised `generated` stamp, a
	// defaulted `type`/`title`, an appended `status`). Re-emit each unchanged
	// top-level key from its ORIGINAL SOURCE BYTES and encode only the
	// added/changed keys freshly. Splicing source text — rather than reusing
	// yaml.Node values and re-encoding — is the only mechanism that is truly
	// byte-faithful: yaml.v3's encoder does not preserve flow-mapping interior
	// spacing (`{ a: b }` → `{a: b}`), re-decides scalar quoting, drops the
	// `!!timestamp` tag (retyping it to `!!str`), and loses top-level head
	// comments. This applies to ALL pre-existing frontmatter, with no key
	// singled out (design-v2 §3.2).
	return spliceFrontmatter(string(con.OriginalFrontmatter), origRoot, origOM, con.Frontmatter)
}

// spliceFrontmatter reconstructs a frontmatter block that is byte-identical to
// the source for every UNCHANGED top-level key and freshly encoded only for
// added or changed keys. It relies on the source line numbers yaml.v3 records on
// every node: each top-level key's block spans from its own line (and any head
// comment/blank lines preceding it) through the last source line of its value.
//
// Layout of the output, in order:
//   - the prefix: any comment/blank lines before the first key (defect A: these
//     top-level head comments were previously dropped);
//   - each pre-existing key IN SOURCE ORDER — verbatim when its value is
//     unchanged, else its head-comment lines verbatim followed by a fresh encode;
//   - any trailing comment/blank lines after the last key's value;
//   - each key present in fm but absent from the source, freshly encoded, in fm
//     order (the additive keys enrich/convert appended).
func spliceFrontmatter(fmText string, origRoot *yaml.Node, origOM, fm *okf.OrderedMap) ([]byte, error) {
	// Defence in depth (issue #123, plan §1.3). The splice indexes its line array
	// with yaml.v3's line numbers, which count a lone "\r" as a break; this line
	// array does not. ParseConcept normalises the frontmatter region so no "\r"
	// can reach here, making this branch unreachable by construction. It is an
	// ERROR rather than a silent repair on purpose: a future regression at the
	// normalisation boundary then fails LOUDLY (P46) instead of destroying keys
	// quietly. See TestSpliceRefusesCarriageReturn.
	if strings.IndexByte(fmText, '\r') >= 0 {
		return nil, fmt.Errorf("spliceFrontmatter: frontmatter text contains a carriage return; " +
			"the line model was not normalised before splicing (issue #123 guard)")
	}
	lines := strings.SplitAfter(fmText, "\n") // each element keeps its trailing "\n"

	type span struct {
		key             string
		keyLine, valEnd int        // 0-indexed line indices into lines
		valNode         *yaml.Node // original value node, for sibling-level splicing
	}
	var pairs []span
	for i := 0; i+1 < len(origRoot.Content); i += 2 {
		kn, vn := origRoot.Content[i], origRoot.Content[i+1]
		keyLine := kn.Line - 1
		valEnd := maxNodeLine(vn, lines) - 1
		if valEnd < keyLine {
			valEnd = keyLine
		}
		// A multi-line FLOW collection closes on a line ("]" / "}" on its own line)
		// that no yaml.v3 node reports, so maxNodeLine stops one line short. Left
		// uncorrected, that closing line is disowned by this key: it leaks into the
		// next span or the trailing region, and the value's own source region is
		// handed to the splice without its closer — the flow match fails, the value
		// is re-encoded, and the orphan "]" is emitted as stray bytes, producing
		// UNPARSEABLE output. Extend valEnd to the line where the flow delimiters
		// balance so the full value span (closer included) belongs to this key.
		if vn.Style&yaml.FlowStyle != 0 &&
			(vn.Kind == yaml.SequenceNode || vn.Kind == yaml.MappingNode) {
			if e, ok := flowCloseLine(lines, vn.Line-1); ok && e > valEnd {
				valEnd = e
			}
		}
		pairs = append(pairs, span{kn.Value, keyLine, valEnd, vn})
	}
	// No parseable top-level keys (empty/degenerate block): fall back to a clean
	// deterministic encode of the desired map.
	if len(pairs) == 0 {
		return encodeOrderedMap(fm)
	}

	inSource := make(map[string]bool, len(pairs))
	for _, p := range pairs {
		inSource[p.key] = true
	}

	var out bytes.Buffer
	ensureNL := func() {
		if b := out.Bytes(); len(b) > 0 && b[len(b)-1] != '\n' {
			out.WriteByte('\n')
		}
	}
	joinLines := func(lo, hi int) string {
		if lo < 0 {
			lo = 0
		}
		if hi > len(lines) {
			hi = len(lines)
		}
		if lo >= hi {
			return ""
		}
		return strings.Join(lines[lo:hi], "")
	}

	firstKeyLine := pairs[0].keyLine
	out.WriteString(joinLines(0, firstKeyLine)) // prefix (top-level head comments)

	for j, p := range pairs {
		spanStart := firstKeyLine
		if j > 0 {
			spanStart = pairs[j-1].valEnd + 1
		}
		v, present := fm.Get(p.key)
		if !present {
			continue // key removed from the desired map: drop its source block
		}
		ov, _ := origOM.Get(p.key)
		if reflect.DeepEqual(ov, v) {
			out.WriteString(joinLines(spanStart, p.valEnd+1)) // unchanged: verbatim
			continue
		}
		// Changed key. Keep the head-comment region verbatim either way.
		out.WriteString(joinLines(spanStart, p.keyLine))
		// Sibling-level preservation: when the value is a CHANGED block sequence
		// (e.g. a `verified` list with a stamp appended), re-emit the unchanged
		// entries from their ORIGINAL bytes and encode only the added/changed
		// entries freshly. The pre-existing entries — which can be human
		// attestations — must not be reshaped just because a neighbour arrived.
		if items, ok := spliceSequenceItems(p.keyLine, p.valNode, v, lines); ok {
			out.WriteString(joinLines(p.keyLine, p.keyLine+1)) // the "key:" line verbatim
			out.Write(items)
			continue
		}
		// Same sibling-level preservation for the two shapes the block-sequence
		// splice above cannot address by whole source lines: a FLOW sequence
		// (`verified: [{…}]`, single- or multi-line) and a FLOW mapping
		// (`verified: {…}`) that convert.applyVerifiedBy normalized to a []any
		// before appending (valEnd already covers a multi-line closer). Both are
		// re-emitted as a block sequence whose pre-existing entries are copied
		// verbatim from their source bytes, so a human attestation keeps its flow
		// style, {by,at} order, and !!timestamp tag when a neighbour is added. It
		// is general: no key is singled out.
		if block, ok := spliceFlowContainerToBlock(p.key, p.valNode, v,
			joinLines(p.keyLine, p.valEnd+1)); ok {
			ensureNL()
			out.Write(block)
			continue
		}
		// And for a BLOCK (dash-less) nested mapping — `verified:` followed by
		// indented `by:`/`at:` lines — likewise normalized to a []any by
		// applyVerifiedBy. It cannot be byte-identical (a lone mapping value must
		// gain a `- ` marker and one indent level to become a sequence item), but
		// its sub-entry lines are copied from source and re-indented, so the
		// pre-existing attestation's tokens, sub-key order, and `!!timestamp` tag
		// survive verbatim — only the block framing changes.
		if block, ok := spliceBlockMapToSeq(p.key, p.valNode, v, lines); ok {
			ensureNL()
			out.Write(block)
			continue
		}
		// Otherwise re-encode the whole value fresh.
		fresh, err := encodeOrderedMapPair(p.key, v)
		if err != nil {
			return nil, err
		}
		ensureNL()
		out.Write(fresh)
	}

	// Trailing comment/blank lines after the last key's value.
	out.WriteString(joinLines(pairs[len(pairs)-1].valEnd+1, len(lines)))

	// Additive keys (present in fm, absent from source), in fm order.
	for _, k := range fm.Keys() {
		if inSource[k] {
			continue
		}
		v, _ := fm.Get(k)
		fresh, err := encodeOrderedMapPair(k, v)
		if err != nil {
			return nil, err
		}
		ensureNL()
		out.Write(fresh)
	}
	return out.Bytes(), nil
}

// spliceSequenceItems re-emits a changed BLOCK sequence entry-by-entry, keeping
// each unchanged leading item byte-identical to the source and encoding only the
// added or changed items freshly. It returns ok=false — signalling the caller to
// fall back to a whole-value re-encode — when the value is not a block sequence
// this mechanism can safely address by source line (a single-line flow sequence,
// an empty source sequence, a non-slice desired value, or an item span this
// simple line model cannot bound). This is the sibling-preservation guarantee
// for the append path, and it is general: no key is singled out.
//
// The source lines BEFORE the first entry (after keyLine) and BETWEEN two
// entries (a blank separator, a comment) are carried verbatim along with the
// entry that follows them, so an append leaves every pre-existing byte of the
// sequence unchanged — the strictly-additive invariant the verified-sequence
// trust guarantee rests on (issues #142, #191). See
// TestVerifiedAppendIsStrictlyAdditive. Because those lines attach to the
// FOLLOWING entry, a desired list SHORTER than the source (a removal) also
// returns ok=false: see the guard below and
// TestSequenceRemovalDoesNotMisattributeTrivia.
func spliceSequenceItems(keyLine int, valNode *yaml.Node, desired any, lines []string) ([]byte, bool) {
	if valNode == nil || valNode.Kind != yaml.SequenceNode {
		return nil, false
	}
	if valNode.Style&yaml.FlowStyle != 0 {
		return nil, false // single-line flow sequence: not line-addressable
	}
	want, ok := desired.([]any)
	if !ok {
		return nil, false
	}
	items := valNode.Content
	if len(items) == 0 {
		return nil, false
	}
	// Entries DISAPPEARED. The gap lines below are attached to the entry that
	// FOLLOWS them, which is right for an append but wrong for a removal: the
	// trivia introducing a removed entry would be re-emitted in front of a
	// DIFFERENT entry — a comment about the dropped attestation left annotating
	// its neighbour. Silently mis-attributing trivia in a trust-bearing sequence
	// is worse than dropping it, so hand a shrinking list to the safe whole-value
	// re-encode instead. No caller shrinks a frontmatter list today (they are all
	// append-preserving-prefix), but this helper is general by contract, so the
	// property is enforced here rather than assumed of the next caller.
	if len(want) < len(items) {
		return nil, false
	}
	// Derive the block "- " marker indent from the first item's source line; the
	// dash is the first non-space rune. Bail if the line is not shaped that way.
	first := items[0].Line - 1
	if first < 0 || first >= len(lines) {
		return nil, false
	}
	dash := strings.IndexByte(lines[first], '-')
	if dash < 0 || strings.TrimSpace(lines[first][:dash]) != "" {
		return nil, false
	}
	indent := lines[first][:dash]

	var b bytes.Buffer
	// cursor is the next source line this splice has not yet consumed. Starting at
	// keyLine+1 (immediately after the "key:" line that spliceFrontmatter emits)
	// and copying each item from [cursor, end] rather than from [item.Line-1, end]
	// carries both the lines BEFORE the first entry (issue #191) and the lines
	// BETWEEN two entries (issue #142) — a blank separator, a comment — with the
	// entry that follows them, instead of dropping them on the floor. Those lines
	// are pre-existing bytes of a trust-bearing sequence, and an append has to be
	// strictly additive: every prior byte survives, only the stamp is new.
	cursor := keyLine + 1
	if cursor < 0 || cursor > first {
		cursor = first
	}
	for i, dv := range want {
		if i < len(items) {
			start := items[i].Line - 1
			end := maxNodeLine(items[i], lines) - 1
			if start < 0 || end < start || end >= len(lines) || start < cursor {
				return nil, false
			}
			// The gap lines preceding this item are pre-existing bytes: copy them
			// verbatim whether or not the item itself survives.
			b.WriteString(strings.Join(lines[cursor:start], ""))
			cursor = end + 1
			if reflect.DeepEqual(nodeToValue(items[i]), dv) {
				b.WriteString(strings.Join(lines[start:end+1], ""))
				continue
			}
			// A CHANGED item is re-encoded, so its own source lines are consumed
			// (not emitted) — otherwise the next gap copy would re-emit them.
		}
		fresh, err := encodeSeqItem(dv, indent)
		if err != nil {
			return nil, false
		}
		b.Write(fresh)
	}
	return b.Bytes(), true
}

// spliceFlowContainerToBlock re-emits a changed value whose SOURCE node is a
// flow SEQUENCE (`verified: [{…}]`, on one line or spread across several) or a
// flow MAPPING (`verified: {…}`) as a block sequence, keeping each unchanged
// leading entry
// byte-identical to the source and encoding only the added or changed entries
// freshly. It exists because yaml.v3 cannot re-emit these shapes faithfully — it
// drops flow interior spacing, reorders sub-keys, and retypes `!!timestamp` ->
// `!!str` — so, exactly like the block-sequence splice, the pre-existing entries
// (which can be human attestations) are copied from their source bytes rather
// than re-encoded. convert.applyVerifiedBy normalizes a bare {by,at} mapping to a
// one-element []any before appending, so the flow-mapping case arrives here with
// desired of type []any and a single leading source entry.
//
// It returns the full "key:\n  - …\n" block and ok=true, or ok=false to let the
// caller fall back to a whole-value re-encode (a non-[]any desired value, a
// non-flow node, a source it cannot bound, or item counts that disagree with the
// parsed node — anything this line model cannot address safely). region is the
// exact source text of the key's own line(s), including the "key:" prefix. It is
// general: no key is singled out.
func spliceFlowContainerToBlock(key string, valNode *yaml.Node, desired any, region string) ([]byte, bool) {
	if valNode == nil {
		return nil, false
	}
	want, ok := desired.([]any)
	if !ok {
		return nil, false
	}
	flowText, ok := scanFlowValue(region)
	if !ok {
		return nil, false
	}
	var srcTexts []string
	var srcVals []any
	switch {
	case valNode.Kind == yaml.SequenceNode && valNode.Style&yaml.FlowStyle != 0:
		parts, ok := splitFlowSeqItems(flowText)
		if !ok || len(parts) != len(valNode.Content) {
			return nil, false
		}
		srcTexts = parts
		for _, c := range valNode.Content {
			srcVals = append(srcVals, nodeToValue(c))
		}
	case valNode.Kind == yaml.MappingNode && valNode.Style&yaml.FlowStyle != 0:
		if len(flowText) == 0 || flowText[0] != '{' {
			return nil, false
		}
		srcTexts = []string{flowText}
		srcVals = []any{nodeToValue(valNode)}
	default:
		return nil, false
	}

	const indent = "  " // block items under a top-level key: 2-space marker indent
	var b bytes.Buffer
	b.WriteString(key)
	b.WriteString(":\n")
	for i, dv := range want {
		if i < len(srcVals) && reflect.DeepEqual(srcVals[i], dv) {
			b.WriteString(indent)
			b.WriteString("- ")
			b.WriteString(srcTexts[i]) // pre-existing entry, verbatim source bytes
			b.WriteByte('\n')
			continue
		}
		fresh, err := encodeSeqItem(dv, indent)
		if err != nil {
			return nil, false
		}
		b.Write(fresh)
	}
	return b.Bytes(), true
}

// flowCloseLine returns the 0-indexed line index of the line that carries the
// closing delimiter of the flow collection beginning at or after startLine. It
// concatenates the source from startLine, finds the first '{'/'[' and its
// matching close via matchFlow (which honors nesting and quoted scalars across
// newlines), then maps that byte offset back to a line index by counting the
// newlines that precede it. ok is false when there is no flow delimiter or it
// never balances. Used only to correct valEnd for multi-line flow values, so the
// closing "]"/"}" line is owned by the value and never leaks.
func flowCloseLine(lines []string, startLine int) (int, bool) {
	if startLine < 0 {
		startLine = 0
	}
	if startLine >= len(lines) {
		return 0, false
	}
	region := strings.Join(lines[startLine:], "")
	start := strings.IndexAny(region, "{[")
	if start < 0 {
		return 0, false
	}
	end, ok := matchFlow(region, start)
	if !ok {
		return 0, false
	}
	return startLine + strings.Count(region[:end], "\n"), true
}

// scanFlowValue returns the substring of region beginning at its first flow
// delimiter ('{' or '[') and ending at the matching close, honoring single- and
// double-quoted scalars. It operates on bytes and matches only ASCII delimiters,
// so multi-byte (e.g. CJK) content inside values cannot produce a false match.
// ok is false when there is no flow delimiter or it does not balance.
func scanFlowValue(region string) (string, bool) {
	start := strings.IndexAny(region, "{[")
	if start < 0 {
		return "", false
	}
	end, ok := matchFlow(region, start)
	if !ok {
		return "", false
	}
	return region[start : end+1], true
}

// commentEnd reports whether the '#' at s[i] begins a YAML comment and, if so,
// returns the index of the '\n' that ends it (or len(s) if the comment runs to
// the end of s). Per the YAML rule, a '#' begins a comment only when it is at the
// start of the line OR is preceded by whitespace; a '#' with a non-space neighbour
// ("a#b") is an ordinary character. The caller must only invoke this OUTSIDE a
// quoted scalar, so a '#' inside quotes ("x #1") is never treated as a comment.
// The terminating newline is a structural separator and is NOT part of the span.
func commentEnd(s string, i int) (int, bool) {
	if i < 0 || i >= len(s) || s[i] != '#' {
		return 0, false
	}
	if i > 0 {
		// '\r' is load-bearing, not dead. ParseConcept only collapses "\r\n"→"\n";
		// a LONE '\r' (a classic-Mac break, or a stray CR) survives into
		// OriginalFrontmatter, and yaml.v3 accepts it as a line break, so such
		// input reaches this scanner with a '#' directly after a '\r'. Dropping
		// this case makes a line-start comment after a lone CR read as ordinary
		// text, which re-breaks a changed multi-line flow sequence into
		// unparseable output. See TestCommentEnd/after_carriage_return and
		// TestByteFaithfulLoneCRLineStartCommentReparses.
		switch s[i-1] {
		case ' ', '\t', '\n', '\r':
		default:
			return 0, false // "a#b": not a comment
		}
	}
	if nl := strings.IndexByte(s[i:], '\n'); nl >= 0 {
		return i + nl, true
	}
	return len(s), true
}

// matchFlow returns the index of the flow delimiter that closes the one at
// position start, honoring nested delimiters, quoted scalars, and interior YAML
// comments (a '#' comment can carry a stray ']' or '}' that must not be counted
// into the depth). ok is false if start is not a '{'/'[' or the delimiters never
// balance.
//
// Quoting follows YAML's two scalar rules exactly, because a mis-detected string
// end lets a ',', ']'/'}', or '#' INSIDE a scalar be read as structure: a
// double-quoted string escapes a '"' with a backslash (`"a\"b"`), so a '\' skips
// the next byte; a single-quoted string has no backslash escape and instead
// writes a literal quote as a doubled pair, which the toggle (close then
// immediately reopen) already handles.
func matchFlow(s string, start int) (int, bool) {
	if start < 0 || start >= len(s) {
		return 0, false
	}
	switch s[start] {
	case '{', '[':
	default:
		return 0, false
	}
	depth := 0
	var q byte // 0, '\'' or '"' when inside a quoted scalar
	for i := start; i < len(s); i++ {
		c := s[i]
		if q != 0 {
			if q == '"' && c == '\\' {
				i++ // '\' escapes the next byte; an escaped '"' is not a close
				continue
			}
			if c == q {
				q = 0
			}
			continue
		}
		if c == '#' {
			if e, ok := commentEnd(s, i); ok {
				i = e - 1 // skip the comment; the loop's i++ lands on the newline
				continue
			}
		}
		switch c {
		case '\'', '"':
			q = c
		case '{', '[':
			depth++
		case '}', ']':
			depth--
			if depth == 0 {
				return i, true
			}
		}
	}
	return 0, false
}

// splitFlowSeqItems splits a flow sequence ("[ … ]") into its top-level item
// substrings, honoring nested flow delimiters and quoted scalars, and trims the
// surrounding whitespace of each. Interior YAML comments are dropped: a '#'
// comment (outside quotes, at line-start or after whitespace) is excluded from
// item text and its content — including any comma or bracket it carries — never
// affects the split. Quoting follows YAML exactly (see matchFlow): a '\' inside a
// double-quoted scalar escapes the next byte, so an escaped '"' is copied
// verbatim and never mistaken for the string end. It returns ok=false if seq is
// not a flow sequence. An empty sequence ("[]") yields no items.
func splitFlowSeqItems(seq string) ([]string, bool) {
	if len(seq) < 2 || seq[0] != '[' || seq[len(seq)-1] != ']' {
		return nil, false
	}
	inner := seq[1 : len(seq)-1]
	var items []string
	var cur strings.Builder
	depth := 0
	var q byte
	flush := func() {
		if s := strings.TrimSpace(cur.String()); s != "" {
			items = append(items, s)
		}
		cur.Reset()
	}
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		if q != 0 {
			cur.WriteByte(c)
			if q == '"' && c == '\\' && i+1 < len(inner) {
				i++
				cur.WriteByte(inner[i]) // copy the escaped byte verbatim
				continue
			}
			if c == q {
				q = 0
			}
			continue
		}
		if c == '#' {
			if e, ok := commentEnd(inner, i); ok {
				i = e - 1 // skip the comment; the loop's i++ lands on the newline
				continue
			}
		}
		switch c {
		case '\'', '"':
			q = c
			cur.WriteByte(c)
		case '{', '[':
			depth++
			cur.WriteByte(c)
		case '}', ']':
			depth--
			cur.WriteByte(c)
		case ',':
			if depth == 0 {
				flush()
			} else {
				cur.WriteByte(c)
			}
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	return items, true
}

// spliceBlockMapToSeq re-emits a changed value whose SOURCE node is a BLOCK
// (dash-less) mapping — `verified:` followed by indented `by:`/`at:` lines — that
// convert.applyVerifiedBy normalized to a one-element []any before appending. The
// pre-existing entry's source lines are copied and re-indented into the first
// block-sequence item, and only the appended/changed entries are encoded fresh.
// Unlike the flow and block-sequence paths this is NOT byte-identical — a lone
// mapping value must acquire a `- ` marker and one further indent level to become
// a sequence item — but the sub-entry TOKENS, sub-key order, and scalar tags
// (an `!!timestamp` never becomes an `!!str`) are preserved verbatim; only the
// block framing changes. It returns ok=false (fall back to a whole-value
// re-encode) for anything it cannot re-indent safely: a non-[]any desired value,
// a non-mapping or flow node, a first item that does not match the source entry,
// or a source line that does not carry the mapping's common indent. It is
// general: no key is singled out.
func spliceBlockMapToSeq(key string, valNode *yaml.Node, desired any, lines []string) ([]byte, bool) {
	if valNode == nil || valNode.Kind != yaml.MappingNode || valNode.Style&yaml.FlowStyle != 0 {
		return nil, false
	}
	want, ok := desired.([]any)
	if !ok || len(want) == 0 {
		return nil, false
	}
	// The desired list's first element must still be the pre-existing mapping;
	// otherwise this is not a plain append and re-indenting would be unsafe.
	if !reflect.DeepEqual(nodeToValue(valNode), want[0]) {
		return nil, false
	}
	start := valNode.Line - 1
	end := maxNodeLine(valNode, lines) // exclusive: last source line index is end-1
	if start < 0 || end > len(lines) || end <= start {
		return nil, false
	}
	// Common indent = the leading whitespace of the mapping's first source line.
	firstLine := lines[start]
	indentLen := len(firstLine) - len(strings.TrimLeft(firstLine, " "))
	common := firstLine[:indentLen]
	if common == "" {
		return nil, false // a top-level (unindented) mapping value is not this shape
	}

	const marker = "  " // block-sequence marker indent under a top-level key
	var b bytes.Buffer
	b.WriteString(key)
	b.WriteString(":\n")
	for li := start; li < end; li++ {
		line := lines[li]
		if !strings.HasPrefix(line, common) {
			return nil, false // ragged indent this simple model cannot re-indent
		}
		rest := line[indentLen:] // line with the common indent stripped
		if li == start {
			b.WriteString(marker + "- " + rest) // first line gets the "- " marker
		} else {
			b.WriteString(marker + "  " + rest) // continuation lines: marker + 2
		}
	}
	// Ensure the pre-existing item ended with a newline before appending more.
	if bs := b.Bytes(); len(bs) > 0 && bs[len(bs)-1] != '\n' {
		b.WriteByte('\n')
	}
	for _, dv := range want[1:] {
		fresh, err := encodeSeqItem(dv, marker)
		if err != nil {
			return nil, false
		}
		b.Write(fresh)
	}
	return b.Bytes(), true
}

// encodeSeqItem encodes a single value as a block-sequence item ("- ...") and
// indents it (and any continuation lines) to the given marker indent. Only
// freshly added/changed items take this path, so their exact style need not be
// byte-faithful — the pre-existing siblings are what must be preserved.
func encodeSeqItem(v any, indent string) ([]byte, error) {
	itemNode, err := encodeValueToNode(v)
	if err != nil {
		return nil, err
	}
	node := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Content: []*yaml.Node{itemNode}}
	raw, err := encodeNode(node)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	for _, l := range strings.SplitAfter(string(raw), "\n") {
		if l == "" {
			continue
		}
		b.WriteString(indent)
		b.WriteString(l)
	}
	return b.Bytes(), nil
}

// maxNodeLine returns the greatest source line number reached by n or any of its
// descendants — the last line the value occupies in the source. yaml.v3 records
// a line on every node, so for block and flow structures alike this bounds the
// key's source span.
//
// A literal/folded block scalar is the exception: yaml.v3 records only the line
// of its `|`/`>` indicator, not the body that follows, and a block scalar is a
// leaf (no Content to recurse into). Left uncorrected the body lines are disowned
// by the value's span; for a CHANGED key that leaks them — either the key's own
// value (top-level rewrite) or, one level deeper, an entry INSIDE a rewritten
// container (a `verified` list whose pre-existing stamp carries a block-scalar
// field), where the appended stamp splices into the middle of the entry and the
// orphaned body folds into the new actor identity. This is a regression from
// 427503e (first shipped v0.3.1, present through v0.3.2); counting newlines in
// n.Value is unreliable (folding and chomping decouple Value from the physical
// line count), so we recover the true end from the SOURCE: the body is the run of
// following lines indented at least as deep as its first non-blank line. lines is
// the 0-indexed source array. See TestBlockScalarRewrite_ValueIntegrity.
func maxNodeLine(n *yaml.Node, lines []string) int {
	m := n.Line
	if n.Kind == yaml.ScalarNode && n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
		if e := blockScalarEndLine(n.Line-1, lines) + 1; e > m { // +1: 0-indexed -> 1-based
			m = e
		}
	}
	for _, c := range n.Content {
		if l := maxNodeLine(c, lines); l > m {
			m = l
		}
	}
	return m
}

// blockScalarEndLine returns the 0-indexed source line of the LAST non-blank line
// belonging to a literal/folded block scalar whose `|`/`>` indicator is on line
// startIdx (0-indexed). The body is the run of subsequent lines that are blank or
// indented at least as deep as the first non-blank body line; it ends at the
// first non-blank line indented less than that. Trailing blank lines are excluded
// from the span so they stay in the neighbouring head/trailing region and re-emit
// verbatim. When there is no body (nothing follows, or the next non-blank line is
// not indented past the first body line) it returns startIdx unchanged.
func blockScalarEndLine(startIdx int, lines []string) int {
	end := startIdx
	bodyIndent := -1
	for i := startIdx + 1; i < len(lines); i++ {
		trimmed := strings.TrimRight(lines[i], "\r\n")
		if strings.TrimSpace(trimmed) == "" {
			continue // blank: interior or trailing; do not advance end on its own
		}
		indent := len(trimmed) - len(strings.TrimLeft(trimmed, " "))
		if bodyIndent == -1 {
			bodyIndent = indent
		}
		if indent < bodyIndent {
			break // dedent: the block scalar ended before this line
		}
		end = i // a non-blank body line
	}
	return end
}

// encodeOrderedMapPair renders a single "key: value" mapping deterministically
// (2-space indent), used for added/changed frontmatter keys.
func encodeOrderedMapPair(key string, v any) ([]byte, error) {
	root := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	keyNode := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}
	valNode, err := encodeValueToNode(v)
	if err != nil {
		return nil, fmt.Errorf("encode frontmatter key %q: %w", key, err)
	}
	root.Content = append(root.Content, keyNode, valNode)
	return encodeNode(root)
}

// ConceptIDFromRel maps a bundle-relative path to a concept ID (path minus
// ".md"); ok is false for reserved or non-concept/unsafe paths.
func (c *Codec) ConceptIDFromRel(rel string) (string, bool) {
	rel = path.Clean(strings.ReplaceAll(rel, "\\", "/"))
	if rel == "." || strings.HasPrefix(rel, "../") || strings.Contains(rel, "/../") {
		return "", false
	}
	if !strings.HasSuffix(rel, ".md") || c.IsReservedFile(rel) {
		return "", false
	}
	id := strings.TrimSuffix(rel, ".md")
	if id == "" || id == "." {
		return "", false
	}
	return id, true
}

// RelFromConceptID is the inverse of ConceptIDFromRel.
func (c *Codec) RelFromConceptID(id string) (string, error) {
	id = normalizeConceptID(id)
	if id == "" {
		return "", fmt.Errorf("empty concept id")
	}
	for _, part := range strings.Split(id, "/") {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("unsafe concept id: %s", id)
		}
	}
	return id + ".md", nil
}

// IsReservedFile reports whether name's base is index.md or log.md (spec §3.1).
func (c *Codec) IsReservedFile(name string) bool {
	base := path.Base(strings.TrimSpace(name))
	return base == "index.md" || base == "log.md"
}

// ExtractLinks reads markdown-link edges from an OKF concept body (output side).
func (c *Codec) ExtractLinks(fromConceptID, body string) []okf.Link {
	raw := okfrules.ExtractMarkdownLinks(body)
	out := make([]okf.Link, 0, len(raw))
	for _, l := range raw {
		id, ok := c.ResolveLink(fromConceptID, l.Dest)
		out = append(out, okf.Link{
			RawTarget: l.Dest,
			TargetID:  id,
			Text:      l.Text,
			Resolved:  ok,
			Origin:    "link",
		})
	}
	return out
}

var uriSchemeRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)

// ResolveLink resolves a raw markdown target (or §6.2 path field) to a
// bundle-relative concept ID per OKF v0.3 §6. URI-scheme targets, anchor-only
// targets, reserved files (index.md/log.md; issue #251), non-.md targets, and
// paths escaping above the bundle root are unresolvable. RFC 3986
// percent-encoding (e.g. my%20concept.md) is decoded.
func (c *Codec) ResolveLink(fromConceptID, rawTarget string) (string, bool) {
	target := strings.TrimSpace(rawTarget)
	if hash := strings.IndexByte(target, '#'); hash >= 0 {
		target = target[:hash]
	}
	if target == "" || isExternal(target) {
		return "", false
	}
	if unescaped, err := url.PathUnescape(target); err == nil {
		target = unescaped
	}
	if !strings.HasSuffix(target, ".md") {
		return "", false
	}
	fromRel, err := c.RelFromConceptID(fromConceptID)
	if err != nil {
		return "", false
	}
	var resolved string
	if strings.HasPrefix(target, "/") {
		resolved = path.Clean(target)
	} else {
		// Resolve relative to the containing file's directory and reject any path
		// that escapes above the bundle root (spec §6).
		joined := path.Join(path.Dir(fromRel), target)
		cleaned := path.Clean(joined)
		if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
			return "", false
		}
		resolved = cleaned
	}
	if c.IsReservedFile(resolved) {
		return "", false
	}
	id := strings.TrimPrefix(strings.TrimSuffix(resolved, ".md"), "/")
	if id == "" || id == ".." || strings.HasPrefix(id, "../") {
		return "", false
	}
	return id, true
}

func isExternal(target string) bool {
	return uriSchemeRE.MatchString(target)
}

func normalizeConceptID(id string) string {
	id = strings.TrimSpace(strings.ReplaceAll(id, "\\", "/"))
	id = strings.TrimPrefix(id, "/")
	id = path.Clean(id)
	if id == "." {
		return ""
	}
	return strings.TrimSuffix(id, ".md")
}

// splitFrontmatter returns the bytes between the opening and closing "---"
// fences (the closing fence line excluded) and the body after the closing
// fence. It errors if the document does not open with "---" or the fence is
// never closed (spec §11.1).
func splitFrontmatter(text string) (fmText, body string, err error) {
	// Split on every line break yaml.v3 recognises — "\r\n", "\n", AND a lone
	// "\r" (issue #123, Option C2, edit 1 of 2). A plain SplitAfter on "\n" fuses
	// a closing "---" that is preceded by a lone CR onto the previous value line,
	// so the fence is never found and binder refuses the file ("unterminated '---'
	// block"). The fence scan must be CR-aware FIRST: the frontmatter region
	// cannot be normalised (edit 2) until it can be located.
	lines := splitLinesKeepEnds(text)
	if len(lines) == 0 || strings.TrimRight(lines[0], "\r\n") != "---" {
		return "", "", fmt.Errorf("missing frontmatter: document does not start with '---'")
	}
	offset := len(lines[0])
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], "\r\n") == "---" {
			end := offset + len(lines[i])
			return text[len(lines[0]):offset], text[end:], nil
		}
		offset += len(lines[i])
	}
	return "", "", fmt.Errorf("invalid frontmatter: unterminated '---' block")
}

// splitLinesKeepEnds splits text into lines, treating "\r\n", a lone "\r", and
// "\n" all as line terminators — the YAML 1.1 line-break set that yaml.v3 honours
// — and keeps each terminator attached to its line so byte offsets are preserved
// exactly. This is what lets splitFrontmatter's fence scan (issue #123) recognise
// a closing "---" that a lone CR precedes; the ordinary strings.SplitAfter(text,
// "\n") knows only one of these three breaks.
func splitLinesKeepEnds(text string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\n':
			lines = append(lines, text[start:i+1])
			start = i + 1
		case '\r':
			if i+1 < len(text) && text[i+1] == '\n' {
				lines = append(lines, text[start:i+2])
				i++ // consume the "\n" of a "\r\n" pair
			} else {
				lines = append(lines, text[start:i+1])
			}
			start = i + 1
		}
	}
	if start < len(text) {
		lines = append(lines, text[start:])
	}
	return lines
}

// parseFrontmatter parses a YAML frontmatter block into an OrderedMap, keeping
// the top-level key order from the source. An empty block yields an empty map.
func parseFrontmatter(fmText string) (*okf.OrderedMap, error) {
	if strings.TrimSpace(fmText) == "" {
		return okfrules.NewOrderedMap(), nil
	}
	_, m, err := parseFrontmatterNode(fmText)
	if err != nil {
		return nil, err
	}
	return m, nil
}

// maxYAMLNestingDepth caps recursive YAML mapping/sequence/alias nesting to
// guard against stack-overflow DoS on adversarial frontmatter.
// maxYAMLExpandedNodes caps total expanded nodes across aliases to guard
// against non-cyclic exponential alias amplification ("billion laughs").
const (
	maxYAMLNestingDepth  = 64
	maxYAMLExpandedNodes = 65536
)

// parseFrontmatterNode parses a YAML frontmatter block into both its root
// mapping *yaml.Node (order- and style-preserving, at every nesting level) and
// an OrderedMap of plain values (for cheap top-level equality checks). It is the
// order-preserving representation design-v2 §3.2 relies on.
//
// Per OKF v0.3 §4 (and upstream validate.py E007), duplicate mapping keys are
// rejected at both the top level and nested mappings so later keys can never
// silently shadow earlier ones (e.g. a duplicate verified: or type: entry).
func parseFrontmatterNode(fmText string) (*yaml.Node, *okf.OrderedMap, error) {
	m := okfrules.NewOrderedMap()
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(fmText), &doc); err != nil {
		return nil, nil, fmt.Errorf("invalid frontmatter: %w", err)
	}
	empty := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	if len(doc.Content) == 0 {
		return empty, m, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, nil, fmt.Errorf("invalid frontmatter: expected a mapping at the top level")
	}
	seenKeys := make(map[string]bool, len(root.Content)/2)
	var expanded int
	for i := 0; i+1 < len(root.Content); i += 2 {
		expanded++
		if expanded > maxYAMLExpandedNodes {
			return nil, nil, fmt.Errorf("invalid frontmatter: yaml: expanded node count exceeds maximum (%d)", maxYAMLExpandedNodes)
		}
		keyNode := root.Content[i]
		key, err := extractScalarKey(keyNode, 1)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid frontmatter: %w", err)
		}
		if seenKeys[key] {
			// fmText begins on line 2 of the Markdown document (immediately after ---).
			return nil, nil, fmt.Errorf("invalid frontmatter: duplicate key %q (line %d)", key, keyNode.Line+1)
		}
		seenKeys[key] = true
		val, err := nodeToValueChecked(root.Content[i+1], nil, 1, &expanded)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid frontmatter: %w", err)
		}
		m.Set(key, val)
	}
	return root, m, nil
}

// extractScalarKey resolves a YAML mapping key node (following scalar aliases)
// and rejects non-scalar keys, which cannot be represented cleanly in OKF
// frontmatter maps and would otherwise collide on "".
func extractScalarKey(keyNode *yaml.Node, depth int) (string, error) {
	cur := keyNode
	var keySeen map[*yaml.Node]bool
	for cur != nil && cur.Kind == yaml.AliasNode {
		if cur.Alias == nil {
			return "", fmt.Errorf("yaml: unresolved alias mapping key (line %d)", keyNode.Line+1)
		}
		if keySeen[cur.Alias] {
			return "", fmt.Errorf("yaml: anchor %q value contains itself", cur.Value)
		}
		depth++
		if depth > maxYAMLNestingDepth {
			return "", fmt.Errorf("yaml: nesting depth exceeds maximum (%d)", maxYAMLNestingDepth)
		}
		if keySeen == nil {
			keySeen = make(map[*yaml.Node]bool)
		}
		keySeen[cur.Alias] = true
		cur = cur.Alias
	}
	if cur == nil || cur.Kind != yaml.ScalarNode {
		return "", fmt.Errorf("yaml: non-scalar mapping key (line %d)", keyNode.Line+1)
	}
	return cur.Value, nil
}

// nodeToValue converts a yaml.Node to a plain Go value (map[string]any, []any,
// or scalar). Timestamps are kept as their literal string so trust datetimes
// round-trip textually and never become time.Time. A cyclic YAML alias (issue
// #198) returns nil rather than recursing infinitely; parseFrontmatterNode uses
// nodeToValueChecked to reject cyclic aliases, duplicate keys, excessive
// nesting, and alias amplification at parse time.
func nodeToValue(n *yaml.Node) any {
	var expanded int
	v, _ := nodeToValueChecked(n, nil, 0, &expanded)
	return v
}

// nodeToValueChecked converts a yaml.Node to a plain Go value while enforcing:
//   - cyclic alias rejection (issue #198), tracking active ancestor alias targets
//     in seen while keeping non-cyclic diamond aliases (`[*a, *a]`) valid;
//   - duplicate mapping key rejection (OKF v0.3 §4 / E007);
//   - non-scalar mapping key rejection;
//   - maximum nesting depth (maxYAMLNestingDepth) to prevent stack exhaustion;
//   - maximum expanded node budget (maxYAMLExpandedNodes) to prevent alias bombs.
func nodeToValueChecked(n *yaml.Node, seen map[*yaml.Node]bool, depth int, expanded *int) (any, error) {
	if depth > maxYAMLNestingDepth {
		return nil, fmt.Errorf("yaml: nesting depth exceeds maximum (%d)", maxYAMLNestingDepth)
	}
	if expanded != nil {
		*expanded++
		if *expanded > maxYAMLExpandedNodes {
			return nil, fmt.Errorf("yaml: expanded node count exceeds maximum (%d)", maxYAMLExpandedNodes)
		}
	}
	switch n.Kind {
	case yaml.DocumentNode:
		if len(n.Content) == 0 {
			return nil, nil
		}
		return nodeToValueChecked(n.Content[0], seen, depth, expanded)
	case yaml.MappingNode:
		out := make(map[string]any, len(n.Content)/2)
		seenKeys := make(map[string]bool, len(n.Content)/2)
		for i := 0; i+1 < len(n.Content); i += 2 {
			keyNode := n.Content[i]
			key, err := extractScalarKey(keyNode, depth+1)
			if err != nil {
				return nil, err
			}
			if seenKeys[key] {
				return nil, fmt.Errorf("duplicate key %q (line %d)", key, keyNode.Line+1)
			}
			seenKeys[key] = true
			v, err := nodeToValueChecked(n.Content[i+1], seen, depth+1, expanded)
			if err != nil {
				return nil, err
			}
			out[key] = v
		}
		return out, nil
	case yaml.SequenceNode:
		out := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			v, err := nodeToValueChecked(c, seen, depth+1, expanded)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case yaml.AliasNode:
		if n.Alias != nil {
			if seen[n.Alias] {
				return nil, fmt.Errorf("yaml: anchor %q value contains itself", n.Value)
			}
			if seen == nil {
				seen = make(map[*yaml.Node]bool)
			}
			seen[n.Alias] = true
			v, err := nodeToValueChecked(n.Alias, seen, depth+1, expanded)
			delete(seen, n.Alias)
			return v, err
		}
		return nil, nil
	default: // ScalarNode
		switch n.Tag {
		case "!!null":
			return nil, nil
		case "!!bool":
			var b bool
			if n.Decode(&b) == nil {
				return b, nil
			}
		case "!!int":
			var i int64
			if n.Decode(&i) == nil {
				return i, nil
			}
		case "!!float":
			var f float64
			if n.Decode(&f) == nil {
				return f, nil
			}
		}
		// Strings, timestamps, and anything else: keep the literal text.
		return n.Value, nil
	}
}

var nativeYAMLNodeType = reflect.TypeFor[yaml.Node]()

func foreignYAMLNodeType(v any) (reflect.Type, bool) {
	if v == nil {
		return nil, false
	}
	t := reflect.TypeOf(v)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nativeYAMLNodeType {
		return nil, false
	}
	if isForeignYAMLNodeMeta(t.PkgPath(), t.Name(), t.Kind()) {
		return t, true
	}
	return nil, false
}

func isForeignYAMLNodeMeta(pkgPath, name string, kind reflect.Kind) bool {
	return kind == reflect.Struct && name == "Node" && strings.Contains(pkgPath, "yaml")
}

// encodeValueToNode converts a Go value into a go.yaml.in/yaml/v3 Node while:
//   - encoding nested *okf.OrderedMap / okf.OrderedMap values in key order;
//   - rejecting foreign YAML AST Node types (such as *gopkg.in/yaml.v3.Node,
//     whether passed directly or returned from MarshalYAML) with a clear error
//     rather than silently reflect-marshaling their internal struct fields.
func encodeValueToNode(v any) (*yaml.Node, error) {
	return encodeValueToNodeDepth(v, 0)
}

func encodeValueToNodeDepth(v any, depth int) (*yaml.Node, error) {
	if depth > maxYAMLNestingDepth {
		return nil, fmt.Errorf("yaml: encoding nesting depth exceeds maximum (%d)", maxYAMLNestingDepth)
	}
	if ft, ok := foreignYAMLNodeType(v); ok {
		return nil, fmt.Errorf("cannot encode foreign YAML AST type %s.%s: use go.yaml.in/yaml/v3 or *okf.OrderedMap", ft.PkgPath(), ft.Name())
	}
	switch x := v.(type) {
	case nil:
		n := &yaml.Node{}
		if err := n.Encode(nil); err != nil {
			return nil, err
		}
		return n, nil
	case *yaml.Node:
		if x == nil {
			n := &yaml.Node{}
			if err := n.Encode(nil); err != nil {
				return nil, err
			}
			return n, nil
		}
		return x, nil
	case *okf.OrderedMap:
		if x == nil {
			return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}, nil
		}
		mNode := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		for _, k := range x.Keys() {
			kv, _ := x.Get(k)
			valNode, err := encodeValueToNodeDepth(kv, depth+1)
			if err != nil {
				return nil, err
			}
			mNode.Content = append(mNode.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k}, valNode)
		}
		return mNode, nil
	case okf.OrderedMap:
		return encodeValueToNodeDepth(&x, depth)
	case []any:
		sNode := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for _, elem := range x {
			en, err := encodeValueToNodeDepth(elem, depth+1)
			if err != nil {
				return nil, err
			}
			sNode.Content = append(sNode.Content, en)
		}
		return sNode, nil
	case map[string]any:
		mNode := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			valNode, err := encodeValueToNodeDepth(x[k], depth+1)
			if err != nil {
				return nil, err
			}
			mNode.Content = append(mNode.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k}, valNode)
		}
		return mNode, nil
	}
	if m, ok := v.(yaml.Marshaler); ok {
		mv, err := m.MarshalYAML()
		if err != nil {
			return nil, err
		}
		if ft, ok := foreignYAMLNodeType(mv); ok {
			return nil, fmt.Errorf("MarshalYAML returned foreign YAML AST type %s.%s: use go.yaml.in/yaml/v3 or *okf.OrderedMap", ft.PkgPath(), ft.Name())
		}
		if n, ok := mv.(*yaml.Node); ok {
			return n, nil
		}
		if mv != nil && reflect.TypeOf(mv) != reflect.TypeOf(v) {
			return encodeValueToNodeDepth(mv, depth+1)
		}
		valNode := &yaml.Node{}
		if err := valNode.Encode(mv); err != nil {
			return nil, err
		}
		return valNode, nil
	}
	// Handle typed slices (e.g. []*okf.OrderedMap or []customMarshaler) whose
	// elements may need ordered-map encoding or foreign-node checking.
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Slice && rv.Type().Elem().Kind() != reflect.Uint8 {
		elemT := rv.Type().Elem()
		needsWalk := elemT.Kind() == reflect.Interface ||
			elemT.Implements(reflect.TypeFor[yaml.Marshaler]()) ||
			reflect.PointerTo(elemT).Implements(reflect.TypeFor[yaml.Marshaler]()) ||
			elemT == reflect.TypeFor[*okf.OrderedMap]() ||
			elemT == reflect.TypeFor[okf.OrderedMap]() ||
			(elemT.Kind() == reflect.Pointer && elemT.Elem().Name() == "Node" && strings.Contains(elemT.Elem().PkgPath(), "yaml")) ||
			(elemT.Kind() == reflect.Struct && elemT.Name() == "Node" && strings.Contains(elemT.PkgPath(), "yaml"))
		if needsWalk {
			sNode := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
			for i := range rv.Len() {
				en, err := encodeValueToNodeDepth(rv.Index(i).Interface(), depth+1)
				if err != nil {
					return nil, err
				}
				sNode.Content = append(sNode.Content, en)
			}
			return sNode, nil
		}
	}
	valNode := &yaml.Node{}
	if err := valNode.Encode(v); err != nil {
		return nil, err
	}
	return valNode, nil
}

// encodeOrderedMap renders an OrderedMap as a YAML mapping, preserving the
// top-level key order and using a stable 2-space indent. Nested Go maps are
// emitted with sorted keys by yaml.v3, which is deterministic; this path is only
// used for frontmatter the converter synthesised or changed.
func encodeOrderedMap(m *okf.OrderedMap) ([]byte, error) {
	root := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		keyNode := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k}
		valNode, err := encodeValueToNode(v)
		if err != nil {
			return nil, fmt.Errorf("encode frontmatter key %q: %w", k, err)
		}
		root.Content = append(root.Content, keyNode, valNode)
	}
	return encodeNode(root)
}

// encodeNode renders a yaml.Node with a stable 2-space indent.
func encodeNode(root *yaml.Node) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func orderedMapEqual(a, b *okf.OrderedMap) bool {
	ak, bk := a.Keys(), b.Keys()
	if len(ak) != len(bk) {
		return false
	}
	for i := range ak {
		if ak[i] != bk[i] {
			return false
		}
		av, _ := a.Get(ak[i])
		bv, _ := b.Get(bk[i])
		if !reflect.DeepEqual(av, bv) {
			return false
		}
	}
	return true
}

func mapGet(m *okf.OrderedMap, key string) any {
	v, _ := m.Get(key)
	return v
}
