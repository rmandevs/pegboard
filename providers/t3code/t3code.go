// Package t3code is the T3 Code provider.
package t3code

import (
	"path/filepath"

	"github.com/rmandevs/pegboard/internal/agent"
)

type Provider struct{}

func (Provider) ID() string   { return "t3-code" }
func (Provider) Version() int { return 1 }

func homeDir(env agent.Env) string {
	return env.EnvDir("T3CODE_HOME", ".t3")
}

// Detect: installed if `t3` is on PATH or $T3CODE_HOME (~/.t3) exists.
// T3 Code keeps environment-level MCP servers in <t3-home>/userdata/settings.json
// and injects them into the coding agents it runs; skills and context belong to
// those underlying agents.
func (p Provider) Detect(env agent.Env, scope agent.Scope) []agent.Target {
	if scope != agent.Global {
		return nil
	}
	home := homeDir(env)
	settings := filepath.Join(home, "userdata", "settings.json")
	bin, evidence := env.Installed("t3", home, settings)
	if len(evidence) == 0 {
		return nil
	}
	return []agent.Target{env.NewTarget(p, scope, bin, evidence, agent.Paths{
		MCPs: settings,
	})}
}
