//go:build unix || windows

package session

import (
	"os"
	"testing"
)

// A child that inherited the pane can report done without a session ID
// before a second child reports idle. Neither may replace the live owner,
// even by repeating its ID first. The owner can still resume and exit.
func TestAgentOwnerRejectsNestedStateAndSession(t *testing.T) {
	owner := os.Getpid()
	child := owner + 1
	for _, state := range []AgentState{AgentStateWorking, AgentStateNeedsInput, AgentStateIdle, AgentStateDone} {
		t.Run(string(state), func(t *testing.T) {
			s := &Session{state: &SessionState{Windows: []WindowState{{ID: "pane"}}}}
			report := func(pid int, state AgentState, id string, want bool) {
				t.Helper()
				_, applied, reason, err := s.applyAgentReport("pane", AgentReport{
					Harness: "golder", HarnessPID: pid, State: state, SessionID: id,
				})
				if err != nil || applied != want || (!want && reason != agentRefusedForeignSession) {
					t.Fatalf("pid=%d state=%s id=%q: applied=%t reason=%q err=%v", pid, state, id, applied, reason, err)
				}
			}
			report(owner, state, "parent", true)
			report(child, AgentStateDone, "", false)
			report(child, AgentStateNone, "", false)
			report(child, AgentStateIdle, "temp", false)
			report(child, AgentStateIdle, "parent", false)
			for _, id := range []string{"parent", "temp"} {
				stored, ok, reason, err := s.applyAgentSession("pane", AgentSessionReport{Harness: "golder", HarnessPID: child, SessionID: id})
				if err != nil || ok || reason != agentRefusedForeignSession || stored != "parent" {
					t.Fatalf("session %q: stored=%q applied=%t reason=%s err=%v", id, stored, ok, reason, err)
				}
			}
			if w := s.GetState().Windows[0]; w.AgentSessionID != "parent" || w.AgentState != state || s.agentHarnessPIDs[w.ID] != owner {
				t.Fatal("nested reports changed the pane's state, resume ID or owner")
			}
			report(owner, AgentStateIdle, "resumed", true)
			report(owner, AgentStateNone, "", true)
			report(child, AgentStateIdle, "next", true)
		})
	}
}
