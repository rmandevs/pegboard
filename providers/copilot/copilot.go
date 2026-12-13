// Package copilot is the GitHub Copilot CLI provider.
package copilot

import (
	"path/filepath"

	"github.com/rmandevs/pegboard/internal/agent"
)

type Provider struct{}

func (Provider) ID() string   { return "copilot" }
func (Provider) Version() int { return 2 }

func configDir(env agent.Env) string {
	return env.EnvDir("COPILOT_HOME", ".copilot")
}

// Detect: installed if `copilot` is on PATH or $COPILOT_HOME (~/.copilot)
// exists. Globally it reads MCPs from mcp-config.json and skills from skills/;
// in a project it reads shared MCPs from .github/mcp.json, skills from
// .github/skills, and instructions from AGENTS.md.
func (p Provider) Detect(env agent.Env, scope agent.Scope) []agent.Target {
	dir := configDir(env)
	bin, evidence := env.Installed("copilot", dir)
	if len(evidence) == 0 {
		return nil
	}
	switch scope {
	case agent.Global:
		return []agent.Target{env.NewTarget(p, scope, bin, evidence, agent.Paths{
			MCPs:   filepath.Join(dir, "mcp-config.json"),
			Skills: filepath.Join(dir, "skills"),
		})}
	case agent.Project:
		mcps := filepath.Join(env.ProjectDir, ".github", "mcp.json")
		skills := filepath.Join(env.ProjectDir, ".github", "skills")
		paths := agent.Paths{
			MCPs:    mcps,
			Skills:  skills,
			Context: filepath.Join(env.ProjectDir, "AGENTS.md"),
		}
		return []agent.Target{env.NewTarget(p, scope, bin, env.Present(mcps, skills, paths.Context), paths)}
	}
	return nil
}
