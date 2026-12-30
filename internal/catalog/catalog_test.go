package catalog

import "testing"

func TestLinuxCatalog(t *testing.T) {
	entries, err := Linux()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) < 227 {
		t.Fatalf("expected 227+ entries, got %d", len(entries))
	}
	names := make(map[string]bool)
	for _, e := range entries {
		if names[e.Name] {
			t.Errorf("duplicate command: %s", e.Name)
		}
		names[e.Name] = true
		if e.ID != "linux:"+e.Name || e.Domain != "linux" || e.Kind != "command" ||
			e.Category == "" || e.Summary == "" || e.Usage == "" || e.Risk == "" || e.Source == "" {
			t.Errorf("incomplete entry: %+v", e)
		}
	}
}
