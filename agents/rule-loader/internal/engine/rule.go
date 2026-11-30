package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/goccy/go-yaml"
)

// Rule is one markdown rule file from the store.
//
// Frontmatter answers "what and when" (conditions, default state). Where a
// rule is enabled is decided only by config.toml, never by the rule itself.
type Rule struct {
	Name        string
	Path        string // absolute path
	RelPath     string // path relative to the rules directory
	Body        string
	Hash        string // sha256 of the whole file
	Default     bool   // true: on everywhere unless disabled; false: opt-in via config
	Globs       []string
	Keywords    []string
	AlwaysApply bool
	MatchAll    bool
	Warnings    []string
	Err         error // a rule with Err never applies (fail closed)
}

// Static reports whether the rule applies without file or prompt conditions.
func (r *Rule) Static() bool {
	return r.AlwaysApply || (len(r.Globs) == 0 && len(r.Keywords) == 0)
}

const maxRuleFiles = 1000

// LoadRules reads every .md/.mdc file under dir (recursively, skipping
// dot-prefixed entries) and returns them sorted by relative path.
// A missing directory yields no rules.
func LoadRules(dir string) ([]*Rule, error) {
	var rules []*Rule
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && path == dir {
				return fs.SkipAll
			}
			return err
		}
		name := d.Name()
		if path != dir && strings.HasPrefix(name, ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".md" && ext != ".mdc" {
			return nil
		}
		if len(rules) >= maxRuleFiles {
			return fs.SkipAll
		}
		rel, _ := filepath.Rel(dir, path)
		rules = append(rules, ParseRuleFile(path, filepath.ToSlash(rel)))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(rules, func(i, j int) bool { return rules[i].RelPath < rules[j].RelPath })

	seen := map[string]*Rule{}
	for _, r := range rules {
		if prev, ok := seen[r.Name]; ok {
			if r.Err == nil {
				r.Err = fmt.Errorf("duplicate rule name %q (already defined in %s)", r.Name, prev.RelPath)
			}
			continue
		}
		seen[r.Name] = r
	}
	return rules, nil
}

// ParseRuleFile reads and parses a rule; read or parse failures are recorded
// in Rule.Err instead of being returned.
func ParseRuleFile(path, rel string) *Rule {
	r := &Rule{Path: path, RelPath: rel, Default: true}
	stem := strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))
	r.Name = stem
	data, err := os.ReadFile(path)
	if err != nil {
		r.Err = err
		return r
	}
	sum := sha256.Sum256(data)
	r.Hash = hex.EncodeToString(sum[:])
	parseRule(r, string(data))
	return r
}

func parseRule(r *Rule, src string) {
	fm, body, has, err := splitFrontmatter(src)
	r.Body = strings.TrimSpace(body)
	if err != nil {
		r.Err = err
		return
	}
	if !has {
		return
	}
	var m map[string]any
	if strings.TrimSpace(fm) != "" {
		if err := yaml.Unmarshal([]byte(fm), &m); err != nil {
			first, _, _ := strings.Cut(err.Error(), "\n")
			r.Err = fmt.Errorf("frontmatter: %s", strings.TrimSpace(first))
			return
		}
	}
	for key, val := range m {
		switch key {
		case "name":
			s, ok := val.(string)
			if !ok || strings.TrimSpace(s) == "" {
				r.Err = fmt.Errorf("frontmatter: name must be a non-empty string")
				return
			}
			r.Name = strings.TrimSpace(s)
		case "description":
		case "default", "enabled":
			b, err := toOnOff(val)
			if err != nil {
				r.Err = fmt.Errorf("frontmatter: %s: %w", key, err)
				return
			}
			r.Default = b
		case "globs", "paths", "applyTo":
			list, err := toStringList(val, true)
			if err != nil {
				r.Err = fmt.Errorf("frontmatter: %s: %w", key, err)
				return
			}
			r.Globs = appendUnique(r.Globs, list...)
		case "keywords":
			list, err := toStringList(val, false)
			if err != nil {
				r.Err = fmt.Errorf("frontmatter: keywords: %w", err)
				return
			}
			r.Keywords = appendUnique(r.Keywords, list...)
		case "alwaysApply":
			b, ok := val.(bool)
			if !ok {
				r.Err = fmt.Errorf("frontmatter: alwaysApply must be true or false")
				return
			}
			r.AlwaysApply = b
		case "match":
			s, _ := val.(string)
			switch strings.ToLower(strings.TrimSpace(s)) {
			case "any":
				r.MatchAll = false
			case "all":
				r.MatchAll = true
			default:
				r.Err = fmt.Errorf("frontmatter: match must be \"any\" or \"all\"")
				return
			}
		default:
			r.Warnings = append(r.Warnings, fmt.Sprintf("unknown frontmatter key %q ignored", key))
		}
	}
	// A declared but empty condition list must never match (fail closed).
	for _, key := range []string{"globs", "paths", "applyTo", "keywords"} {
		if v, ok := m[key]; ok {
			if list, _ := toStringList(v, key != "keywords"); len(list) == 0 {
				r.Err = fmt.Errorf("frontmatter: %s is declared but empty", key)
				return
			}
		}
	}
}

// splitFrontmatter separates a leading YAML block delimited by lines that are
// exactly "---". It tolerates a BOM and CRLF line endings.
func splitFrontmatter(src string) (fm, body string, has bool, err error) {
	s := strings.TrimPrefix(src, "\ufeff")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if s != "---" && !strings.HasPrefix(s, "---\n") {
		return "", s, false, nil
	}
	rest := strings.TrimPrefix(strings.TrimPrefix(s, "---"), "\n")
	pos := 0
	for {
		nl := strings.IndexByte(rest[pos:], '\n')
		line := rest[pos:]
		if nl >= 0 {
			line = rest[pos : pos+nl]
		}
		if strings.TrimRight(line, " \t") == "---" {
			fm = rest[:pos]
			if nl >= 0 {
				body = rest[pos+nl+1:]
			}
			return fm, body, true, nil
		}
		if nl < 0 {
			return "", s, true, errors.New("frontmatter: missing closing ---")
		}
		pos += nl + 1
	}
}

func toOnOff(v any) (bool, error) {
	switch t := v.(type) {
	case bool:
		return t, nil
	case string:
		switch strings.ToLower(strings.TrimSpace(t)) {
		case "on", "true", "yes":
			return true, nil
		case "off", "false", "no":
			return false, nil
		}
	}
	return false, fmt.Errorf("expected on/off or true/false, got %v", v)
}

func toStringList(v any, splitComma bool) ([]string, error) {
	var out []string
	add := func(s string) {
		if splitComma {
			for _, part := range strings.Split(s, ",") {
				if p := strings.TrimSpace(part); p != "" {
					out = append(out, p)
				}
			}
			return
		}
		if p := strings.TrimSpace(s); p != "" {
			out = append(out, p)
		}
	}
	switch t := v.(type) {
	case nil:
		return nil, nil
	case string:
		add(t)
	case []any:
		for _, item := range t {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("list items must be strings, got %v", item)
			}
			add(s)
		}
	default:
		return nil, fmt.Errorf("expected a string or a list of strings, got %v", v)
	}
	return out, nil
}

func appendUnique(dst []string, items ...string) []string {
	for _, it := range items {
		dup := false
		for _, d := range dst {
			if d == it {
				dup = true
				break
			}
		}
		if !dup {
			dst = append(dst, it)
		}
	}
	return dst
}
