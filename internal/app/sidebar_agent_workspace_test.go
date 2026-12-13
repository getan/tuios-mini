package app

import (
	"strings"
	"testing"

	"github.com/getan/tuios-mini/internal/config"
	"github.com/getan/tuios-mini/internal/overlay"
	"github.com/getan/tuios-mini/internal/sessiontree"
)

// TestAgentWorkspaceTag follows the rule the terminals row already applies: a
// pane on the session's own workspace says nothing, a named workspace of this
// session is named, and a pane of another session gets the numbered form
// because its workspace names are not on the wire.
func TestAgentWorkspaceTag(t *testing.T) {
	m := newNarrowOS(t, 80, 30)
	m.Settings = config.Global

	here := sessiontree.Node{ID: "s", Workspace: 2, IsCurrent: true}
	cases := []struct {
		name    string
		session sessiontree.Node
		win     sessiontree.Node
		want    string
	}{
		{name: "same workspace", session: here, win: sessiontree.Node{Workspace: 2}, want: ""},
		{name: "unnamed other workspace", session: here, win: sessiontree.Node{Workspace: 3}, want: "w3"},
		{name: "foreign session", session: sessiontree.Node{ID: "t", Workspace: 1}, win: sessiontree.Node{Workspace: 4}, want: "w4"},
		{name: "unknown workspace", session: here, win: sessiontree.Node{}, want: ""},
		{name: "unknown session workspace", session: sessiontree.Node{ID: "u", IsCurrent: true}, win: sessiontree.Node{Workspace: 3}, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := m.agentWorkspaceTag(tc.session, tc.win); got != tc.want {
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
