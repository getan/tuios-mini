package app

import (
	"strings"
	"testing"

	"github.com/getan/tuios-mini/internal/terminal"
)

// close_workspace asks first, then closes the panes of the current workspace
// and nothing else: another workspace and a scratch pane stay.
func TestCloseWorkspaceAsksThenClosesItsPanes(t *testing.T) {
	m := scratchOS(t, false)
	m.CurrentWorkspace = 2
	m.WorkspaceNames = map[int]string{2: "build"}
	m.Windows = []*terminal.Window{
		{ID: "one", Workspace: 1},
		{ID: "a", Workspace: 2},
		{ID: "b", Workspace: 2},
		{ID: "scratch", Workspace: 2, IsScratch: true, IsPopup: true, IsFloating: true},
	}
	m.FocusedWindow = 1

	m.OpenWorkspaceClose()
	if !m.ShowSessionClose || m.SessionCloseWorkspace != 2 {
		t.Fatalf("no confirmation: show %v, workspace %d", m.ShowSessionClose, m.SessionCloseWorkspace)
	}
	if q := m.sessionCloseQuestion(); q != "Close every pane on workspace 2 (build)?" {
		t.Fatalf("question = %q", q)
	}
	if line := m.workspaceToll(2).Line(); !strings.HasPrefix(line, "2 panes") {
		t.Fatalf("toll = %q, want 2 panes", line)
	}
	if len(m.Windows) != 4 {
		t.Fatal("opening the dialog closed a pane")
	}

	m.SessionCloseActivate(SessionCloseRowClose)
	var left []string
	for _, w := range m.Windows {
		left = append(left, w.ID)
	}
	if strings.Join(left, ",") != "one,scratch" {
		t.Fatalf("windows left = %v, want one and scratch", left)
	}
	if m.ShowSessionClose || m.SessionCloseWorkspace != 0 {
		t.Fatal("the dialog stayed open")
	}
	if m.WorkspaceNames[2] != "" {
		t.Fatalf("workspace 2 kept its name %q after close", m.WorkspaceNames[2])
	}
	if m.CurrentWorkspace != 1 {
		t.Fatalf("current workspace = %d after closing current workspace 2, want 1", m.CurrentWorkspace)
	}

	// Cancel closes nothing, and an empty workspace asks nothing.
	m.CurrentWorkspace = 1
	m.OpenWorkspaceClose()
	m.SessionCloseActivate(SessionCloseRowCancel)
	if len(m.Windows) != 2 {
		t.Fatalf("cancel closed a pane: %d left", len(m.Windows))
	}
	m.CurrentWorkspace = 3
	m.OpenWorkspaceClose()
	if m.ShowSessionClose {
		t.Fatal("an empty workspace raised the dialog")
	}
}

// Close stays reachable on a workspace tab that has no panes: a named empty
// tab is still a tab, and closing it is how the user removes it.
func TestWorkspacePillMenuCloseStaysEnabledOnEmptyTab(t *testing.T) {
	m := scratchOS(t, false)
	m.CurrentWorkspace = 1
	m.Windows = []*terminal.Window{{ID: "one", Workspace: 1}}
	m.WorkspaceNames = map[int]string{2: "review"}

	_, items := m.workspacePillMenu(2)
	for _, it := range items {
		if it.Action != "close_workspace" {
			continue
		}
		if it.Dim {
			t.Fatal("Close is dimmed on an empty workspace tab")
		}
		return
	}
	t.Fatal("the workspace tab menu has no Close item")
}

// Closing an empty named workspace tab removes its name without raising the
// pane confirmation: there is no pane or agent to lose.
func TestCloseEmptyNamedWorkspaceRemovesTheTabDirectly(t *testing.T) {
	m := scratchOS(t, false)
	m.CurrentWorkspace = 1
	m.Windows = []*terminal.Window{{ID: "one", Workspace: 1}}
	m.WorkspaceNames = map[int]string{2: "review"}
	m.menuWorkspace = 2

	if cmd := m.OpenWorkspaceClose(); cmd != nil {
		t.Fatalf("local empty workspace close returned a command")
	}
	if m.ShowSessionClose {
		t.Fatal("an empty workspace tab raised the confirmation dialog")
	}
	if m.WorkspaceNames[2] != "" {
		t.Fatalf("empty workspace 2 kept its name %q after close", m.WorkspaceNames[2])
	}
}

// Closing the current empty workspace moves to an adjacent tab instead of
// leaving the closed workspace number on screen.
func TestCloseEmptyCurrentWorkspaceSwitchesToNeighbourTab(t *testing.T) {
	m := scratchOS(t, false)
	m.NumWorkspaces = 3
	m.CurrentWorkspace = 2
	m.Windows = []*terminal.Window{{ID: "one", Workspace: 1}}
	m.WorkspaceNames = map[int]string{2: "review", 3: "other"}

	m.CloseWorkspacePanes(2)
	if m.WorkspaceNames[2] != "" {
		t.Fatalf("empty current workspace 2 kept its name %q after close", m.WorkspaceNames[2])
	}
	if m.CurrentWorkspace != 1 {
		t.Fatalf("current workspace = %d after closing empty current workspace 2, want 1", m.CurrentWorkspace)
	}
}
