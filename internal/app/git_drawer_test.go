package app

import (
	"testing"

	"github.com/getan/tuios-mini/internal/config"
	"github.com/getan/tuios-mini/internal/review"
	"github.com/getan/tuios-mini/internal/terminal"
)

func TestGitDrawerMoveAndRepositoryChoice(t *testing.T) {
	m := NewOS(OSOptions{UserConfig: config.DefaultConfig()})
	m.CurrentWorkspace = 1
	m.SessionName = "session"
	m.Windows = []*terminal.Window{{ID: "w1", Workspace: 1}, {ID: "w2", Workspace: 1}}
	m.FocusedWindow = 0
	m.gitDrawer = gitDrawerState{
		open: true, kind: review.HistoryRepos,
		rows: []string{"/repo/one\tw1\tone", "/repo/two\tw2\ttwo"},
	}

	m.GitDrawerMove(1)
	if m.gitDrawer.selected != 1 {
		t.Fatalf("selected = %d", m.gitDrawer.selected)
	}
	m.GitDrawerEdge(false)
	if m.gitDrawer.selected != 0 {
		t.Fatalf("home selected = %d", m.gitDrawer.selected)
	}
	m.GitDrawerMove(1)
	m.GitDrawerActivate()
	if m.gitDrawer.open {
		t.Fatal("the repository choice left the drawer open")
	}
	if m.gitTarget.Window != "w2" {
		t.Fatalf("git target = %q, want the chosen repository's pane", m.gitTarget.Window)
	}
	if m.FocusedWindow != 0 {
		t.Fatal("choosing a repository moved the terminal focus")
	}
}

func TestGitDrawerVisibleRowsStayInTheWindow(t *testing.T) {
	m := NewOS(OSOptions{UserConfig: config.DefaultConfig()})
	m.gitDrawer = gitDrawerState{open: true, rows: make([]string, 50)}
	m.GitDrawerEdge(true)
	if m.gitDrawer.selected != 49 {
		t.Fatalf("selected = %d", m.gitDrawer.selected)
	}
	if m.gitDrawer.scroll+gitDrawerVisibleRows() <= 49 {
		t.Fatalf("scroll %d did not follow the selection", m.gitDrawer.scroll)
	}
}

func TestGitDrawerCommitOpensALazyDetail(t *testing.T) {
	m := NewOS(OSOptions{UserConfig: config.DefaultConfig()})
	m.gitStatus.Origin.Session = "session"
	m.gitDrawer = gitDrawerState{
		open: true, kind: review.HistoryCommits,
		rows: []string{"abc123 2026-10-30 Author subject"},
	}
	m.GitDrawerActivate()
	if m.gitDrawer.kind != review.HistoryCommit || !m.gitDrawer.loading {
		t.Fatalf("drawer = %#v, want a loading commit detail", m.gitDrawer)
	}
	if len(m.gitDrawer.rows) != 0 {
		t.Fatalf("commit rows were fetched before the detail opened: %#v", m.gitDrawer.rows)
	}
	if m.gitDrawer.parent == nil || m.gitDrawer.parent.kind != review.HistoryCommits {
		t.Fatal("the commits list was not kept as the detail's parent")
	}
	m.GitDrawerClose()
	if m.gitDrawer.kind != review.HistoryCommits || len(m.gitDrawer.rows) != 1 {
		t.Fatalf("closing the detail lost the commits list: %#v", m.gitDrawer)
	}
}

func TestGitDrawerDetailKinds(t *testing.T) {
	tests := []struct {
		name string
		kind review.HistoryKind
		row  string
		want review.HistoryKind
		ref  string
	}{
		{"commit", review.HistoryCommits, "abc123 2026-10-30 Author subject", review.HistoryCommit, "abc123"},
		{"file", review.HistoryFile, "def456 2026-10-30 Author subject", review.HistoryCommit, "def456"},
		{"graph", review.HistoryGraph, "* abc7890 (HEAD -> main) subject", review.HistoryCommit, "abc7890"},
		{"branch", review.HistoryBranches, "feature origin/feature 2026-10-30 subject", review.HistoryBranch, "feature"},
		{"tag", review.HistoryTags, "v1.2.3 2026-10-30", review.HistoryTag, "v1.2.3"},
		{"stash", review.HistoryStashes, "stash@{0} 2026-10-30 WIP", review.HistoryStash, "stash@{0}"},
		{"remote", review.HistoryRemotes, "upstream  https://example.com/repo.git", review.HistoryRemote, "upstream"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kind, ref := gitDrawerDetail(tt.kind, tt.row)
			if kind != tt.want || ref != tt.ref {
				t.Fatalf("detail = %q %q, want %q %q", kind, ref, tt.want, tt.ref)
			}
		})
	}
}

