package engine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// Options configure one engine run.
type Options struct {
	Home     string // store root: rules/ and config.toml
	StateDir string // ledger directory
	Harness  string // "claude", "codex" or "" (affects output budget only)
	DryRun   bool   // evaluate without persisting the ledger
	Now      func() time.Time
}

// Decision explains what happened to one rule in this run.
type Decision struct {
	Rule             *Rule
	Enabled          bool
	EnabledWhy       string
	Satisfied        bool
	SatisfiedWhy     string
	AlreadyDelivered bool
	Delivered        bool
	Omitted          bool // matched but did not fit the output budget
}

// Result of handling one hook event.
type Result struct {
	Event     string
	LedgerKey string
	Repo      RepoID
	Files     []string // files observed in this event
	Decisions []Decision
	Context   string
	Output    []byte // stdout for the harness; nil when there is nothing to say
	Notes     []string
}

// Run handles one hook payload end to end.
func Run(opts Options, p Payload) (*Result, error) {
	now := time.Now
	if opts.Now != nil {
		now = opts.Now
	}
	res := &Result{Event: p.HookEventName}

	rules, err := LoadRules(filepath.Join(opts.Home, "rules"))
	if err != nil {
		return res, fmt.Errorf("load rules: %w", err)
	}
	cfg, err := LoadConfig(filepath.Join(opts.Home, "config.toml"))
	if err != nil {
		return res, err
	}
	res.Notes = append(res.Notes, cfg.Warnings...)
	res.Notes = append(res.Notes, cfg.UnknownRuleRefs(rules)...)
	for _, r := range rules {
		for _, w := range r.Warnings {
			res.Notes = append(res.Notes, r.RelPath+": "+w)
		}
		if r.Err != nil {
			res.Notes = append(res.Notes, r.RelPath+": "+r.Err.Error())
		}
	}

	res.Repo = IdentifyRepo(p.Cwd)
	root := res.Repo.Root()
	if rp := realPath(root); rp != "" {
		root = rp
	}

	agent := p.AgentID
	res.LedgerKey = LedgerKey(p.SessionID, agent)
	ledger := LoadLedger(opts.StateDir, res.LedgerKey)

	switch p.HookEventName {
	case EventSessionStart:
		switch p.Source {
		case "resume", "fork":
			// keep history: earlier injections are still in the transcript
		default: // startup, clear, compact, or unknown
			ledger.Reset()
		}
		if p.Source == "startup" && !opts.DryRun {
			PruneLedgers(opts.StateDir, 14*24*time.Hour, now())
		}
	case EventSubagentStart:
		ledger.Reset()
	case EventPostCompact:
		ledger.Reset()
		if !opts.DryRun {
			_ = ledger.Save(now())
		}
		return res, nil
	case EventUserPromptSubmit, EventPostToolUse:
	default:
		return res, nil
	}

	if p.HookEventName == EventPostToolUse {
		for _, f := range p.FilePaths() {
			if rp := realPath(f); rp != "" {
				f = rp
			}
			res.Files = append(res.Files, f)
		}
		ledger.Observe(res.Files...)
	}

	// Enablement first, then keyword hits for enabled rules, then conditions.
	for _, r := range rules {
		d := Decision{Rule: r}
		d.Enabled, d.EnabledWhy = Enablement(r, cfg, res.Repo)
		if d.Enabled && p.HookEventName == EventUserPromptSubmit && len(r.Keywords) > 0 {
			if ok, _ := KeywordMatch(r.Keywords, p.Prompt); ok {
				ledger.KeywordHits[r.Name] = true
			}
		}
		if d.Enabled {
			d.Satisfied, d.SatisfiedWhy = conditions(r, ledger, root)
		}
		d.AlreadyDelivered = ledger.Delivered[r.Name] == r.Hash && r.Hash != ""
		res.Decisions = append(res.Decisions, d)
	}

	var deliver []*Rule
	for i := range res.Decisions {
		d := &res.Decisions[i]
		if d.Enabled && d.Satisfied && !d.AlreadyDelivered {
			deliver = append(deliver, d.Rule)
		}
	}

	text, included := Format(deliver, res.Repo, cfg.LimitFor(opts.Harness), cfg.PerRuleLimit())
	for i := range res.Decisions {
		d := &res.Decisions[i]
		if d.Enabled && d.Satisfied && !d.AlreadyDelivered {
			if included[d.Rule.Name] {
				d.Delivered = true
				ledger.Delivered[d.Rule.Name] = d.Rule.Hash
			} else {
				d.Omitted = true
			}
		}
	}
	res.Context = text
	if text != "" {
		out := map[string]any{
			"hookSpecificOutput": map[string]any{
				"hookEventName":     p.HookEventName,
				"additionalContext": text,
			},
		}
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false) // keep <rule> tags readable; still valid JSON
		_ = enc.Encode(out)
		res.Output = bytes.TrimRight(buf.Bytes(), "\n")
	}

	if !opts.DryRun {
		if err := ledger.Save(now()); err != nil {
			res.Notes = append(res.Notes, "ledger save failed: "+err.Error())
		}
	}
	return res, nil
}

// Enablement decides whether a rule is on for a repository and explains why.
// Order: rule default, then global `disabled`, then matching [[repo]] scopes
// in file order (a later scope wins).
func Enablement(r *Rule, cfg *Config, repo RepoID) (bool, string) {
	if r.Err != nil {
		return false, "invalid rule: " + r.Err.Error()
	}
	on := r.Default
	why := "default: on"
	if !on {
		why = "default: off"
	}
	if contains(cfg.Disabled, r.Name) {
		on, why = false, "disabled globally in config"
	}
	for i, s := range cfg.Repos {
		ok, pat := repo.MatchesAny(s.Match)
		if !ok {
			continue
		}
		if contains(s.Enable, r.Name) {
			on, why = true, fmt.Sprintf("enabled by [[repo]] #%d (%s)", i+1, pat)
		}
		if contains(s.Disable, r.Name) {
			on, why = false, fmt.Sprintf("disabled by [[repo]] #%d (%s)", i+1, pat)
		}
	}
	return on, why
}

func conditions(r *Rule, l *Ledger, root string) (bool, string) {
	if r.AlwaysApply {
		return true, "alwaysApply"
	}
	if r.Static() {
		return true, "no conditions (static)"
	}
	var checks []bool
	var why []string
	if len(r.Globs) > 0 {
		hit := ""
		for _, f := range l.Files {
			if GlobMatch(r.Globs, root, f) {
				hit = f
				break
			}
		}
		checks = append(checks, hit != "")
		if hit != "" {
			why = append(why, "globs matched "+relOrAbs(root, hit))
		} else {
			why = append(why, "globs: no matching file observed")
		}
	}
	if len(r.Keywords) > 0 {
		ok := l.KeywordHits[r.Name]
		checks = append(checks, ok)
		if ok {
			why = append(why, "keywords matched a prompt")
		} else {
			why = append(why, "keywords: no matching prompt")
		}
	}
	result := false
	if r.MatchAll {
		result = true
		for _, c := range checks {
			result = result && c
		}
	} else {
		for _, c := range checks {
			result = result || c
		}
	}
	mode := "any"
	if r.MatchAll {
		mode = "all"
	}
	return result, fmt.Sprintf("match %s: %s", mode, strings.Join(why, "; "))
}

func relOrAbs(root, f string) string {
	if root != "" {
		if r, err := filepath.Rel(root, f); err == nil && !strings.HasPrefix(r, "..") {
			return filepath.ToSlash(r)
		}
	}
	return f
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
