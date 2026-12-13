// Package opencode is the opencode provider.
package opencode

import (
	"path/filepath"

	"github.com/rmandevs/pegboard/internal/agent"
)

type Provider struct{}

func (Provider) ID() string   { return "opencode" }
func (Provider) Version() int { return 2 }

func configDir(env agent.Env) string {
	if d := env.Getenv("OPENCODE_CONFIG_DIR"); d != "" {
		return d
	}
	return filepath.Join(env.XDGConfig(), "opencode")
}

// configFile prefers an existing opencode.jsonc when opencode.json is absent,
// avoiding two competing config files in the same directory.
func configFile(dir string) string {
	j := filepath.Join(dir, "opencode.json")
	if agent.Exists(j) {
		return j
	}
	jc := filepath.Join(dir, "opencode.jsonc")
	if agent.Exists(jc) {
		return jc
	}
	return j
}

// Detect: installed if `opencode` is on PATH or its directory/config exists
// ($OPENCODE_CONFIG_DIR, $OPENCODE_CONFIG, or $XDG_CONFIG_HOME/opencode).
func (p Provider) Detect(env agent.Env, scope agent.Scope) []agent.Target {
	cfgDir := configDir(env)
	mcpPath := configFile(cfgDir)
	extra := []string{cfgDir}
	if cfg := env.Getenv("OPENCODE_CONFIG"); cfg != "" {
		mcpPath = cfg
		extra = append(extra, cfg)
	}
	bin, evidence := env.Installed("opencode", extra...)
	if len(evidence) == 0 {
		return nil
	}
	switch scope {
	case agent.Global:
		return []agent.Target{env.NewTarget(p, scope, bin, evidence, agent.Paths{
			MCPs:    mcpPath,
			Skills:  filepath.Join(cfgDir, "skills"),
			Context: filepath.Join(cfgDir, "AGENTS.md"),
		})}
	case agent.Project:
		dir := env.ProjectDir
		paths := agent.Paths{
			MCPs: configFile(dir),
			// .agents/skills: the "universal" directory shared with Codex.
			Skills:  filepath.Join(dir, ".agents", "skills"),
			Context: filepath.Join(dir, "AGENTS.md"),
		}
		return []agent.Target{env.NewTarget(p, scope, bin,
			env.Present(filepath.Join(dir, "opencode.json"), filepath.Join(dir, "opencode.jsonc"), filepath.Join(dir, ".opencode")), paths)}
	}
	return nil
}
