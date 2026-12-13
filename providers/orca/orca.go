// Package orca is the Orca (Stably AI) provider.
package orca

import (
	"path/filepath"
	"runtime"

	"github.com/rmandevs/pegboard/internal/agent"
)

type Provider struct{}

func (Provider) ID() string   { return "orca" }
func (Provider) Version() int { return 1 }

// userDataDir is Orca's userData directory: $ORCA_USER_DATA_PATH, or the
// Electron platform default (macOS ~/Library/Application Support/orca,
// Windows %APPDATA%\orca, Linux $XDG_CONFIG_HOME/orca).
func userDataDir(env agent.Env) string {
	if d := env.Getenv("ORCA_USER_DATA_PATH"); d != "" {
		return d
	}
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(env.Home, "Library", "Application Support", "orca")
	case "windows":
		if ad := env.Getenv("APPDATA"); ad != "" {
			return filepath.Join(ad, "orca")
		}
		return filepath.Join(env.Home, "AppData", "Roaming", "orca")
	default:
		return filepath.Join(env.XDGConfig(), "orca")
	}
}

// Detect: installed if `orca` or `orca-ide` is on PATH, or its userData
// directory or ~/.orca exists. Orca keeps host-level MCP servers in
// <userData>/mcp-servers/.orca/bot-tools.json and uses the shared
// .agents/skills directory and project AGENTS.md.
func (p Provider) Detect(env agent.Env, scope agent.Scope) []agent.Target {
	ud := userDataDir(env)
	dotOrca := filepath.Join(env.Home, ".orca")
	bin, evidence := env.Installed("orca", ud, dotOrca)
	if len(evidence) == 0 {
		bin, evidence = env.Installed("orca-ide", ud, dotOrca)
	}
	if len(evidence) == 0 {
		return nil
	}
	switch scope {
	case agent.Global:
		return []agent.Target{env.NewTarget(p, scope, bin, evidence, agent.Paths{
			MCPs:   filepath.Join(ud, "mcp-servers", ".orca", "bot-tools.json"),
			Skills: filepath.Join(env.Home, ".agents", "skills"),
		})}
	case agent.Project:
		dir := env.ProjectDir
		paths := agent.Paths{
			Skills:  filepath.Join(dir, ".agents", "skills"),
			Context: filepath.Join(dir, "AGENTS.md"),
		}
		return []agent.Target{env.NewTarget(p, scope, bin,
			env.Present(filepath.Join(dir, "orca.yaml"), filepath.Join(dir, ".orca"), paths.Skills, paths.Context), paths)}
	}
	return nil
}
