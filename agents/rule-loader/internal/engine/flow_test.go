package engine

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// stand is a throwaway world: a store, a git repo with a worktree, a second
// repo without a remote, and a non-repo directory.
type stand struct {
	t                          *testing.T
	home, state                string
	game, gameWT, other, plain string
}

func newStand(t *testing.T) *stand {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	base := t.TempDir()
	s := &stand{
		t:      t,
		home:   filepath.Join(base, "store"),
		state:  filepath.Join(base, "state"),
		game:   filepath.Join(base, "repos", "game"),
		gameWT: filepath.Join(base, "worktrees", "game-feature"),
		other:  filepath.Join(base, "repos", "other"),
		plain:  filepath.Join(base, "plain"),
	}
	for _, d := range []string{s.game, s.other, s.plain} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	s.git(s.game, "init", "-q", "-b", "main")
	write(t, filepath.Join(s.game, "project.godot"), "x")
	write(t, filepath.Join(s.game, "src", "player.gd"), "extends Node")
	s.git(s.game, "add", ".")
	s.git(s.game, "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-qm", "init")
	s.git(s.game, "remote", "add", "origin", "git@github.com:me/game.git")
	s.git(s.game, "worktree", "add", "-q", "-b", "feature", s.gameWT)
	s.git(s.other, "init", "-q", "-b", "main")

	write(t, filepath.Join(s.home, "rules", "global.md"), "Global rule body.")
	write(t, filepath.Join(s.home, "rules", "godot", "semble-search.md"),
		"---\ndefault: off\n---\nCode search in this repository uses semble.")
	write(t, filepath.Join(s.home, "rules", "godot", "gdscript-style.md"),
		"---\nglobs: [\"**/*.gd\"]\n---\nGDScript style: static typing.")
	write(t, filepath.Join(s.home, "rules", "testing.md"),
		"---\nkeywords: [тест, test]\n---\nTests run with make test.")
	write(t, filepath.Join(s.home, "rules", "broken-optin.md"),
		"---\ndefault: off\nglobs: [\n---\nmust never leak")
	write(t, filepath.Join(s.home, "rules", "local-only.md"),
		"---\ndefault: off\n---\nOther repo rule.")
	s.config(`
[[repo]]
match = ["github.com/me/game"]
enable = ["semble-search", "broken-optin"]

[[repo]]
match = ["**/repos/other"]
enable = ["local-only"]
`)
	return s
}

