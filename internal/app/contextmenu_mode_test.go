package app

import "testing"

// The mode pill carries the zoom suffix (" Z"), so its right-click menu is the
// place the zoom toggle is reachable from the pill itself.
func TestModePillMenuOffersZoomToggle(t *testing.T) {
	m := ctxMenuOS(t, 120, 40)
	dockBarRow(t, m)
	if !m.dockModeHit.Active {
		t.Fatal("render did not record the mode pill rectangle")
	}
	h := m.dockModeHit
	m.OpenContextMenu(h.X0, h.Y)
	if m.ContextMenu == nil || m.ContextMenu.Target != CtxTargetDockMode {
		t.Fatalf("right-click on the mode pill opened %+v, want CtxTargetDockMode", m.ContextMenu)
	}
	if got := m.ContextMenuSelectedActionAt(t, "toggle_zoom"); got != "toggle_zoom" {
		t.Fatalf("mode menu zoom action = %q", got)
	}
	for _, action := range []string{"toggle_zoom", "new_window", "toggle_tiling", "restore_all"} {
		found := false
		for _, item := range m.ContextMenu.Items {
			if item.Action == action {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("mode menu lost the dock action %q: %+v", action, m.ContextMenu.Items)
		}
	}
	m.CloseContextMenu()

	// The rest of the dock still opens the dock menu.
	m.OpenContextMenu(m.Width-1, h.Y)
	if m.ContextMenu == nil || m.ContextMenu.Target == CtxTargetDockMode {
		t.Fatalf("right-click away from the mode pill was classified as the mode pill: %+v", m.ContextMenu)
	}
}
