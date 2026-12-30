package input

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/getan/tuios-mini/internal/app"
	"github.com/getan/tuios-mini/internal/config"
	"github.com/getan/tuios-mini/internal/terminal"
)

// ctxOS builds an OS with a registry, a visible pane and a minimized one, which
// between them can reach every context menu target.
func ctxOS(t *testing.T) *app.OS {
	t.Helper()
	cfg := config.DefaultConfig()
	o := app.NewOS(app.OSOptions{
		UserConfig:      cfg,
		KeybindRegistry: config.NewKeybindRegistry(cfg),
	})
	o.Width, o.Height = 120, 40
	o.EffectiveWidth, o.EffectiveHeight = 120, 40
	o.Windows = []*terminal.Window{
		{ID: "a", CustomName: "editor", X: 0, Y: 0, Width: 60, Height: 30, Workspace: 1},
		{ID: "b", CustomName: "logs", Width: 20, Height: 10, Workspace: 1, Minimized: true},
	}
	o.CurrentWorkspace, o.FocusedWindow = 1, 0
	return o
}

// ctxMenuAnchors is one anchor per target.
var ctxMenuAnchors = []struct {
	name string
	x, y int
}{
	{"pane inside", 5, 5},
	{"pane top row", 5, 0},
	{"desktop", 100, 20},
	{"dock", 1, 39},
}

// TestContextMenuActionsAreRegistered is the guard that makes a context menu
// row more than a string, submenu rows included.
//
// Every row names an action ID and nothing else, and the input layer hands that
// ID to the same ActionDispatcher a keybinding goes through. If a row named an
// action nobody registered, clicking it would silently do nothing, and the only
// way to find out would be to click it. This checks every row of every menu
// against the dispatcher.
func TestContextMenuActionsAreRegistered(t *testing.T) {
	o := ctxOS(t)
	dispatcher := GetDispatcher()

	seen := 0
	for _, a := range ctxMenuAnchors {
		o.OpenContextMenu(a.x, a.y)
		if o.ContextMenu == nil {
			t.Fatalf("%s: no menu opened at (%d,%d)", a.name, a.x, a.y)
		}
		var checkItems func(string, []app.ContextMenuItem)
		checkItems = func(name string, items []app.ContextMenuItem) {
			for _, it := range items {
				if it.Sep || it.Back {
					continue
				}
				if it.Action != "" {
					seen++
					if !dispatcher.HasAction(it.Action) {
						t.Errorf("%s: row %q names action %q, which the dispatcher does not have; "+
							"clicking it would do nothing", name, it.Label, it.Action)
					}
					if _, ok := config.ActionDescriptions[it.Action]; !ok {
						t.Errorf("%s: row %q names action %q, which has no description in the registry",
							name, it.Label, it.Action)
					}
				}
				if len(it.Submenu) > 0 {
					checkItems(name+" > "+it.Label, it.Submenu)
				}
			}
		}
		checkItems(a.name, o.ContextMenu.Items)
		o.CloseContextMenu()
	}
	if seen == 0 {
		t.Fatal("no menu rows were checked; the menus are empty")
	}
}

// TestPaneMenuMoveToSubmenuMovesPaneAndFollows is the keyboard path through the
// pane menu's Move to submenu: Enter opens it, a tab named and numbered past
// nine can be chosen, and the action moves the pane there and follows it.
func TestPaneMenuMoveToSubmenuMovesPaneAndFollows(t *testing.T) {
	o := ctxOS(t)
	o.WorkspaceNames = map[int]string{1: "editor", 2: "build", 12: "deploy"}
	o.CurrentWorkspace, o.FocusedWindow = 1, 0

	o.OpenContextMenu(5, 5)
	if o.ContextMenu == nil {
		t.Fatal("pane menu did not open")
	}
	moveIdx := -1
	for i, it := range o.ContextMenu.Items {
		if it.Label == "Move to" {
			moveIdx = i
			break
		}
	}
	if moveIdx < 0 {
		t.Fatal("pane menu has no Move to row")
	}
	if o.ContextMenu.Items[moveIdx].Dim {
		t.Fatal("Move to is dimmed although two other workspace tabs are visible")
	}

	o.ContextMenu.Selected = moveIdx
	o, _ = handleContextMenuKey(tea.KeyPressMsg{Code: tea.KeyEnter}, o)
	if o.ContextMenu == nil || o.ContextMenu.Title != "Move to workspace" {
		t.Fatalf("Enter on Move to left menu %+v, want the Move to workspace submenu", o.ContextMenu)
	}

	target := -1
	for i, it := range o.ContextMenu.Items {
		if it.Action == "move_to_workspace" && it.Workspace == 12 {
			target = i
			if !strings.Contains(it.Label, "deploy") {
				t.Errorf("workspace 12 row label = %q, want its tab name", it.Label)
			}
		}
	}
	if target < 0 {
		t.Fatal("Move to submenu does not list workspace 12")
	}

	o.ContextMenu.Selected = target
	o, _ = handleContextMenuKey(tea.KeyPressMsg{Code: tea.KeyEnter}, o)
	if o.ContextMenu != nil {
		t.Fatal("menu stayed open after choosing a workspace")
	}
	if got := o.Windows[0].Workspace; got != 12 {
		t.Fatalf("moved pane workspace = %d, want 12", got)
	}
	if got := o.CurrentWorkspace; got != 12 {
		t.Fatalf("current workspace after follow = %d, want 12", got)
	}
	if got := o.FocusedWindow; got != 0 {
		t.Fatalf("focused window after follow = %d, want 0", got)
	}
	if got := o.TakeMenuWorkspace(); got != 0 {
		t.Fatalf("menu workspace target was not cleared after dispatch: %d", got)
	}
}
