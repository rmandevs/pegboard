package t3code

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

func TestDetectGlobalOnly(t *testing.T) {
	m := agenttest.New(t)
	m.Bins["t3"] = "0.14.0"
	m.File("home/.t3/userdata/settings.json", "{}")
	got := (Provider{}).Detect(m.Env(), agent.Global)
	if len(got) != 1 || got[0].Version != "0.14.0" {
		t.Fatalf("global: %+v", got)
	}
	if got[0].Paths.MCPs != m.Path("home/.t3/userdata/settings.json") || got[0].Paths.Skills != "" || got[0].Paths.Context != "" {
		t.Errorf("paths: %+v", got[0].Paths)
	}
	if proj := (Provider{}).Detect(m.Env(), agent.Project); len(proj) != 0 {
		t.Errorf("t3-code should have no project scope: %+v", proj)
	}
}

func TestDetectT3CodeHome(t *testing.T) {
	m := agenttest.New(t)
	m.Vars["T3CODE_HOME"] = m.Mkdir("t3h")
	got := (Provider{}).Detect(m.Env(), agent.Global)
	if len(got) != 1 || got[0].Paths.MCPs != m.Path("t3h/userdata/settings.json") {
		t.Fatalf("%+v", got)
	}
}

func TestDecodeCanonicalAndSnippet(t *testing.T) {
	// Canonical shape written by T3 Code's Settings UI.
	got, err := (Provider{}).DecodeMCP(map[string]any{
		"enabled": true,
		"transport": map[string]any{
			"type":    "stdio",
			"command": "npx",
			"args":    []any{"-y", "@modelcontextprotocol/server-github"},
			"env": []any{
				map[string]any{"name": "GITHUB_TOKEN", "value": "${GITHUB_TOKEN}", "sensitive": false},
				map[string]any{"name": "SECRET", "value": "", "sensitive": true, "valueRedacted": true},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Command != "npx" || len(got.Args) != 2 || got.Env["GITHUB_TOKEN"] != "${env:GITHUB_TOKEN}" {
		t.Fatalf("canonical stdio: %+v", got)
	}
	if _, ok := got.Env["SECRET"]; ok {
		t.Errorf("redacted value should be skipped: %+v", got.Env)
	}

	// Flat snippet shape with serverUrl and ${env:VAR}.
	remote, err := (Provider{}).DecodeMCP(map[string]any{
		"serverUrl": "https://mcp.linear.app/mcp",
		"headers": map[string]any{
			"Authorization": "Bearer ${env:LINEAR_TOKEN}",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if remote.URL != "https://mcp.linear.app/mcp" || remote.Headers["Authorization"] != "Bearer ${env:LINEAR_TOKEN}" {
		t.Fatalf("snippet http: %+v", remote)
	}
}