func (s *stand) git(dir string, args ...string) {
	s.t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		s.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func (s *stand) config(toml string) {
	s.t.Helper()
	write(s.t, filepath.Join(s.home, "config.toml"), toml)
}

func (s *stand) run(harness string, p Payload) *Result {
	s.t.Helper()
	res, err := Run(Options{Home: s.home, StateDir: s.state, Harness: harness}, p)
	if err != nil {
		s.t.Fatalf("run: %v", err)
	}
	return res
}

func delivered(res *Result) string {
	var names []string
	for _, d := range res.Decisions {
		if d.Delivered {
			names = append(names, d.Rule.Name)
		}
	}
	sort.Strings(names)
	return strings.Join(names, ",")
}

func start(cwd, session, source string) Payload {
	return Payload{SessionID: session, Cwd: cwd, HookEventName: EventSessionStart, Source: source}
}

func TestFlowRepoScopingAndWorktrees(t *testing.T) {
	s := newStand(t)

	if got := delivered(s.run("claude", start(s.game, "s1", "startup"))); got != "global,semble-search" {
		t.Fatalf("main checkout: %s", got)
	}
	if got := delivered(s.run("claude", start(s.gameWT, "s2", "startup"))); got != "global,semble-search" {
		t.Fatalf("worktree must inherit repo scope: %s", got)
	}
	if got := delivered(s.run("codex", start(s.other, "s3", "startup"))); got != "global,local-only" {
		t.Fatalf("repo without remote matched by path: %s", got)
	}
	if got := delivered(s.run("codex", start(s.plain, "s4", "startup"))); got != "global" {
		t.Fatalf("non-repo dir: %s", got)
	}
}

func TestFlowBrokenOptInNeverLeaks(t *testing.T) {
	s := newStand(t)
	res := s.run("claude", start(s.game, "s1", "startup"))
	if strings.Contains(res.Context, "must never leak") {
		t.Fatal("broken opt-in rule leaked into context")
	}
	found := false
	for _, n := range res.Notes {
		if strings.Contains(n, "broken-optin.md") {
			found = true
		}
	}
	if !found {
		t.Fatalf("broken rule must be reported in notes: %v", res.Notes)
	}
}

func TestFlowDedupGlobsKeywordsCompaction(t *testing.T) {
	s := newStand(t)
	sess := "claude-1"
	s.run("claude", start(s.game, sess, "startup"))

	// Statics are not repeated on the next prompt.
	if got := delivered(s.run("claude", Payload{SessionID: sess, Cwd: s.game, HookEventName: EventUserPromptSubmit, Prompt: "hello"})); got != "" {
		t.Fatalf("dedup: %s", got)
	}
	// Keyword rule (Cyrillic, prefix match).
	if got := delivered(s.run("claude", Payload{SessionID: sess, Cwd: s.game, HookEventName: EventUserPromptSubmit, Prompt: "Напиши тесты"})); got != "testing" {
		t.Fatalf("keywords: %s", got)
	}
	// Glob rule after Claude reads a .gd file, once.
	read := Payload{SessionID: sess, Cwd: s.game, HookEventName: EventPostToolUse, ToolName: "Read",
		ToolInput: json.RawMessage(`{"file_path":"` + filepath.Join(s.game, "src", "player.gd") + `"}`)}
	if got := delivered(s.run("claude", read)); got != "gdscript-style" {
		t.Fatalf("globs: %s", got)
	}
	if got := delivered(s.run("claude", read)); got != "" {
		t.Fatalf("glob dedup: %s", got)
	}
	// Compaction: SessionStart(compact) resets and re-sends statics only.
	if got := delivered(s.run("claude", start(s.game, sess, "compact"))); got != "global,semble-search" {
		t.Fatalf("compact: %s", got)
	}
	// Resume keeps the ledger.
	if got := delivered(s.run("claude", start(s.game, sess, "resume"))); got != "" {
		t.Fatalf("resume: %s", got)
	}
}

func TestFlowCodexApplyPatchAndPostCompact(t *testing.T) {
	s := newStand(t)
	sess := "codex-1"
	s.run("codex", start(s.gameWT, sess, "startup"))
	patch := Payload{SessionID: sess, Cwd: s.gameWT, HookEventName: EventPostToolUse, ToolName: "apply_patch",
		ToolInput: json.RawMessage(`{"command":"*** Begin Patch\n*** Update File: src/player.gd\n@@\n-a\n+b\n*** End Patch\n"}`)}
	res := s.run("codex", patch)
	if got := delivered(res); got != "gdscript-style" {
		t.Fatalf("apply_patch globs: %s", got)
	}
	var out struct {
		HookSpecificOutput struct {
			HookEventName     string `json:"hookEventName"`
			AdditionalContext string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(res.Output, &out); err != nil || out.HookSpecificOutput.HookEventName != EventPostToolUse ||
		!strings.Contains(out.HookSpecificOutput.AdditionalContext, `<rule name="gdscript-style"`) {
		t.Fatalf("output envelope: %s (%v)", res.Output, err)
	}
	// PostCompact: no output, ledger reset, so the next prompt re-sends statics.
	if res := s.run("codex", Payload{SessionID: sess, Cwd: s.gameWT, HookEventName: EventPostCompact, Trigger: "auto"}); res.Output != nil {
		t.Fatalf("PostCompact must not print: %s", res.Output)
	}
	if got := delivered(s.run("codex", Payload{SessionID: sess, Cwd: s.gameWT, HookEventName: EventUserPromptSubmit, Prompt: "go on"})); got != "global,semble-search" {
		t.Fatalf("after PostCompact: %s", got)
	}
}

func TestFlowSubagentGetsOwnLedger(t *testing.T) {
	s := newStand(t)
	sess := "claude-2"
	s.run("claude", start(s.game, sess, "startup"))
	sub := Payload{SessionID: sess, Cwd: s.game, HookEventName: EventSubagentStart, AgentID: "a1", AgentType: "Explore"}
	if got := delivered(s.run("claude", sub)); got != "global,semble-search" {
		t.Fatalf("subagent statics: %s", got)
	}
	// A glob rule fires separately inside the subagent and in the main session.
	read := func(agent string) Payload {
		return Payload{SessionID: sess, Cwd: s.game, HookEventName: EventPostToolUse, ToolName: "Read", AgentID: agent,
			ToolInput: json.RawMessage(`{"file_path":"` + filepath.Join(s.game, "src", "player.gd") + `"}`)}
	}
	if got := delivered(s.run("claude", read("a1"))); got != "gdscript-style" {
		t.Fatalf("subagent glob: %s", got)
	}
	if got := delivered(s.run("claude", read(""))); got != "gdscript-style" {
		t.Fatalf("main glob after subagent: %s", got)
	}
}

func TestFlowConfigToggleAndRuleEdit(t *testing.T) {
	s := newStand(t)
	sess := "claude-3"
	s.run("claude", start(s.game, sess, "startup"))

	// Editing a delivered rule re-delivers it.
	write(t, filepath.Join(s.home, "rules", "global.md"), "Global rule body v2.")
	if got := delivered(s.run("claude", Payload{SessionID: sess, Cwd: s.game, HookEventName: EventUserPromptSubmit, Prompt: "x"})); got != "global" {
		t.Fatalf("edited rule: %s", got)
	}
	// Global disable plus a repo-level disable win over defaults and enables.
	s.config(`
disabled = ["global"]

[[repo]]
match = ["github.com/me/*"]
enable = ["semble-search"]

[[repo]]
match = ["**/worktrees/game-*"]
disable = ["semble-search"]
`)
	if got := delivered(s.run("claude", start(s.game, "claude-4", "startup"))); got != "semble-search" {
		t.Fatalf("main checkout after toggle: %s", got)
	}
	if got := delivered(s.run("claude", start(s.gameWT, "claude-5", "startup"))); got != "" {
		t.Fatalf("worktree-specific disable: %s", got)
	}
}

func TestFlowBudgetDefersRules(t *testing.T) {
	s := newStand(t)
	s.config("[limits]\ncodex = 900\n")
	write(t, filepath.Join(s.home, "rules", "global.md"), strings.Repeat("g", 400))
	write(t, filepath.Join(s.home, "rules", "zz-second.md"), strings.Repeat("z", 400))
	sess := "codex-budget"
	first := s.run("codex", start(s.plain, sess, "startup"))
	if got := delivered(first); got != "global" || !strings.Contains(first.Context, "will follow later: zz-second") {
		t.Fatalf("first: %s\n%s", got, first.Context)
	}
	if got := delivered(s.run("codex", Payload{SessionID: sess, Cwd: s.plain, HookEventName: EventUserPromptSubmit, Prompt: "x"})); got != "zz-second" {
		t.Fatalf("deferred: %s", got)
	}
}

func TestFlowCorruptLedgerAndUnknownEvent(t *testing.T) {
	s := newStand(t)
	write(t, filepath.Join(s.state, LedgerKey("bad", "")+".json"), "{not json")
	if got := delivered(s.run("claude", Payload{SessionID: "bad", Cwd: s.plain, HookEventName: EventUserPromptSubmit, Prompt: "x"})); got != "global" {
		t.Fatalf("corrupt ledger must reset: %s", got)
	}
	if res := s.run("claude", Payload{SessionID: "x", Cwd: s.plain, HookEventName: "Stop"}); res.Output != nil {
		t.Fatal("unknown events must be silent")
	}
}
