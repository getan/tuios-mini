package app

import (
	"strings"
	"testing"

	"github.com/getan/tuios-mini/internal/config"
	"github.com/getan/tuios-mini/internal/overlay"
	"github.com/getan/tuios-mini/internal/sessiontree"
)

func TestSidebarKeepsWorkspaceNamesOnFocus(t *testing.T) {
	m, _ := sectionsTestOS(t, 120, 40)
	m.WorkspaceNames = map[int]string{1: "trader", 2: "extras"}
	for _, ws := range []int{1, 2, 1} {
		m.CurrentWorkspace = ws
		tree := sessiontree.Build([]sessiontree.SessionInput{{
			Name: "main", IsCurrent: true, CurrentWorkspace: ws,
			Windows: []sessiontree.WindowInput{
				{ID: "aaaaaaaa1111", Title: "shell", Workspace: 1, Focused: ws == 1},
				{ID: "cccccccc3333", Title: "build", Workspace: 2, Focused: ws == 2, AgentState: "working", Harness: "golder"},
			},
		}})
		lines := railPlain(t, m, tree)
		for _, pair := range [][2]string{{"shell", "trader"}, {"golder", "extras"}} {
			i := lineOf(lines, pair[0])
			if i < 0 || !strings.Contains(lines[i], pair[1]) {
				t.Errorf("workspace %d: want %q beside %q:\n%s", ws, pair[1], pair[0], strings.Join(lines, "\n"))
			}
		}
	}
}

func TestSidebarWorkspaceTag(t *testing.T) {
	m := newNarrowOS(t, 80, 30)
	m.Settings = config.Global

	here := sessiontree.Node{ID: "s", Workspace: 2, IsCurrent: true}
	cases := []struct {
		name    string
		session sessiontree.Node
		ws      int
		want    string
	}{
		{name: "same workspace", session: here, ws: 2, want: "w2"},
		{name: "unnamed other workspace", session: here, ws: 3, want: "w3"},
		{name: "foreign session", session: sessiontree.Node{ID: "t", Workspace: 1}, ws: 4, want: "w4"},
		{name: "unknown workspace", session: here, want: ""},
		{name: "unknown session workspace", session: sessiontree.Node{ID: "u", IsCurrent: true}, ws: 3, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := m.sidebarWorkspaceTag(&tc.session, tc.ws); got != tc.want {
				t.Fatalf("tag = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestAgentRowNamesTheTabItSitsOn: the note line carries the tab after what the
// agent is doing, so a pane can be found by its name and its tab together.
func TestAgentRowNamesTheTabItSitsOn(t *testing.T) {
	m := newNarrowOS(t, 120, 40)
	m.Settings = config.Global
	spec := config.DefaultSidebarAgentRow()
	spec.Tokens = []string{"harness", "now"}
	m.Settings.SidebarAgentRow = spec

	e := sidebarAgentEntry{
		WindowID: "aaaa1111", Title: "golder", State: "working", Harness: "golder",
		WorkspaceTag: "trader",
	}
	row := stripANSIForTrace(m.sidebarAgentNoteRow(e, sidebarVariantFull, 60, overlay.Palette{}, sidebarRowState{}))
	if !strings.Contains(row, "trader") {
		t.Fatalf("agent note row = %q, want the tab name on it", row)
	}
}

// TestAgentRowDropsTheTabWhenTheLineIsFull: the note is the news and the tab is
// the address, so a narrow rail keeps what the agent is doing and gives up the
// address rather than half a sentence.
func TestAgentRowDropsTheTabWhenTheLineIsFull(t *testing.T) {
	m := newNarrowOS(t, 40, 20)
	m.Settings = config.Global
	spec := config.DefaultSidebarAgentRow()
	spec.Tokens = []string{"harness"}
	m.Settings.SidebarAgentRow = spec

	e := sidebarAgentEntry{
		WindowID: "aaaa1111", Title: "golder", State: "working", Harness: "golder",
		WorkspaceTag: "a-very-long-workspace-name",
	}
	row := stripANSIForTrace(m.sidebarAgentNoteRow(e, sidebarVariantNarrow, 12, overlay.Palette{}, sidebarRowState{}))
	if strings.Contains(row, "a-very-long-workspace-name") {
		t.Fatalf("agent note row = %q, want the tab dropped when it cannot fit", row)
	}
}
