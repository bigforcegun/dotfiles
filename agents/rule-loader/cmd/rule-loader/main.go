// Command rule-loader injects rules from a central store into coding agent
// sessions through Claude Code and Codex hooks.
//
//	rule-loader hook [--harness claude|codex]   read a hook payload on stdin
//	rule-loader status [--cwd DIR]              show which rules are on here
//	rule-loader simulate [flags]                build a payload and run the hook
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"rule-loader/internal/engine"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "hook":
		os.Exit(cmdHook(os.Args[2:]))
	case "status":
		err = cmdStatus(os.Args[2:])
	case "simulate", "sim":
		err = cmdSimulate(os.Args[2:])
	case "version", "--version":
		fmt.Println("rule-loader", version)
	case "help", "-h", "--help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "rule-loader:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `rule-loader `+version+` — central rule store for Claude Code and Codex hooks

Usage:
  rule-loader hook [--harness claude|codex]
      Read a hook payload on stdin and print hookSpecificOutput JSON (or nothing).
      Never fails the hook: errors are logged and the exit code is 0.
  rule-loader status [--cwd DIR] [--home DIR]
      Show repository identity and whether each rule is on here, and why.
  rule-loader simulate --harness claude|codex --event EVENT [flags]
      Build a realistic payload, run the hook and explain every decision.
      Events: session-start, subagent-start, prompt, tool, compact
      (or the hook names SessionStart, SubagentStart, UserPromptSubmit, PostToolUse, PostCompact).

Environment:
  RULE_LOADER_HOME      store root with rules/ and config.toml
  RULE_LOADER_STATE     ledger directory (default ~/.cache/rule-loader/sessions)
  RULE_LOADER_DISABLED  set to 1 to make the hook a no-op
  RULE_LOADER_DEBUG     set to 1 to print decisions to stderr from the hook
`)
}

// ---------- paths ----------

func homeDir(flagVal string) string {
	if flagVal != "" {
		return flagVal
	}
	if v := os.Getenv("RULE_LOADER_HOME"); v != "" {
		return v
	}
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			root := filepath.Dir(filepath.Dir(real))
			if exists(filepath.Join(root, "rules")) || exists(filepath.Join(root, "config.toml")) {
				return root
			}
		}
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".dotfiles", "agents", "rule-loader")
}

func cacheRoot() string {
	if v := os.Getenv("XDG_CACHE_HOME"); v != "" {
		return filepath.Join(v, "rule-loader")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".cache", "rule-loader")
}

