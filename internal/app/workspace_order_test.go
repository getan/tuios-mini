package app

import (
	"slices"
	"testing"

	"github.com/getan/tuios-mini/internal/session"
)

// TestAnUnarrangedWorkspaceKeepsItsNumericPlace: a workspace made after the
// arrangement was set appends where the numbering put it rather than pushing
// into the middle of an order the user chose. This is the rule the rail already
// applies to a session nobody has dragged.
func TestAnUnarrangedWorkspaceKeepsItsNumericPlace(t *testing.T) {
	m := pillOS(t, 120, nil, 1, 2, 3, 4)
	m.adoptSessionLabels(&session.SessionState{WorkspaceOrder: []int{3, 1}})

	if got := m.occupiedWorkspaces(); !slices.Equal(got, []int{3, 1, 2, 4}) {
		t.Errorf("the strip lists %v, want the arranged pair then the rest by number", got)
	}
}

// TestArrangingMovesNothingThatAddressesAWorkspace is the whole reason the drag
// sets an order rather than renumbering. Every address a workspace has is by
// number, and a gesture that meant "put this one first" must not touch any of
// them.
func TestArrangingMovesNothingThatAddressesAWorkspace(t *testing.T) {
	m := pillOS(t, 120, map[int]string{1: "editor", 3: "deploy"}, 1, 2, 3)
	before := make([]int, 0, len(m.Windows))
	for _, w := range m.Windows {
		before = append(before, w.Workspace)
	}
	current := m.CurrentWorkspace

	m.adoptSessionLabels(&session.SessionState{
		WorkspaceNames: map[int]string{1: "editor", 3: "deploy"},
		WorkspaceOrder: []int{3, 2, 1},
	})

	for i, w := range m.Windows {
		if w.Workspace != before[i] {
			t.Errorf("window %d moved from workspace %d to %d", i, before[i], w.Workspace)
		}
	}
	if m.CurrentWorkspace != current {
		t.Errorf("the current workspace moved from %d to %d", current, m.CurrentWorkspace)
	}
	if m.WorkspaceLabel(1) != "editor" || m.WorkspaceLabel(3) != "deploy" {
		t.Errorf("a name followed the arrangement instead of its number: 1=%q 3=%q",
			m.WorkspaceLabel(1), m.WorkspaceLabel(3))
	}
}

// pillSpan returns the drawn rectangles of the strip, one per pill, in the order
// they were painted.
func pillSpan(t *testing.T, m *OS) []dockWorkspaceHit {
	t.Helper()
	m.renderDockString()
	hits := append([]dockWorkspaceHit(nil), m.dockWorkspaceHits...)
	if len(hits) < 2 {
		t.Fatalf("the strip drew %d pills, need at least two", len(hits))
	}
	return hits
}

// TestDragStartsWithTheArrangementInForce: beginning a drag must not discard a
// layout the user already arranged. The draft used to be computed after the
// Dragging flag was set, so it read its own empty draft and fell back to the
// numeric order, resetting the strip the moment the pointer moved.
func TestDragStartsWithTheArrangementInForce(t *testing.T) {
	m := pillOS(t, 120, map[int]string{1: "PANEL", 2: "golder", 3: "extras", 4: "trader"}, 1, 2, 3, 4)
	m.WorkspaceOrder = []int{3, 1, 2, 4}
	hits := pillSpan(t, m)

	start := hits[0]
	if !m.BeginDockWorkspaceDrag(start.X0+1, start.Y) {
		t.Fatal("could not arm the drag")
	}
	m.DockWorkspaceDragMotion(start.X0+2, start.Y)
	if !m.dockWorkspaceDrag.Dragging {
		t.Fatal("the gesture did not become a drag")
	}
	if got, want := m.dockWorkspaceDrag.Order, []int{3, 1, 2, 4}; !slices.Equal(got, want) {
		t.Fatalf("the drag began from %v, want the arrangement in force %v", got, want)
	}
}

// TestDragMovesOnlyTheDraggedPill: dropping a pill past a neighbour must place
// it there and leave every other pill in its relative order. The old rule
// swapped the dragged pill with each neighbour it touched, so all of them slid.
func TestDragMovesOnlyTheDraggedPill(t *testing.T) {
	m := pillOS(t, 160, map[int]string{1: "PANEL", 2: "golder", 3: "extras", 4: "trader", 5: "life"}, 1, 2, 3, 4, 5)
	hits := pillSpan(t, m)

	// Drag the first pill past the third one's centre.
	start, target := hits[0], hits[2]
	if !m.BeginDockWorkspaceDrag(start.X0+1, start.Y) {
		t.Fatal("could not arm the drag")
	}
	m.DockWorkspaceDragMotion(target.X1-1, target.Y)

	want := []int{2, 3, 1, 4, 5}
	if got := m.dockWorkspaceDrag.Order; !slices.Equal(got, want) {
		t.Fatalf("dragging the first pill past the third produced %v, want %v", got, want)
	}
}

// TestDragDoesNotOscillate: walking the pointer one column at a time must move
// the dragged pill at most once past each neighbour. It used to flip back and
// forth on consecutive columns, because the hit test read the frame that the
// previous swap had just redrawn.
func TestDragDoesNotOscillate(t *testing.T) {
	m := pillOS(t, 120, map[int]string{
		1: "P", 2: "a-very-long-workspace-name", 3: "b", 4: "cccccccccccc", 5: "life",
	}, 1, 2, 3, 4, 5)
	hits := pillSpan(t, m)

	start := hits[0]
	if !m.BeginDockWorkspaceDrag(start.X0+1, start.Y) {
		t.Fatal("could not arm the drag")
	}

	dragged := m.dockWorkspaceDrag.Workspace
	lastIndex := -1
	for x := start.X0; x <= hits[len(hits)-1].X1; x++ {
		m.DockWorkspaceDragMotion(x, start.Y)
		if !m.dockWorkspaceDrag.Dragging {
			continue
		}
		idx := slices.Index(m.dockWorkspaceDrag.Order, dragged)
		if idx < lastIndex {
			t.Fatalf("the dragged pill moved backwards at x=%d: %v", x, m.dockWorkspaceDrag.Order)
		}
		lastIndex = idx
	}
	// A left-to-right sweep must land the pill last, not somewhere it bounced to.
	if got, want := m.dockWorkspaceDrag.Order, []int{2, 3, 4, 5, 1}; !slices.Equal(got, want) {
		t.Fatalf("the sweep ended at %v, want %v", got, want)
	}
}
