package bundle_test

import (
	"reflect"
	"testing"

	"github.com/ghchinoy/binder/pkg/bundle"
	"github.com/ghchinoy/binder/pkg/okf"
	"github.com/ghchinoy/binder/pkg/okf/native"
)

func TestResolveSupersessionChainsAndCycles(t *testing.T) {
	root := t.TempDir()
	write(t, root, "index.md", "---\nokf_version: \"0.3\"\n---\n")
	write(t, root, "metrics/v1.md", "---\ntype: Metric\nstatus: deprecated\nsuperseded_by: /metrics/v2.md\n---\n# v1\n")
	write(t, root, "metrics/v2.md", "---\ntype: Metric\nstatus: deprecated\nsuperseded_by: ./v3.md\n---\n# v2\n")
	write(t, root, "metrics/v3.md", "---\ntype: Metric\nstatus: stable\n---\n# v3\n")
	write(t, root, "metrics/cyc-a.md", "---\ntype: Metric\nstatus: deprecated\nsuperseded_by: /metrics/cyc-b.md\n---\n# A\n")
	write(t, root, "metrics/cyc-b.md", "---\ntype: Metric\nstatus: deprecated\nsuperseded_by: /metrics/cyc-a.md\n---\n# B\n")
	write(t, root, "metrics/self.md", "---\ntype: Metric\nstatus: deprecated\nsuperseded_by: /metrics/self.md\n---\n# Self\n")
	write(t, root, "metrics/broken.md", "---\ntype: Metric\nstatus: deprecated\nsuperseded_by: /metrics/nope.md\n---\n# Broken\n")

	b, err := bundle.Load(root, native.New())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Chained deprecation v1 -> v2 -> v3 resolves to terminal v3.
	ch, ok := bundle.ResolveSupersession(b, "metrics/v1")
	if !ok {
		t.Fatal("expected supersession chain for metrics/v1")
	}
	wantChain := []string{"metrics/v2", "metrics/v3"}
	if !reflect.DeepEqual(ch.Chain, wantChain) || ch.Terminal != "metrics/v3" || ch.Cycle || ch.Broken {
		t.Errorf("v1 chain = %+v, want chain=%v terminal=metrics/v3", ch, wantChain)
	}

	// Active terminal concept has no supersession chain.
	if _, ok := bundle.ResolveSupersession(b, "metrics/v3"); ok {
		t.Error("active concept metrics/v3 should not have a supersession chain")
	}

	// 2-node cycle detected cleanly without infinite loop.
	cyc, ok := bundle.ResolveSupersession(b, "metrics/cyc-a")
	if !ok || !cyc.Cycle || cyc.Terminal != "" {
		t.Errorf("cyc-a = %+v, want Cycle=true Terminal=\"\"", cyc)
	}

	// Self-loop detected cleanly.
	self, ok := bundle.ResolveSupersession(b, "metrics/self")
	if !ok || !self.Cycle || self.Terminal != "" {
		t.Errorf("self = %+v, want Cycle=true Terminal=\"\"", self)
	}

	// Broken target marked Broken=true.
	brk, ok := bundle.ResolveSupersession(b, "metrics/broken")
	if !ok || !brk.Broken || brk.Terminal != "" {
		t.Errorf("broken = %+v, want Broken=true Terminal=\"\"", brk)
	}

	// SupersessionChains returns all 6 superseded concepts in deterministic Start order.
	all := bundle.SupersessionChains(b)
	if len(all) != 6 {
		t.Fatalf("SupersessionChains len = %d, want 6: %+v", len(all), all)
	}
	for i := 1; i < len(all); i++ {
		if all[i-1].Start >= all[i].Start {
			t.Errorf("SupersessionChains not sorted: %q >= %q", all[i-1].Start, all[i].Start)
		}
	}

	// Nil bundle safety.
	if _, ok := bundle.ResolveSupersession((*okf.Bundle)(nil), "a"); ok {
		t.Error("nil bundle must return ok=false")
	}
}
