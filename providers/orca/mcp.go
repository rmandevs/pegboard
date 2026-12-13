package orca

import (
	"github.com/rmandevs/pegboard/internal/agent"
	"github.com/rmandevs/pegboard/internal/mcp"
	"github.com/rmandevs/pegboard/internal/native"
)

// MCPFile is <userData>/mcp-servers/.orca/bot-tools.json, where Orca stores
// host-level MCP servers as a JSON array under "servers", each keyed by "name".
func (Provider) MCPFile(t agent.Target) native.File {
	return native.File{
		Path:      t.Paths.MCPs,
		Format:    native.JSON,
		Container: "servers",
		ArrayKey:  "name",
	}
}

// Orca's bot-tools.json does not interpolate environment variables: secrets
// are resolved and the plan warns that they remain in plain text.
func (Provider) EncodeMCP(m mcp.MCP, enc *agent.Encoder) (*native.Obj, error) {
	o := native.NewObj()
	if m.Remote() {
		o.Set("url", enc.S(m.URL, "url")).
			Set("transport", "http").
			SetIf("headers", enc.M(m.Headers, "headers"))
	} else {
		args := enc.L(m.Args, "args")
		if args == nil {
			args = []string{}
		}
		o.Set("command", enc.S(m.Command, "command")).
			Set("args", args).
			SetIf("env", enc.M(m.Env, "env"))
	}
	return o, enc.Err()
}

func (Provider) DecodeMCP(v any) (mcp.MCP, error) {
	e, _ := v.(map[string]any)
	args := native.Strs(e, "args")
	if len(args) == 0 {
		args = nil
	}
	m := mcp.MCP{
		Command: native.Str(e, "command"),
		Args:    args,
		Env:     native.StrMap(e, "env"),
		URL:     native.Str(e, "url"),
		Headers: native.StrMap(e, "headers"),
	}
	return m, m.Validate()
}
