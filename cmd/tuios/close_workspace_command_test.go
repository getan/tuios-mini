package main

import "testing"

func TestCloseWorkspaceSummary(t *testing.T) {
	cases := []struct {
		ws          int
		panes       int
		clearedName bool
		switchedTo  int
		want        string
	}{
		{2, 2, false, 0, "Closed 2 panes on workspace 2."},
		{2, 1, false, 0, "Closed 1 pane on workspace 2."},
		{2, 0, true, 0, "Closed workspace 2."},
		{2, 0, false, 1, "Closed workspace 2."},
		{2, 0, false, 0, "Workspace 2 has no panes to close."},
	}
	for _, tc := range cases {
		if got := closeWorkspaceSummary(tc.ws, tc.panes, tc.clearedName, tc.switchedTo); got != tc.want {
			t.Errorf("closeWorkspaceSummary(%d, %d, %v, %d) = %q, want %q",
				tc.ws, tc.panes, tc.clearedName, tc.switchedTo, got, tc.want)
		}
	}
}
