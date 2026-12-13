package app

import (
	"slices"

	tea "charm.land/bubbletea/v2"
)

// The dock's workspace pills can be dragged into any arrangement, and what that
// arrangement is has one careful answer.
//
// A workspace's number is its identity. It is what the window's Workspace field
// carries, what WorkspaceFocus and WorkspaceTrees are keyed by, what leader+1..9
// and opt+1..9 press, what every verb takes, what TUIOS_WORKSPACE exports to a
// hook, and what a resurrected session comes back addressed by. Renumbering on a
// drag would have to move all of that at once and would break every one of those
// addresses for a gesture that meant "put this one first".
//
// So the drag sets a display order and nothing else, which is the same kind of
// thing naming a workspace already is: the dock shows a workspace's name rather
// than its number, so what the pill says and what the key presses are already
// separate. The order is one more choice of that kind, and it is held to the
// rule the name is: it is daemon-owned and session-scoped, so every client
// attached to a session sees the one arrangement, and it is applied at exactly
// one place, so no two surfaces can disagree about it.
//
// That one place is workspaceDisplayOrder. The dock strip, the workspace
// switcher and the rail's terminals section all arrange through it, which is
// what stops a reorder from being visible in the dock and invisible everywhere
// else. Nothing that addresses a workspace goes near it.

// dockWorkspaceDragState is the click-or-drag gesture on a dock workspace pill,
// modelled on the rail's session reorder because it is the same gesture: a left
// press arms it, motion onto another pill turns it into a drag whose draft Order
// the strip draws live, and the release either commits the draft or performs the
// plain switch the press deferred.
//
// The press cannot switch on its own. A switch retiles the panes and moves the
// pills, so a drag that began with one would be dragging a pill that had
// already left under the pointer.
type dockWorkspaceDragState struct {
	PressActive bool
	Workspace   int
	PressX      int
	PressY      int
	Dragging    bool
	// Order is the whole displayed arrangement, not just the pills on screen, so
	// a drag inside a scrolled strip cannot drop the workspaces either side of
	// the viewport.
	Order []int
	// Slots is the strip's geometry at the press, one rectangle per pill in the
	// order they were drawn. A drag maps the pointer onto these fixed slots
	// rather than onto the current frame's rectangles.
	//
	// The live rectangles move as the draft reorders — the dragged pill changes
	// places every time it crosses a neighbour — so hit-testing against them
	// made each column a fresh swap: the pill under the pointer was always the
	// next one, and the order churned instead of settling. Fixed slots turn the
	// gesture into a position on the strip that the draft cannot move.
	Slots []dockWorkspaceHit
}

// workspaceRank is the position the display order puts workspace ws in, and a
// number past every ranked one for a workspace the order does not mention.
//
// An unranked workspace sorting last is the rail's rule for an undragged
// session, and it is here for the same reason: a workspace made after the
// arrangement was set appends where the numbering put it rather than pushing
// into the middle of an order the user chose.
func (m *OS) workspaceRank(ws int) int {
	for i, n := range m.WorkspaceOrder {
		if n == ws {
			return i
		}
	}
	return len(m.WorkspaceOrder) + ws
}

// workspaceDisplayOrder arranges workspace numbers the way this session shows
// them. It is the one place the order is applied, and it is a no-op for a
// session that has never been rearranged, which is nearly all of them.
func (m *OS) workspaceDisplayOrder(ws []int) []int {
	order := m.WorkspaceOrder
	if m.dockWorkspaceDrag.Dragging {
		order = m.dockWorkspaceDrag.Order
	}
	if len(order) == 0 || len(ws) < 2 {
		return ws
	}
	out := make([]int, 0, len(ws))
	for _, n := range order {
		if slices.Contains(ws, n) {
			out = append(out, n)
		}
	}
	// Whatever the order did not mention keeps its numeric place after the rest.
	for _, have := range ws {
		if !containsInt(out, have) {
			out = append(out, have)
		}
	}
	return out
}

func containsInt(xs []int, x int) bool {
	return slices.Contains(xs, x)
}

// BeginDockWorkspaceDrag arms the gesture on the pill at (x, y), reporting
// whether one was there. The switch it might turn out to be is delivered on the
// release.
func (m *OS) BeginDockWorkspaceDrag(x, y int) bool {
	ws := m.DockWorkspacePillAt(x, y)
	if ws <= 0 {
		return false
	}
	m.dockWorkspaceDrag = dockWorkspaceDragState{
		PressActive: true,
		Workspace:   ws,
		PressX:      x,
		PressY:      y,
		Slots:       append([]dockWorkspaceHit(nil), m.dockWorkspaceHits...),
	}
	return true
}

