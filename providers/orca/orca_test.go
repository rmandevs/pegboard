package orca

import (
	"path/filepath"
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
	m.Bins["orca"] = "1.4.284"
	env := m.Env()
	got := (Provider{}).Detect(env, agent.Global)
	wantMCP := filepath.Join(userDataDir(env), "mcp-servers", ".orca", "bot-tools.json")
	if len(got) != 1 || got[0].Version != "1.4.284" || got[0].Paths.MCPs != wantMCP || got[0].Paths.Skills != m.Path("home/.agents/skills") {
		t.Fatalf("global: %+v", got)
	}
	m.File("proj/orca.yaml", "setup: []\n")
	proj := (Provider{}).Detect(env, agent.Project)
	if len(proj) != 1 || proj[0].Paths.MCPs != "" || proj[0].Paths.Skills != m.Path("proj/.agents/skills") || proj[0].Paths.Context != m.Path("proj/AGENTS.md") {
		t.Fatalf("project: %+v", proj)
	}
	if len(proj[0].Evidence) != 1 || proj[0].Evidence[0] != "orca.yaml" {
		t.Errorf("evidence: %v", proj[0].Evidence)
	}
}

func TestDetectUserDataPathAndOrcaIDE(t *testing.T) {
	m := agenttest.New(t)
	m.Vars["ORCA_USER_DATA_PATH"] = m.Mkdir("orca-ud")
	got := (Provider{}).Detect(m.Env(), agent.Global)
	if len(got) != 1 || got[0].Paths.MCPs != m.Path("orca-ud/mcp-servers/.orca/bot-tools.json") {
		t.Fatalf("ORCA_USER_DATA_PATH: %+v", got)
	}

	m2 := agenttest.New(t)
	m2.Bins["orca-ide"] = "1.4.284"
	got2 := (Provider{}).Detect(m2.Env(), agent.Global)
	if len(got2) != 1 || got2[0].Version != "1.4.284" {
		t.Fatalf("orca-ide: %+v", got2)
	}
}
