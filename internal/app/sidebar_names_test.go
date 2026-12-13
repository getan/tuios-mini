package app

import (
	"strings"
	"testing"
)

// TestDuplicateNamesCarryTheirShortID: two panes the user named the same are
// indistinguishable as rows, so each duplicate gets its own short id while a
// unique name is left exactly as typed.
func TestDuplicateNamesCarryTheirShortID(t *testing.T) {
	got := disambiguateNames(
		[]string{"api", "api", "notes"},
		[]string{"3f2a1111", "9c01bbbb", "77aa2222"},
	)
	want := []string{"api 3f2a", "api 9c01", "notes"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("labels = %q, want %q", got, want)
		}
	}
}

// TestUnnamedPanesKeepTheirDefaultTitle: a pane with no name shows the title
// its shell or the daemon made up, and that title is already unique, so nothing
// is appended to it.
func TestUnnamedPanesKeepTheirDefaultTitle(t *testing.T) {
	got := disambiguateNames(
		[]string{"Terminal 3f2a1111", "Terminal 9c01bbbb"},
		[]string{"3f2a1111", "9c01bbbb"},
	)
	for i, label := range got {
		if strings.Count(label, " ") != 1 {
			t.Fatalf("row %d = %q, want the default title untouched", i, label)
		}
	}
}

// TestSharedPrefixStillYieldsDistinctRows: two ids that agree on the whole
// four-character suffix must not produce the same label, or the duplicate is
// still a duplicate.
func TestSharedPrefixStillYieldsDistinctRows(t *testing.T) {
	got := disambiguateNames(
		[]string{"api", "api"},
		[]string{"3f2a1111", "3f2a2222"},
	)
	if got[0] == got[1] {
		t.Fatalf("both rows read %q; the shared prefix was not widened", got[0])
	}
	if !strings.HasPrefix(got[0], "api ") || !strings.HasPrefix(got[1], "api ") {
		t.Fatalf("labels = %q, want the name kept in front", got)
	}
}

// TestDisambiguateKeepsLengthsAligned: a caller that hands over mismatched
// slices gets its labels back rather than a panic or a half-labelled strip.
func TestDisambiguateKeepsLengthsAligned(t *testing.T) {
	in := []string{"api", "api"}
	got := disambiguateNames(in, []string{"3f2a1111"})
	if len(got) != len(in) || got[0] != "api" {
		t.Fatalf("labels = %q, want them unchanged", got)
	}
}
