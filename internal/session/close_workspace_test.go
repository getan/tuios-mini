package session

import (
	"fmt"
	"slices"
	"testing"

	"github.com/getan/tuios-mini/internal/config"
)

// close-workspace closes every pane on its workspace and nothing else: the
// panes of another workspace and a scratch pane stay. A scratch workspace
// named as the target is closed.
func TestCloseWorkspaceClosesOnlyItsWorkspace(t *testing.T) {
	d, sp := startTestDaemon(t)
	sess := makeSessionWithWindow(t, d, "w")
	keep := sess.GetState().Windows[0].ID
	var two []string
	for range 2 {
		w, err := sess.AddDaemonWindow("two", nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := sess.MoveDaemonWindowToWorkspace(w.ID, 2); err != nil {
			t.Fatal(err)
		}
		two = append(two, w.ID)
	}
	if err := sess.mutateState(func(st *SessionState) error {
		for i := range st.Windows {
			if st.Windows[i].ID == two[1] {
				st.Windows[i].Scratch = true
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	c := dialVerb(t, sp)
	got := result(t, callP(c, t, "close-workspace", map[string]any{"session": "w", "workspace": 2}))
	if closed, _ := got["closed"].([]any); len(closed) != 1 || closed[0] != two[0] {
		t.Fatalf("closed = %v, want only %s", got["closed"], two[0])
	}
	var left []string
	for _, w := range sess.GetState().Windows {
		left = append(left, w.ID)
	}
	if !slices.Contains(left, keep) || !slices.Contains(left, two[1]) || slices.Contains(left, two[0]) {
		t.Fatalf("windows left = %v", left)
	}

	// A scratch workspace is closed when it is the target.
	if got := WindowsToCloseOnWorkspace([]WindowState{{ID: "s", Workspace: ScratchWorkspaceBase, Scratch: true}}, ScratchWorkspaceBase); len(got) != 1 {
		t.Fatalf("a targeted scratch workspace closes %v", got)
	}
	outOfRange := config.MaxWorkspaces + 1
	resp := callP(c, t, "close-workspace", map[string]any{"session": "w", "workspace": outOfRange})
	if code := errCode(t, resp); code != ErrVerbInvalidParams {
		t.Fatalf("workspace %d answered %s", outOfRange, code)
	}
}

// A pane needs the admin grant to close a workspace.
func TestCloseWorkspaceNeedsAdmin(t *testing.T) {
	d, sp, a1, _, _ := scopeFixture(t)
	setStrict(d)
	d.setApprovalPeer(func(*connState) (bool, string) { return true, a1 })
	c := dialVerb(t, sp)
	wantForbidden(t, "close-workspace from a pane without admin", callP(c, t, "close-workspace", map[string]any{"session": "a"}))
	if n := len(d.manager.GetSession("a").GetState().Windows); n != 2 {
		t.Fatalf("a refused close-workspace left %d windows, want 2", n)
	}
}

// Closing a named workspace clears its name and, when it is the workspace on
// screen, moves to the neighbouring tab that remains. The closed tab must not
// stay visible as an empty named tab after close-workspace.
func TestCloseWorkspaceClearsNameAndLeavesCurrentTab(t *testing.T) {
	d, sp := startTestDaemon(t)
	sess := makeSessionWithWindow(t, d, "w")
	w, err := sess.AddDaemonWindow("build", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := sess.MoveDaemonWindowToWorkspace(w.ID, 2); err != nil {
		t.Fatal(err)
	}
	if err := sess.SetDaemonWorkspaceName(2, "build"); err != nil {
		t.Fatal(err)
	}
	if err := sess.SwitchDaemonWorkspace(2); err != nil {
		t.Fatal(err)
	}

	c := dialVerb(t, sp)
	got := result(t, callP(c, t, "close-workspace", map[string]any{"session": "w", "workspace": 2}))
	if closed, _ := got["closed"].([]any); len(closed) != 1 {
		t.Fatalf("closed = %v, want the one pane on workspace 2", got["closed"])
	}
	st := sess.GetState()
	if st.WorkspaceNames[2] != "" {
		t.Fatalf("workspace 2 kept its name %q after close", st.WorkspaceNames[2])
	}
	if st.CurrentWorkspace != 1 {
		t.Fatalf("current workspace = %d after closing current workspace 2, want 1 (the remaining pane's tab)", st.CurrentWorkspace)
	}
	if got["cleared_name"] != true {
		t.Fatalf("cleared_name = %v, want true", got["cleared_name"])
	}
	if fmt.Sprint(got["switched_to"]) != "1" {
		t.Fatalf("switched_to = %v, want 1", got["switched_to"])
	}
}

// An empty named workspace is still a tab and can be closed: the name is
// cleared and, when it is current, the session moves to a neighbour. This is
// the path the dock's empty-tab Close action takes.
func TestCloseWorkspaceClosesEmptyNamedCurrentTab(t *testing.T) {
	d, sp := startTestDaemon(t)
	sess := makeSessionWithWindow(t, d, "w")
	if err := sess.SetDaemonWorkspaceName(2, "review"); err != nil {
		t.Fatal(err)
	}
	if err := sess.SwitchDaemonWorkspace(2); err != nil {
		t.Fatal(err)
	}

	c := dialVerb(t, sp)
	got := result(t, callP(c, t, "close-workspace", map[string]any{"session": "w", "workspace": 2}))
	if closed, _ := got["closed"].([]any); len(closed) != 0 {
		t.Fatalf("closed = %v, want no panes closed", got["closed"])
	}
	st := sess.GetState()
	if st.WorkspaceNames[2] != "" {
		t.Fatalf("empty workspace 2 kept its name %q after close", st.WorkspaceNames[2])
	}
	if st.CurrentWorkspace != 1 {
		t.Fatalf("current workspace = %d after closing empty current workspace 2, want 1", st.CurrentWorkspace)
	}
	if got["cleared_name"] != true {
		t.Fatalf("cleared_name = %v, want true", got["cleared_name"])
	}
	if fmt.Sprint(got["switched_to"]) != "1" {
		t.Fatalf("switched_to = %v, want 1", got["switched_to"])
	}
}