func TestGitHistoryOriginFollowsTheFocusedPane(t *testing.T) {
	m := NewOS(OSOptions{UserConfig: config.DefaultConfig()})
	m.SessionName = "session"
	m.CurrentWorkspace = 1
	m.Windows = []*terminal.Window{
		{ID: "old", Workspace: 1, Cwd: "/old"},
		{ID: "current", Workspace: 1, Cwd: "/current"},
	}
	m.FocusedWindow = 1
	m.gitStatus.Origin = gitStatusOrigin{Session: "session", Window: "old", Dir: "/old"}
	origin, ok := m.gitHistoryOrigin()
	if !ok || origin.Window != "current" || origin.Dir != "/current" {
		t.Fatalf("history origin = %#v, %v; want the focused pane", origin, ok)
	}
}

func TestExternalGitTargetDoesNotNeedAPane(t *testing.T) {
	m := NewOS(OSOptions{UserConfig: config.DefaultConfig()})
	m.setGitTargetExternal("/tmp/external-repo")
	target, ok := m.gitTargetOrigin()
	if !ok || !target.External || target.Dir != "/tmp/external-repo" {
		t.Fatalf("external target = %#v, %v", target, ok)
	}
	if target.Window != "" || target.Session != "" {
		t.Fatalf("external target acquired a pane identity: %#v", target)
	}
}

func TestGitBranchDrawerRefreshKeepsSelectionByName(t *testing.T) {
	m := NewOS(OSOptions{UserConfig: config.DefaultConfig()})
	m.gitDrawer = gitDrawerState{
		open: true, gen: 7, kind: review.HistoryBranches, title: "branches",
		rows: []string{
			"main origin/main 2026-01-01 subject",
			"feature origin/feature 2026-01-02 subject",
		},
		selected: 1, selectionKey: "feature",
	}
	m.Update(gitHistoryMsg{Gen: 7, Rows: []string{
		"main origin/main 2026-01-01 subject",
		"new origin/new 2026-01-03 subject",
		"feature origin/feature 2026-01-02 subject",
	}})
	if m.gitDrawer.selected != 2 || m.gitDrawer.rows[2] != "feature origin/feature 2026-01-02 subject" {
		t.Fatalf("selection after refresh = %d %q, want the feature row", m.gitDrawer.selected, m.gitDrawer.rows[m.gitDrawer.selected])
	}
	if m.gitDrawer.selectionKey != "" {
		t.Fatalf("selectionKey survived the answer: %q", m.gitDrawer.selectionKey)
	}
}

func TestGitWatchRefreshesOnlyTheBranchesDrawer(t *testing.T) {
	m := NewOS(OSOptions{UserConfig: config.DefaultConfig()})
	m.gitDrawer = gitDrawerState{
		open: true, gen: 4, kind: review.HistoryBranches,
		rows:     []string{"main origin/main 2026-01-01 subject", "feature origin/feature 2026-01-02 subject"},
		selected: 1, origin: gitStatusOrigin{External: true, Dir: "/tmp/repo"},
	}
	cmd := m.refreshGitDrawerOnWatch()
	if cmd == nil {
		t.Fatal("watcher did not refresh the open branches drawer")
	}
	if m.gitDrawer.gen != 5 || m.gitDrawer.selectionKey != "feature" || m.gitDrawer.loading {
		t.Fatalf("refresh state = %#v, want gen=5 key=feature without loading", m.gitDrawer)
	}
	m.gitDrawer.kind = review.HistoryCommits
	if m.refreshGitDrawerOnWatch() != nil {
		t.Fatal("a non-branches drawer was refreshed by a worktree event")
	}
}
