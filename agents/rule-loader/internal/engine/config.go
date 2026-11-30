package engine

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/BurntSushi/toml"
)

// Config is the single place that decides where rules are enabled.
type Config struct {
	Disabled []string    `toml:"disabled"`
	Repos    []RepoScope `toml:"repo"`
	Limits   Limits      `toml:"limits"`
	Warnings []string    `toml:"-"`
}

// RepoScope enables or disables rules for repositories matching any pattern.
// Patterns are globs matched against the normalized origin remote
// (host/owner/repo), the git common dir, the main checkout root and the
// current worktree root. A leading ~ is expanded.
type RepoScope struct {
	Match   []string `toml:"match"`
	Enable  []string `toml:"enable"`
	Disable []string `toml:"disable"`
}

// Limits caps the injected text per hook call, in characters.
type Limits struct {
	Claude  int `toml:"claude"`
	Codex   int `toml:"codex"`
	Default int `toml:"default"`
	PerRule int `toml:"per_rule"`
}

const (
	defaultLimitClaude = 9000
	defaultLimitCodex  = 6000
	defaultLimitOther  = 6000
	defaultPerRule     = 6000
)

// LoadConfig reads config.toml; a missing file is an empty config.
func LoadConfig(path string) (*Config, error) {
	cfg := &Config{}
	md, err := toml.DecodeFile(path, cfg)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, nil
		}
		return nil, fmt.Errorf("config %s: %w", path, err)
	}
	for _, key := range md.Undecoded() {
		cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("unknown config key %q ignored", key.String()))
	}
	for i, s := range cfg.Repos {
		if len(s.Match) == 0 {
			cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("[[repo]] #%d has no match patterns and never applies", i+1))
		}
	}
	return cfg, nil
}

// LimitFor returns the total character budget for a harness.
func (c *Config) LimitFor(harness string) int {
	pick := func(v, def int) int {
		if v > 0 {
			return v
		}
		return def
	}
	switch harness {
	case "claude":
		return pick(c.Limits.Claude, defaultLimitClaude)
	case "codex":
		return pick(c.Limits.Codex, defaultLimitCodex)
	}
	return pick(c.Limits.Default, defaultLimitOther)
}

// PerRuleLimit returns the per-rule character cap.
func (c *Config) PerRuleLimit() int {
	if c.Limits.PerRule > 0 {
		return c.Limits.PerRule
	}
	return defaultPerRule
}

// KnownNames reports enable/disable entries that reference no loaded rule.
func (c *Config) UnknownRuleRefs(rules []*Rule) []string {
	names := map[string]bool{}
	for _, r := range rules {
		names[r.Name] = true
	}
	var out []string
	check := func(where string, list []string) {
		for _, n := range list {
			if !names[n] {
				out = append(out, fmt.Sprintf("%s references unknown rule %q", where, n))
			}
		}
	}
	check("disabled", c.Disabled)
	for i, s := range c.Repos {
		check(fmt.Sprintf("[[repo]] #%d enable", i+1), s.Enable)
		check(fmt.Sprintf("[[repo]] #%d disable", i+1), s.Disable)
	}
	return out
}
