package engine

import (
	"encoding/json"
	"path/filepath"
	"strings"
)

// Payload is the union of hook stdin fields used by Claude Code and Codex.
type Payload struct {
	SessionID     string          `json:"session_id"`
	Cwd           string          `json:"cwd"`
	HookEventName string          `json:"hook_event_name"`
	Source        string          `json:"source,omitempty"`
	Prompt        string          `json:"prompt,omitempty"`
	ToolName      string          `json:"tool_name,omitempty"`
	ToolInput     json.RawMessage `json:"tool_input,omitempty"`
	ToolResponse  json.RawMessage `json:"tool_response,omitempty"`
	AgentID       string          `json:"agent_id,omitempty"`
	AgentType     string          `json:"agent_type,omitempty"`
	Trigger       string          `json:"trigger,omitempty"`
}

// Hook event names shared by both harnesses.
const (
	EventSessionStart     = "SessionStart"
	EventSubagentStart    = "SubagentStart"
	EventUserPromptSubmit = "UserPromptSubmit"
	EventPostToolUse      = "PostToolUse"
	EventPostCompact      = "PostCompact"
)

var pathKeys = []string{"file_path", "notebook_path", "path", "filePath", "target_path", "targetPath"}
var pathListKeys = []string{"paths", "file_paths", "filePaths"}
var patchKeys = []string{"command", "input", "patch", "cmd"}

var patchHeaders = []string{"*** Add File: ", "*** Update File: ", "*** Move to: "}

// FilePaths extracts files touched by a tool call: direct path fields
// (Claude Read/Write/Edit/NotebookEdit) and apply_patch headers (Codex).
// Relative paths are resolved against cwd.
func (p Payload) FilePaths() []string {
	if len(p.ToolInput) == 0 {
		return nil
	}
	var input map[string]any
	if err := json.Unmarshal(p.ToolInput, &input); err != nil {
		// Some harnesses may pass the raw patch as a JSON string.
		var s string
		if json.Unmarshal(p.ToolInput, &s) == nil {
			return resolveAll(p.Cwd, patchPaths(s))
		}
		return nil
	}
	var out []string
	for _, k := range pathKeys {
		if s, ok := input[k].(string); ok && s != "" {
			out = append(out, s)
		}
	}
	for _, k := range pathListKeys {
		if list, ok := input[k].([]any); ok {
			for _, it := range list {
				if s, ok := it.(string); ok && s != "" {
					out = append(out, s)
				}
			}
		}
	}
	for _, k := range patchKeys {
		if s, ok := input[k].(string); ok && strings.Contains(s, "*** ") {
			out = append(out, patchPaths(s)...)
		}
	}
	return resolveAll(p.Cwd, out)
}

func patchPaths(patch string) []string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(patch, "\r\n", "\n"), "\n") {
		for _, h := range patchHeaders {
			if strings.HasPrefix(line, h) {
				if f := strings.TrimSpace(strings.TrimPrefix(line, h)); f != "" {
					out = append(out, f)
				}
			}
		}
	}
	return out
}

func resolveAll(cwd string, paths []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, f := range paths {
		f = expandHome(f)
		if !filepath.IsAbs(f) && cwd != "" {
			f = filepath.Join(cwd, f)
		}
		f = filepath.Clean(f)
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	return out
}
