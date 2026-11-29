package enrich_test

import (
	"testing"
	"time"

	"github.com/ghchinoy/binder/internal/okfrules"
	"github.com/ghchinoy/binder/pkg/enrich"
	"github.com/ghchinoy/binder/pkg/okf/native"
)

// TestEnrichPreservesHumanReviewUnderV03 proves OKF v0.3 §5.2/§5.3:
// running `binder enrich` on a document that already carries a human `verified`
// stamp (with or without a pre-existing `generated` stamp) MUST NOT fabricate
// or bump `generated.at` to a later timestamp that downgrades the human review.
func TestEnrichPreservesHumanReviewUnderV03(t *testing.T) {
	later := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

	t.Run("existing generated + verified: generated.at untouched", func(t *testing.T) {
		src := t.TempDir()
		p := writeFile(t, src, "a.md", "---\n"+
			"type: Metric\n"+
			"generated:\n  by: reference_agent/gemini-2.5-pro\n  at: \"2026-06-01T00:00:00Z\"\n"+
			"verified:\n  - by: human:alice\n    at: \"2026-06-05T00:00:00Z\"\n"+
			"---\n\n# Revenue\n")
		o := enrich.Options{Codec: native.New(), Version: "0.9.0", Now: later}
		if _, err := enrich.Enrich(src, o); err != nil {
			t.Fatal(err)
		}
		if got := tierOf(t, []byte(read(t, p))); got != okfrules.TierHumanReviewed {
			t.Errorf("tier after enrich = %q, want human-reviewed (generated.at must not be bumped)", got)
		}
	})

	t.Run("missing generated + existing verified: omits generated.at so human review stays current", func(t *testing.T) {
		src := t.TempDir()
		p := writeFile(t, src, "b.md", "---\n"+
			"type: Metric\n"+
			"verified:\n  - by: human:alice\n    at: \"2026-01-01T00:00:00Z\"\n"+
			"---\n\n# Margin\n")
		o := enrich.Options{Codec: native.New(), Version: "0.9.0", Now: later}
		if _, err := enrich.Enrich(src, o); err != nil {
			t.Fatal(err)
		}
		if got := tierOf(t, []byte(read(t, p))); got != okfrules.TierHumanReviewed {
			t.Errorf("tier after enrich = %q, want human-reviewed (enrich must not fabricate generated.at > verified.at)", got)
		}
	})
}
