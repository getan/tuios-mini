package mini_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/getan/tuios-mini/mini"
	"github.com/getan/tuios-mini/mini/control"
)

func TestWarmShellNewPanePromptE2E(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("warm shells need a POSIX shell")
	}
	if _, err := os.Stat("/bin/bash"); err != nil {
		t.Skip("no /bin/bash")
	}
	dir := shortDir(t)
	home := t.TempDir()
	rc := filepath.Join(home, ".bashrc")
	if err := os.WriteFile(rc, []byte("sleep 2\nPS1='WARM-E2E$ '\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	socket := filepath.Join(dir, "d.sock")
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	srv, err := mini.Start(ctx, mini.Config{
		SocketPath: socket, Session: "work", Shell: "/bin/bash", Cwd: dir,
		Width: 100, Height: 30, PaneEnv: []string{"HOME=" + home}, StopWhenEmpty: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	c, err := control.Dial(context.Background(), srv.Socket())
	if err != nil {
		srv.Stop()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = c.Close()
		srv.Stop()
	})
	time.Sleep(4 * time.Second)
	start := time.Now()
	w := call[newWindow](t, c, "new-window", map[string]any{
		"session": "work", "name": "warm-second", "focus": true,
	})
	if w.WindowID == "" {
		t.Fatal("new-window returned no window")
	}
	deadline := start.Add(1500 * time.Millisecond)
	for {
		content := call[capture](t, c, "capture-pane", map[string]any{
			"session": "work", "window": w.WindowID, "source": "visible", "lines": 50,
		})
		if strings.Contains(content.Content, "WARM-E2E$") {
			t.Logf("warm pane prompt in %s", time.Since(start))
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("new pane prompt took %s (expected a warm shell): %q", time.Since(start), content.Content)
		}
		time.Sleep(25 * time.Millisecond)
	}
}
