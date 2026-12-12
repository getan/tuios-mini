package app

import (
	"strings"
	"testing"

	"github.com/getan/tuios-mini/internal/terminal"
)

// dockTabTestOS is an OS with one window per named workspace, wide enough to
// draw a full dock.
func dockTabTestOS(t testing.TB, current int, workspaces ...int) *OS {
	t.Helper()
	wins := make([]*terminal.Window, 0, len(workspaces))
	for i, ws := range workspaces {
		w := newTestWindow(t, "dock-tab-"+strings.Repeat("x", i+1), 60, 20)
		w.Workspace = ws
		wins = append(wins, w)
	}
	m := newTestOS(wins[0])
	m.Windows = wins
	m.Width, m.Height = 160, 40
	m.CurrentWorkspace = current
	return m
}

// TestDockWorkspaceAddTabOpensTheNextFreeOne pins the "+" affordance: making a
// workspace should be a click, not a remembered keybind. It also means a single
// occupied workspace still draws a strip, because "1 +" is worth showing.
func TestDockWorkspaceAddTabOpensTheNextFreeOne(t *testing.T) {
	m := dockTabTestOS(t, 1, 1, 1)
	m.renderDockString()
	if len(m.dockWorkspaceHits) != 2 {
		t.Fatalf("one workspace plus the add tab should draw 2 tabs, got %d", len(m.dockWorkspaceHits))
	}
	add := m.dockWorkspaceHits[len(m.dockWorkspaceHits)-1]
	if add.Workspace != 0 {
		t.Fatalf("the trailing tab should be the add tab (workspace 0), got %d", add.Workspace)
	}
	// Clicking it resolves to a real, empty workspace.
	if got := m.DockWorkspaceAt(add.X0, add.Y); got != 2 {
		t.Fatalf("the add tab resolved to workspace %d, want the next free one (2)", got)
	}
}

// TestDockShowsNamedEmptyWorkspaces: naming a workspace is how a user says it
// is wanted, and the switcher has always listed a named empty one. The strip
// used to leave it out, so the name claimed a workspace the dock never drew,
// and the trailing "+" stayed hidden because that name counted as in use.
// Both halves of that mismatch showed up as "my workspace vanished".
func TestDockShowsNamedEmptyWorkspaces(t *testing.T) {
	m := dockTabTestOS(t, 1, 1)
	m.NumWorkspaces = 3
	m.WorkspaceNames = map[int]string{2: "mole"}

	drawn := func() map[int]bool {
		m.renderDockString()
		out := make(map[int]bool, len(m.dockWorkspaceHits))
		for _, h := range m.dockWorkspaceHits {
			out[h.Workspace] = true
		}
		return out
	}

	// The named empty workspace is on the strip, and the unnamed empty 3 still
	// gets the "+" because nothing has claimed it.
	on := drawn()
	if !on[2] {
		t.Fatalf("the strip hid the named empty workspace 2: %v", m.dockWorkspaceHits)
	}
	if !on[0] {
		t.Fatalf("the add tab vanished with a free workspace left: %v", m.dockWorkspaceHits)
	}

	// Naming the last empty one still leaves it openable: a name labels a
	// workspace, it does not take it out of the "+"'s reach.
	m.WorkspaceNames[3] = "trader"
	on = drawn()
	if !on[2] || !on[3] {
		t.Fatalf("a fully named strip hid a workspace: %v", m.dockWorkspaceHits)
	}
	if !on[0] {
		t.Fatalf("the add tab vanished while two named workspaces were still empty: %v", m.dockWorkspaceHits)
	}
}

// TestDockWorkspaceAddTabTakesNamedEmptyWorkspaces: a name labels a workspace,
// it does not reserve it. The empty named one is drawn on the strip, so the "+"
// may open it; keeping the name as a claim left the strip full and the "+"
// gone while an empty workspace was available.
func TestDockWorkspaceAddTabTakesNamedEmptyWorkspaces(t *testing.T) {
	m := dockTabTestOS(t, 1, 1)
	m.NumWorkspaces = 3
	m.WorkspaceNames = map[int]string{2: "mole"}

	if got := m.nextFreeWorkspace(); got != 2 {
		t.Fatalf("the + tab skipped the named empty workspace 2, got %d", got)
	}

	// The name stays with the workspace the "+" opens: it is a label, and
	// dropping it would turn a named place into an anonymous one.
	if m.WorkspaceNames[2] != "mole" {
		t.Fatalf("resolving the + tab dropped workspace 2's name: %q", m.WorkspaceNames[2])
	}

	// Both empty ones carry names, and both remain openable: the second call
	// resolves to 2 only because 2 is still empty, not because its name is gone.
	m.WorkspaceNames[3] = "trader"
	if got := m.nextFreeWorkspace(); got != 2 {
		t.Fatalf("the + tab stopped at the named workspace, got %d", got)
	}
}

// TestDockWorkspaceAddTabHidesWhenFull keeps the strip honest: with every
// workspace in use there is nothing to add.
func TestDockWorkspaceAddTabHidesWhenFull(t *testing.T) {
	m := dockTabTestOS(t, 1, 1, 1)
	m.NumWorkspaces = 1
	m.renderDockString()
	for _, h := range m.dockWorkspaceHits {
		if h.Workspace == 0 {
			t.Fatal("the add tab is drawn with no free workspace to open")
		}
	}
}

// TestDockWorkspaceTabsAreUniformWidth keeps the strip from reflowing under the
// pointer: switching workspace must not move the other tabs.
func TestDockWorkspaceTabsAreUniformWidth(t *testing.T) {
	m := dockTabTestOS(t, 1, 1, 2, 3)
	m.renderDockString()
	before := append([]dockWorkspaceHit(nil), m.dockWorkspaceHits...)

	m.CurrentWorkspace = 3
	m.renderDockString()

	if len(before) != len(m.dockWorkspaceHits) {
		t.Fatalf("tab count changed on a switch: %d then %d", len(before), len(m.dockWorkspaceHits))
	}
	for i, h := range m.dockWorkspaceHits {
		if h.X0 != before[i].X0 || h.X1 != before[i].X1 {
			t.Errorf("tab %d moved from [%d,%d) to [%d,%d) on a switch",
				h.Workspace, before[i].X0, before[i].X1, h.X0, h.X1)
		}
	}
}
