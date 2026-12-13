package t3code

import (
	"regexp"

	"github.com/rmandevs/pegboard/internal/agent"
	"github.com/rmandevs/pegboard/internal/mcp"
	"github.com/rmandevs/pegboard/internal/native"
	"github.com/rmandevs/pegboard/internal/secrets"
)

// MCPFile: ~/.t3/userdata/settings.json, under mcpServers.
func (Provider) MCPFile(t agent.Target) native.File {
	return native.File{Path: t.Paths.MCPs, Format: native.JSON, Container: "mcpServers"}
}

// T3 Code expands ${NAME}, ${NAME:-default}, and ${env:NAME} when starting an
// agent session.
func nativeRef(r secrets.Ref) (string, bool) {
	if r.Kind == "env" {
		return "${" + r.Arg + "}", true
	}
	return "", false
}

// EncodeMCP writes the documented snippet shape that T3 Code reads directly
// from userdata/settings.json.
func (Provider) EncodeMCP(m mcp.MCP, enc *agent.Encoder) (*native.Obj, error) {
	enc.Native = nativeRef
	o := native.NewObj()
	if m.Remote() {
		o.Set("url", enc.S(m.URL, "url")).
			SetIf("headers", enc.M(m.Headers, "headers"))
	} else {
		o.Set("command", enc.S(m.Command, "command")).
			SetIf("args", enc.L(m.Args, "args")).
			SetIf("env", enc.M(m.Env, "env"))
	}
	return o, enc.Err()
}

var varRe = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

func toRef(s string) string { return varRe.ReplaceAllString(s, "$${env:$1}") }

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

// varList decodes T3 Code's canonical [{name, value, ...}] array saved by its
// Settings UI into a map of string values.
func varList(e map[string]any, key string) map[string]string {
	raw, ok := e[key].([]any)
	if !ok || len(raw) == 0 {
		return nil
	}
	out := map[string]string{}
	for _, item := range raw {
		obj, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name := native.Str(obj, "name")
		if name == "" {
			continue
		}
		if redacted, _ := obj["valueRedacted"].(bool); redacted {
			continue
		}
		out[name] = toRef(native.Str(obj, "value"))
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// DecodeMCP reads both the flat snippet shape ({command, args, env} /
// {url, headers}) and the canonical {enabled, transport: {...}} shape T3 Code's
// UI saves.
func (Provider) DecodeMCP(v any) (mcp.MCP, error) {
	e, _ := v.(map[string]any)
	if tr, ok := e["transport"].(map[string]any); ok {
		args := toRefs(native.Strs(tr, "args"))
		if len(args) == 0 {
			args = nil
		}
		env := varList(tr, "env")
		if env == nil {
			env = toRefMap(native.StrMap(tr, "env"))
		}
		headers := varList(tr, "headers")
		if headers == nil {
			headers = toRefMap(native.StrMap(tr, "headers"))
		}
		m := mcp.MCP{
			Command: toRef(native.Str(tr, "command")),
			Args:    args,
			Env:     env,
			URL:     toRef(native.Str(tr, "url")),
			Headers: headers,
		}
		return m, m.Validate()
	}
	url := native.Str(e, "url")
	if url == "" {
		url = native.Str(e, "serverUrl")
	}
	m := mcp.MCP{
		Command: toRef(native.Str(e, "command")),
		Args:    toRefs(native.Strs(e, "args")),
		Env:     toRefMap(native.StrMap(e, "env")),
		URL:     toRef(url),
		Headers: toRefMap(native.StrMap(e, "headers")),
	}
	return m, m.Validate()
}