func stateDir(flagVal string) string {
	if flagVal != "" {
		return flagVal
	}
	if v := os.Getenv("RULE_LOADER_STATE"); v != "" {
		return v
	}
	return filepath.Join(cacheRoot(), "sessions")
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// ---------- hook ----------

func cmdHook(args []string) (code int) {
	fs := flag.NewFlagSet("hook", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	harness := fs.String("harness", "", "claude or codex")
	_ = fs.Parse(args)

	defer func() {
		if r := recover(); r != nil {
			logError(fmt.Errorf("panic: %v\n%s", r, debug.Stack()))
			code = 0
		}
	}()
	if os.Getenv("RULE_LOADER_DISABLED") == "1" {
		return 0
	}
	data, err := io.ReadAll(io.LimitReader(os.Stdin, 16<<20))
	if err != nil {
		logError(err)
		return 0
	}
	var p engine.Payload
	if err := json.Unmarshal(data, &p); err != nil {
		logError(fmt.Errorf("bad payload: %w", err))
		return 0
	}
	if fa := fs.Arg(0); fa != "" && p.HookEventName == "" {
		p.HookEventName = normalizeEvent(fa)
	}
	res, err := engine.Run(engine.Options{
		Home:     homeDir(""),
		StateDir: stateDir(""),
		Harness:  *harness,
	}, p)
	if err != nil {
		logError(err)
		return 0
	}
	if os.Getenv("RULE_LOADER_DEBUG") == "1" {
		explain(os.Stderr, res)
	}
	if res.Output != nil {
		os.Stdout.Write(res.Output)
		os.Stdout.Write([]byte("\n"))
	}
	return 0
}

func logError(err error) {
	dir := cacheRoot()
	_ = os.MkdirAll(dir, 0o755)
	f, ferr := os.OpenFile(filepath.Join(dir, "rule-loader.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if ferr != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %v\n", time.Now().Format(time.RFC3339), err)
}

// ---------- status ----------

func cmdStatus(args []string) error {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	cwd := fs.String("cwd", ".", "directory to evaluate")
	home := fs.String("home", "", "store root (default: RULE_LOADER_HOME or the binary's store)")
	fs.Parse(args)

	dir, _ := filepath.Abs(*cwd)
	h := homeDir(*home)
	rules, err := engine.LoadRules(filepath.Join(h, "rules"))
	if err != nil {
		return err
	}
	cfg, err := engine.LoadConfig(filepath.Join(h, "config.toml"))
	if err != nil {
		return err
	}
	repo := engine.IdentifyRepo(dir)

	fmt.Printf("store:      %s\n", h)
	printRepo(os.Stdout, repo)
	fmt.Println()
	if len(rules) == 0 {
		fmt.Println("no rules found")
	}
	for _, r := range rules {
		on, why := engine.Enablement(r, cfg, repo)
		state := "off"
		if on {
			state = "ON "
		}
		fmt.Printf("%s  %-28s %-34s %s\n", state, r.Name, kind(r), why)
	}
	notes := append([]string{}, cfg.Warnings...)
	notes = append(notes, cfg.UnknownRuleRefs(rules)...)
	for _, r := range rules {
		for _, w := range r.Warnings {
			notes = append(notes, r.RelPath+": "+w)
		}
	}
	if len(notes) > 0 {
		fmt.Println("\nwarnings:")
		for _, n := range notes {
			fmt.Println("  -", n)
		}
	}
	return nil
}

func kind(r *engine.Rule) string {
	if r.Err != nil {
		return "[invalid]"
	}
	if r.AlwaysApply {
		return "[always]"
	}
	if r.Static() {
		return "[static]"
	}
	var parts []string
	if len(r.Globs) > 0 {
		parts = append(parts, "globs="+strings.Join(r.Globs, ","))
	}
	if len(r.Keywords) > 0 {
		parts = append(parts, "keywords="+strings.Join(r.Keywords, ","))
	}
	mode := "any"
	if r.MatchAll {
		mode = "all"
	}
	s := "[" + mode + ": " + strings.Join(parts, " ") + "]"
	if len(s) > 34 {
		s = s[:31] + "..]"
	}
	return s
}

func printRepo(w io.Writer, repo engine.RepoID) {
	if !repo.IsRepo {
		fmt.Fprintf(w, "repo:       (not a git repository) %s\n", repo.Cwd)
		return
	}
	fmt.Fprintf(w, "repo:       %s\n", repo.Label())
	fmt.Fprintf(w, "  remote:     %s\n", orDash(repo.Remote))
	fmt.Fprintf(w, "  common dir: %s\n", repo.CommonDir)
	fmt.Fprintf(w, "  main root:  %s\n", repo.MainRoot)
	fmt.Fprintf(w, "  worktree:   %s\n", repo.Toplevel)
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// ---------- simulate ----------

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func cmdSimulate(args []string) error {
	fs := flag.NewFlagSet("simulate", flag.ExitOnError)
	harness := fs.String("harness", "claude", "claude or codex")
	event := fs.String("event", "session-start", "session-start|subagent-start|prompt|tool|compact")
	cwd := fs.String("cwd", ".", "session working directory")
	session := fs.String("session", "sim-session", "session id (reuse it to chain events)")
	source := fs.String("source", "startup", "SessionStart source: startup|resume|clear|compact|fork")
	prompt := fs.String("prompt", "", "UserPromptSubmit prompt text")
	tool := fs.String("tool", "", "PostToolUse tool name (default Read for claude, apply_patch for codex)")
	agentID := fs.String("agent-id", "", "subagent id (SubagentStart, or events inside a subagent)")
	agentType := fs.String("agent-type", "", "subagent type")
	home := fs.String("home", "", "store root")
	state := fs.String("state", "", "ledger dir (default: $TMPDIR/rule-loader-sim, separate from real sessions)")
	quiet := fs.Bool("quiet", false, "print only the hook stdout")
	reset := fs.Bool("reset", false, "delete the simulated ledger before running")
	var files multiFlag
	fs.Var(&files, "file", "file touched by the tool (repeatable)")
	fs.Parse(args)

	if *harness != "claude" && *harness != "codex" {
		return errors.New("--harness must be claude or codex")
	}
	dir, _ := filepath.Abs(*cwd)
	ev := normalizeEvent(*event)
	if ev == "" {
		return fmt.Errorf("unknown event %q", *event)
	}
	sd := *state
	if sd == "" {
		sd = filepath.Join(os.TempDir(), "rule-loader-sim")
	}
	if *reset {
		os.Remove(filepath.Join(sd, engine.LedgerKey(*session, *agentID)+".json"))
	}

	p := buildPayload(*harness, ev, dir, *session, *source, *prompt, *tool, *agentID, *agentType, files)
	raw, _ := json.MarshalIndent(p, "", "  ")

	res, err := engine.Run(engine.Options{Home: homeDir(*home), StateDir: sd, Harness: *harness}, decodePayload(raw))
	if err != nil {
		return err
	}
	if *quiet {
		if res.Output != nil {
			fmt.Println(string(res.Output))
		}
		return nil
	}
	fmt.Printf("=== %s · %s · session=%s", *harness, ev, *session)
	if *agentID != "" {
		fmt.Printf(" · agent=%s", *agentID)
	}
	fmt.Println(" ===")
	fmt.Println("--- payload (stdin) ---")
	fmt.Println(string(raw))
	fmt.Println("--- engine ---")
	explain(os.Stdout, res)
	fmt.Println("--- hook stdout ---")
	if res.Output == nil {
		fmt.Println("(empty: nothing injected)")
	} else {
		fmt.Println(string(res.Output))
		fmt.Println("--- context as the model sees it ---")
		fmt.Println(res.Context)
	}
	return nil
}

func decodePayload(raw []byte) engine.Payload {
	var p engine.Payload
	_ = json.Unmarshal(raw, &p)
	return p
}

func normalizeEvent(e string) string {
	switch strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(e, "-", ""), "_", "")) {
	case "sessionstart", "start", "session":
		return engine.EventSessionStart
	case "subagentstart", "subagent":
		return engine.EventSubagentStart
	case "userpromptsubmit", "prompt":
		return engine.EventUserPromptSubmit
	case "posttooluse", "tool":
		return engine.EventPostToolUse
	case "postcompact", "compact":
		return engine.EventPostCompact
	}
	return ""
}

// buildPayload mirrors the documented stdin shapes of each harness.
func buildPayload(harness, ev, cwd, session, source, prompt, tool, agentID, agentType string, files []string) map[string]any {
	p := map[string]any{
		"session_id":      session,
		"cwd":             cwd,
		"hook_event_name": ev,
		"transcript_path": filepath.Join(os.TempDir(), "rule-loader-sim", session+".jsonl"),
	}
	if harness == "claude" {
		p["permission_mode"] = "default"
	} else {
		p["model"] = "gpt-sim"
		p["permission_mode"] = "default"
		if ev != engine.EventSessionStart {
			p["turn_id"] = "turn-sim"
		}
	}
	if agentID != "" && ev != engine.EventSessionStart {
		p["agent_id"] = agentID
		if agentType == "" {
			agentType = "general-purpose"
		}
		p["agent_type"] = agentType
	}
	switch ev {
	case engine.EventSessionStart:
		p["source"] = source
	case engine.EventSubagentStart:
		if agentID == "" {
			p["agent_id"] = "sim-agent"
			p["agent_type"] = "general-purpose"
		}
	case engine.EventUserPromptSubmit:
		p["prompt"] = prompt
	case engine.EventPostCompact:
		p["trigger"] = "manual"
	case engine.EventPostToolUse:
		if harness == "claude" {
			if tool == "" {
				tool = "Read"
			}
			p["tool_name"] = tool
			f := ""
			if len(files) > 0 {
				f = absUnder(cwd, files[0])
			}
			key := "file_path"
			if tool == "NotebookEdit" {
				key = "notebook_path"
			}
			p["tool_input"] = map[string]any{key: f}
			p["tool_response"] = map[string]any{"filePath": f, "type": "text"}
		} else {
			if tool == "" {
				tool = "apply_patch"
			}
			p["tool_name"] = tool
			var b strings.Builder
			b.WriteString("*** Begin Patch\n")
			for _, f := range files {
				fmt.Fprintf(&b, "*** Update File: %s\n@@\n-old\n+new\n", f)
			}
			b.WriteString("*** End Patch\n")
			p["tool_input"] = map[string]any{"command": b.String()}
			p["tool_response"] = map[string]any{"output": "Success. Updated the following files:"}
		}
	}
	return p
}

func absUnder(cwd, f string) string {
	if filepath.IsAbs(f) {
		return f
	}
	return filepath.Join(cwd, f)
}

func explain(w io.Writer, res *engine.Result) {
	printRepo(w, res.Repo)
	fmt.Fprintf(w, "ledger:     %s\n", res.LedgerKey)
	if len(res.Files) > 0 {
		fmt.Fprintf(w, "files:      %s\n", strings.Join(res.Files, ", "))
	}
	for _, d := range res.Decisions {
		mark := "  ·"
		switch {
		case d.Delivered:
			mark = "  ✔ INJECT"
		case d.Omitted:
			mark = "  … LATER "
		case d.Enabled && d.Satisfied && d.AlreadyDelivered:
			mark = "  = SENT  "
		case d.Enabled:
			mark = "  ○ WAIT  "
		default:
			mark = "  ✘ OFF   "
		}
		line := fmt.Sprintf("%s %-26s %s", mark, d.Rule.Name, d.EnabledWhy)
		if d.Enabled {
			line += " | " + d.SatisfiedWhy
		}
		fmt.Fprintln(w, line)
	}
	for _, n := range res.Notes {
		fmt.Fprintln(w, "  ! "+n)
	}
}
