package hermes

import (
	"regexp"

	"github.com/rmandevs/pegboard/internal/agent"
	"github.com/rmandevs/pegboard/internal/mcp"
	"github.com/rmandevs/pegboard/internal/native"
	"github.com/rmandevs/pegboard/internal/secrets"
)

func (Provider) MCPFile(t agent.Target) native.File {
	return native.File{Path: t.Paths.MCPs, Format: native.YAML, Container: "mcp_servers"}
}

// Hermes expands ${VAR} and ${env:VAR} in command, args, env, url, and headers.
func nativeRef(r secrets.Ref) (string, bool) {
	if r.Kind == "env" {
		return "${" + r.Arg + "}", true
	}
	return "", false
}

func (Provider) EncodeMCP(m mcp.MCP, enc *agent.Encoder) (*native.Obj, error) {
	enc.Native = nativeRef
	o := native.NewObj()
	if m.Remote() {
		o.Set("url", enc.S(m.URL, "url")).SetIf("headers", enc.M(m.Headers, "headers"))
	} else {
		o.Set("command", enc.S(m.Command, "command")).
			SetIf("args", enc.L(m.Args, "args")).
			SetIf("env", enc.M(m.Env, "env"))
	}
	return o, enc.Err()
}

var (
	varRe       = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)
	contextVars = map[string]bool{
		"userHome":                true,
		"workspaceFolder":         true,
		"workspaceFolderBasename": true,
		"pathSeparator":           true,
	}
)

func toRef(s string) string {
	return varRe.ReplaceAllStringFunc(s, func(match string) string {
		name := match[2 : len(match)-1]
		if contextVars[name] {
			return match
		}
		return "${env:" + name + "}"
	})
}

func toRefs(l []string) []string {
	for i := range l {
		l[i] = toRef(l[i])
	}
	return l
}

func toRefMap(m map[string]string) map[string]string {
	for k, v := range m {
		m[k] = toRef(v)
	}
	return m
}

func (Provider) DecodeMCP(v any) (mcp.MCP, error) {
	e, _ := v.(map[string]any)
	m := mcp.MCP{
		Command: toRef(native.Str(e, "command")),
		Args:    toRefs(native.Strs(e, "args")),
		Env:     toRefMap(native.StrMap(e, "env")),
		URL:     toRef(native.Str(e, "url")),
		Headers: toRefMap(native.StrMap(e, "headers")),
	}
	return m, m.Validate()
}
