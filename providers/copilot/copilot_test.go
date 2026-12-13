package copilot

import (
	"testing"

	"github.com/rmandevs/pegboard/internal/agent"
	"github.com/rmandevs/pegboard/internal/agent/agenttest"
)

func TestDetectNothing(t *testing.T) {
	m := agenttest.New(t)
	if got := (Provider{}).Detect(m.Env(), agent.Global); len(got) != 0 {
		t.Errorf("it should not detect anything: %+v", got)
	}
}

func TestDetectGlobalAndProject(t *testing.T) {
	m := agenttest.New(t)
	m.Bins["copilot"] = "1.0.124"
	got := (Provider{}).Detect(m.Env(), agent.Global)
	if len(got) != 1 || got[0].Paths.MCPs != m.Path("home/.copilot/mcp-config.json") || got[0].Paths.Skills != m.Path("home/.copilot/skills") {
		t.Fatalf("global: %+v", got)
	}
	m.File("proj/.github/mcp.json", "{}")
	proj := (Provider{}).Detect(m.Env(), agent.Project)
	if len(proj) != 1 || proj[0].Paths.MCPs != m.Path("proj/.github/mcp.json") || proj[0].Paths.Skills != m.Path("proj/.github/skills") || proj[0].Paths.Context != m.Path("proj/AGENTS.md") {
		t.Fatalf("project: %+v", proj)
	}
}

func TestDetectCopilotHome(t *testing.T) {
	m := agenttest.New(t)
	m.Vars["COPILOT_HOME"] = m.Mkdir("cop")
	got := (Provider{}).Detect(m.Env(), agent.Global)
	if len(got) != 1 || got[0].Paths.MCPs != m.Path("cop/mcp-config.json") || got[0].Paths.Skills != m.Path("cop/skills") {
		t.Fatalf("%+v", got)
	}
}
