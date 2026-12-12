package bundle

import (
	"sort"
	"strings"

	"github.com/ghchinoy/binder/internal/okfrules"
	"github.com/ghchinoy/binder/pkg/okf"
)

// SupersessionChain describes the resolved OKF v0.3 §5.4 superseded_by
// replacement chain starting at a concept.
type SupersessionChain struct {
	Start    string   `json:"start"`
	Chain    []string `json:"chain"`
	Terminal string   `json:"terminal,omitempty"`
	Cycle    bool     `json:"cycle,omitempty"`
	Broken   bool     `json:"broken,omitempty"`
}

// ResolveSupersession walks superseded_by links starting from startID in b
// until reaching a non-superseded terminal concept, a missing target (Broken),
// or a cycle (Cycle, including self-supersession). Returns ok=false when
// startID is not in b or does not declare superseded_by.
func ResolveSupersession(b *okf.Bundle, startID string) (SupersessionChain, bool) {
	if b == nil {
		return SupersessionChain{}, false
	}
	allowV02Fallback := !b.VersionDeclared || okfrules.CompareSpecVersion(b.OKFVersion, okfrules.SpecV02) <= 0
	byID, knownIDs := indexConcepts(b.Concepts)
	c, ok := byID[startID]
	if !ok || strings.TrimSpace(c.Trust.SupersededBy) == "" {
		return SupersessionChain{}, false
	}
	return walkSupersession(c, byID, knownIDs, allowV02Fallback), true
}

// SupersessionChains returns the resolved SupersessionChain for every concept
// in b that declares a non-empty superseded_by field, sorted by Start ID.
func SupersessionChains(b *okf.Bundle) []SupersessionChain {
	if b == nil {
		return nil
	}
	allowV02Fallback := !b.VersionDeclared || okfrules.CompareSpecVersion(b.OKFVersion, okfrules.SpecV02) <= 0
	return SupersessionChainsFromConcepts(b.Concepts, allowV02Fallback)
}

// SupersessionChainsFromConcepts computes resolved SupersessionChain entries
// over an already-parsed concept slice without re-reading disk.
func SupersessionChainsFromConcepts(concepts []*okf.Concept, allowV02Fallback bool) []SupersessionChain {
	byID, knownIDs := indexConcepts(concepts)
	var starts []*okf.Concept
	for _, c := range concepts {
		if strings.TrimSpace(c.Trust.SupersededBy) != "" {
			starts = append(starts, c)
		}
	}
	if len(starts) == 0 {
		return nil
	}
	sort.Slice(starts, func(i, j int) bool { return starts[i].ID < starts[j].ID })
	out := make([]SupersessionChain, 0, len(starts))
	for _, c := range starts {
		out = append(out, walkSupersession(c, byID, knownIDs, allowV02Fallback))
	}
	return out
}

func indexConcepts(concepts []*okf.Concept) (map[string]*okf.Concept, map[string]bool) {
	byID := make(map[string]*okf.Concept, len(concepts))
	knownIDs := make(map[string]bool, len(concepts))
	for _, c := range concepts {
		if c == nil || c.ID == "" {
			continue
		}
		byID[c.ID] = c
		knownIDs[c.ID] = true
	}
	return byID, knownIDs
}

func walkSupersession(start *okf.Concept, byID map[string]*okf.Concept, knownIDs map[string]bool, allowV02Fallback bool) SupersessionChain {
	res := SupersessionChain{
		Start: start.ID,
		Chain: []string{},
	}
	visited := map[string]bool{start.ID: true}
	cur := start
	for {
		raw := strings.TrimSpace(cur.Trust.SupersededBy)
		if raw == "" {
			if len(res.Chain) > 0 {
				res.Terminal = cur.ID
			}
			return res
		}
		// External URI targets cannot be walked inside the bundle; stop cleanly.
		if pathSchemeRE.MatchString(raw) {
			res.Chain = append(res.Chain, raw)
			res.Terminal = raw
			return res
		}
		targetID, ok := resolvePathTarget(cur.ID, raw, knownIDs, allowV02Fallback)
		if !ok {
			res.Chain = append(res.Chain, raw)
			res.Broken = true
			return res
		}
		res.Chain = append(res.Chain, targetID)
		if visited[targetID] {
			res.Cycle = true
			return res
		}
		visited[targetID] = true
		next, exists := byID[targetID]
		if !exists {
			res.Broken = true
			return res
		}
		cur = next
	}
}