// DockWorkspaceDragActive reports whether a pill press or drag is in progress,
// so the motion and release handlers route to the strip first.
func (m *OS) DockWorkspaceDragActive() bool {
	return m.dockWorkspaceDrag.PressActive || m.dockWorkspaceDrag.Dragging
}

// DockWorkspaceDragMotion advances the gesture. The first step onto a different
// column commits it to a drag; from then on the dragged workspace takes the slot
// the pointer asks for in a draft the strip draws live.
//
// The slot is read from the rectangles recorded when the press began (see
// Slots), and the pill only moves once the pointer crosses that slot's centre.
// Both halves matter: hit-testing the live frame made every column a swap, and
// swapping on touch walked the dragged pill past a neighbour it had merely
// brushed, so the other pills slid around under the pointer.
func (m *OS) DockWorkspaceDragMotion(x, y int) bool {
	d := &m.dockWorkspaceDrag
	if !d.PressActive && !d.Dragging {
		return false
	}
	if !d.Dragging {
		if x == d.PressX {
			return true // vertical jitter in a one-row strip is still a click
		}
		// The draft starts from the arrangement already in force. Assigning this
		// after Dragging is set would read the draft itself, which is still nil,
		// and fall through to the numeric order — silently discarding a layout
		// the user had already arranged.
		d.Order = m.workspaceDisplayOrder(m.occupiedWorkspaceNumbers())
		d.Dragging = true
	}

	slot, slotWS := dockSlotAt(d.Slots, x, y)
	if slot < 0 || slotWS == d.Workspace {
		return true
	}
	from := -1
	for i, n := range d.Order {
		if n == d.Workspace {
			from = i
			break
		}
	}
	to := -1
	for i, n := range d.Order {
		if n == slotWS {
			to = i
			break
		}
	}
	if from < 0 || to < 0 {
		return true
	}

	// Where the target sits once the dragged pill is lifted out.
	at := to
	if from < to {
		at--
	}
	// Crossing the slot's centre is what earns a move; sitting on its left half
	// leaves the pill where the last crossing put it.
	if x >= (d.Slots[slot].X0+d.Slots[slot].X1)/2 {
		at++
	}
	if at == from {
		return true
	}

	rest := make([]int, 0, len(d.Order))
	rest = append(rest, d.Order[:from]...)
	rest = append(rest, d.Order[from+1:]...)
	rest = append(rest[:at], append([]int{d.Workspace}, rest[at:]...)...)
	d.Order = rest
	return true
}

// dockSlotAt finds the fixed slot covering (x, y) and the workspace it was drawn
// for. A pointer outside every slot answers -1, which leaves the draft alone:
// the gesture only means something while it is over the strip.
func dockSlotAt(slots []dockWorkspaceHit, x, y int) (int, int) {
	for i, h := range slots {
		if y == h.Y && x >= h.X0 && x < h.X1 {
			return i, h.Workspace
		}
	}
	return -1, 0
}

// DockWorkspaceDragRelease finishes the gesture: a drag commits its draft and
// sends it to the daemon, and a release that never left the pill performs the
// switch the press deferred.
func (m *OS) DockWorkspaceDragRelease(x, y int) (bool, tea.Cmd) {
	d := m.dockWorkspaceDrag
	if !d.PressActive && !d.Dragging {
		return false, nil
	}
	m.dockWorkspaceDrag = dockWorkspaceDragState{}

	if d.Dragging {
		// Applied here as well as sent, so the strip keeps the arrangement the
		// pointer just built rather than snapping back to the old one and jumping
		// again when the daemon's push lands.
		m.WorkspaceOrder = d.Order
		return true, setWorkspaceOrderCmd(m.verbDialer(), m.SessionName, d.Order)
	}
	if ws := m.DockWorkspacePillAt(x, y); ws == d.Workspace {
		m.SwitchToWorkspace(ws)
	}
	return true, nil
}

// setWorkspaceOrderCmd writes the arrangement through the daemon, which owns it
// for the same reason it owns the workspace names: it has to survive a reattach
// and reach every other client attached to the session.
func setWorkspaceOrderCmd(dial agentMailDial, sessionName string, order []int) tea.Cmd {
	if sessionName == "" || len(order) == 0 {
		return nil
	}
	return labelVerbCmd(dial, "Arrange", "set-workspace-order", map[string]any{
		"session": sessionName, "order": order,
	})
}
