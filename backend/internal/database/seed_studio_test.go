package database

import (
	"encoding/json"
	"strings"
	"testing"
)

// Ensures the embedded trilingual seed decodes with non-empty names —
// guards against the grouped-tag JSON mapping pitfall.
func TestStudioSeedDecode(t *testing.T) {
	var doc studioSeedDoc
	if err := decodeStudioSeed(&doc); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(doc.Cases) != 24 {
		t.Fatalf("cases = %d, want 24", len(doc.Cases))
	}
	c := doc.Cases[0]
	t.Logf("embedded head: %q", string(studioSeedJSON[:80]))
	t.Logf("case1: slug=%s zh=%q en=%q tw=%q price=%v", c.Slug, c.Zh, c.En, c.Tw, c.Price)
	if strings.TrimSpace(c.Zh) == "" || strings.TrimSpace(c.En) == "" || strings.TrimSpace(c.Tw) == "" {
		t.Fatalf("case 1 names empty: zh=%q en=%q tw=%q", c.Zh, c.En, c.Tw)
	}
	var probe struct {
		ID         uint   `json:"id"`
		Zh, En, Tw string `json:"zh"`
	}
	raw := []byte(`{"id":7,"zh":"X"}`)
	if err := json.Unmarshal(raw, &probe); err != nil {
		t.Fatal(err)
	}
	t.Logf("probe: %#v", probe)
	if len(doc.Categories) != 6 {
		t.Fatalf("categories = %d, want 6", len(doc.Categories))
	}
}

func decodeStudioSeed(doc *studioSeedDoc) error {
	return json.Unmarshal(studioSeedJSON, doc)
}
