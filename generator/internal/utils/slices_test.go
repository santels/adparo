package utils

import "testing"

type item struct {
	ID   string
	Name string
}

func TestFilterByIDsPreservesWantedOrder(t *testing.T) {
	all := []item{{ID: "a"}, {ID: "b"}, {ID: "c"}}

	got := FilterByIDs(all, []string{"c", "a"}, func(i item) string { return i.ID })

	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].ID != "c" || got[1].ID != "a" {
		t.Fatalf("order = %q, %q; want c, a", got[0].ID, got[1].ID)
	}
}

func TestFilterByIDsSkipsUnknown(t *testing.T) {
	all := []item{{ID: "a"}}

	got := FilterByIDs(all, []string{"a", "missing"}, func(i item) string { return i.ID })

	if len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("got %+v", got)
	}
}

func TestSelectHasNoGhostValues(t *testing.T) {
	all := []item{{ID: "a"}, {ID: "b"}}

	got := Select(all, func(i item) string { return i.ID })

	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0] != "a" || got[1] != "b" {
		t.Fatalf("got %q", got)
	}
}
