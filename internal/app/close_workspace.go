package app

import (
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/getan/tuios-mini/internal/hooks"
	"github.com/getan/tuios-mini/internal/session"
	"github.com/getan/tuios-mini/internal/terminal"
)

// close_workspace closes a workspace tab, like tmux kill-window: the workspace
// whose dock tab menu ran it, or the current one when a key or the palette did.
// With panes it asks first, in the session-close dialog, which counts the panes
// and the agents it would take down. An empty tab has nothing to lose and closes
// directly. Either way the workspace's name is cleared and, when it is the
// workspace on screen, a neighbouring tab is shown so the closed tab does not
// remain as an empty tab. tuios close-workspace is the same for a script.
//
// A scratch pane stays unless the workspace is its scratch workspace, as in
// the close-workspace verb (session.WindowsToCloseOnWorkspace).

// workspacePanes is the panes close_workspace closes on ws, in window order.
func (m *OS) workspacePanes(ws int) []*terminal.Window {
	var out []*terminal.Window
	for _, w := range m.Windows {
		if w == nil || w.Workspace != ws || (w.IsScratch && !session.IsScratchWorkspace(ws)) {
			continue
		}
		out = append(out, w)
	}
	return out
}

// workspaceToll counts what closing ws would take down.
func (m *OS) workspaceToll(ws int) sessionToll {
	var t sessionToll
	for _, w := range m.workspacePanes(ws) {
		t.Panes++
		t.count(w.AgentState)
	}
	return t
}

// workspaceLabel names a workspace in the dialog: "workspace 2", or its name
// after it when it has one.
func (m *OS) workspaceLabel(ws int) string {
	label := fmt.Sprintf("workspace %d", ws)
	if name := m.WorkspaceNames[ws]; name != "" {
		label += " (" + printableTitle(name) + ")"
	}
	return label
}

// sessionCloseTitle and sessionCloseLabel are the dialog's frame title and its
// destructive row, for the session or for a workspace.
func (m *OS) sessionCloseTitle() string {
	if m.SessionCloseWindow != "" {
		return "close pane"
	}
	if m.SessionCloseWorkspace != 0 {
		return "close workspace"
	}
	return "close session"
}

func (m *OS) sessionCloseLabel() string {
	if m.SessionCloseWindow != "" {
		return "Close pane"
	}
	if m.SessionCloseWorkspace != 0 {
		return "Close workspace"
	}
	return "Close session"
}

// OpenWorkspaceClose raises the confirmation for the workspace the user meant:
// the one whose tab menu the action came from, or the one they are on when it
// came from a key or the palette. A workspace with panes asks first; an empty
// workspace tab closes directly so an empty named tab can still be removed.
func (m *OS) OpenWorkspaceClose() tea.Cmd {
	ws := m.TakeMenuWorkspace()
	if ws <= 0 {
		ws = m.CurrentWorkspace
	}
	if ws <= 0 {
		return nil
	}
	if len(m.workspacePanes(ws)) > 0 {
		m.OpenSessionClose()
		m.SessionCloseWorkspace = ws
		return nil
	}
	return m.CloseWorkspacePanes(ws)
}

// CloseWorkspacePanes closes a workspace tab: it clears the workspace's name,
// closes every pane on it, and when ws is the current workspace switches to a
// neighbouring tab so the closed tab does not remain on screen. A daemon session
// owns names and the current workspace, so it goes through the close-workspace
// verb; the local path mirrors the same state change.
func (m *OS) CloseWorkspacePanes(ws int) tea.Cmd {
	panes := m.workspacePanes(ws)
	if m.IsDaemonSession && m.DaemonClient != nil {
		return labelVerbCmd(m.verbDialer(), "Close workspace", "close-workspace", map[string]any{
			"session": m.SessionName, "workspace": ws,
		})
	}

	delete(m.WorkspaceNames, ws)
	for _, w := range panes {
		idx := m.windowIndex(w)
		if idx < 0 {
			continue
		}
		m.FireHook(hooks.AfterCloseWindow, w.ID, w.Title())
		m.DeleteWindow(idx)
	}
	if ws == m.CurrentWorkspace {
		if next := m.workspaceNeighbourAfterClose(ws); next != 0 && next != ws {
			m.switchToWorkspace(next, -1)
		}
	}
	if len(panes) == 0 {
		m.ShowNotification(fmt.Sprintf("Closed workspace %d.", ws), "info", m.Settings.NotificationDuration)
	} else {
		m.ShowNotification(fmt.Sprintf("Closed %s on workspace %d.", countOf(len(panes), "pane"), ws), "info", m.Settings.NotificationDuration)
	}
	return nil
}

// workspaceNeighbourAfterClose picks the tab to show after closing ws: the
// nearest neighbour holding panes, then the nearest named workspace, then the
// nearest other workspace slot. The order is the session's display order.
func (m *OS) workspaceNeighbourAfterClose(ws int) int {
	if m.NumWorkspaces <= 0 || ws < 1 || ws > m.NumWorkspaces {
		return 0
	}
	slots := make([]int, 0, m.NumWorkspaces)
	for n := 1; n <= m.NumWorkspaces; n++ {
		slots = append(slots, n)
	}
	order := m.workspaceDisplayOrder(slots)
	at := slices.Index(order, ws)
	if at < 0 {
		return 0
	}
	choose := func(match func(int) bool) int {
		for i := at - 1; i >= 0; i-- {
			if match(order[i]) {
				return order[i]
			}
		}
		for i := at + 1; i < len(order); i++ {
			if match(order[i]) {
				return order[i]
			}
		}
		return 0
	}
	if next := choose(func(n int) bool { return m.GetWorkspaceWindowCount(n) > 0 }); next != 0 {
		return next
	}
	if next := choose(func(n int) bool { return m.WorkspaceNames[n] != "" }); next != 0 {
		return next
	}
	return choose(func(int) bool { return true })
}

// windowIndex is the index of w in m.Windows, or -1.
func (m *OS) windowIndex(w *terminal.Window) int {
	return slices.Index(m.Windows, w)
}
