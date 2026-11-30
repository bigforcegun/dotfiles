package engine

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Format renders rules as factual context (not as out-of-band "system"
// commands, which Claude Code may treat as prompt injection). It returns the
// text and the set of rule names that fit into the total budget; rules that
// do not fit stay undelivered and are retried on the next event.
func Format(rules []*Rule, repo RepoID, total, perRule int) (string, map[string]bool) {
	included := map[string]bool{}
	if len(rules) == 0 {
		return "", included
	}
	where := "directory " + repo.Cwd
	if repo.IsRepo {
		where = "repository " + repo.Label()
	}
	header := fmt.Sprintf("The user's rule-loader configuration attaches these working rules to this session (%s). They describe how this user wants work done here.\n\n", where)

	var b strings.Builder
	b.WriteString(header)
	used := utf8.RuneCountInString(header)
	var omitted []string
	for _, r := range rules {
		block := renderRule(r, perRule)
		n := utf8.RuneCountInString(block)
		if used+n > total {
			if len(included) == 0 {
				// Always deliver at least one rule, truncated to the budget.
				room := total - used - 120
				if room < 200 {
					omitted = append(omitted, r.Name)
					continue
				}
				block = renderRule(r, room)
				n = utf8.RuneCountInString(block)
			} else {
				omitted = append(omitted, r.Name)
				continue
			}
		}
		b.WriteString(block)
		used += n
		included[r.Name] = true
	}
	if len(included) == 0 {
		return "", included
	}
	if len(omitted) > 0 {
		fmt.Fprintf(&b, "(%d more matching rules did not fit this message and will follow later: %s)\n", len(omitted), strings.Join(omitted, ", "))
	}
	return strings.TrimRight(b.String(), "\n"), included
}

func renderRule(r *Rule, limit int) string {
	body := strings.ReplaceAll(r.Body, "</rule>", "<\\/rule>")
	if limit > 0 && utf8.RuneCountInString(body) > limit {
		body = truncateRunes(body, limit) + fmt.Sprintf("\n[rule truncated; full text: %s]", r.Path)
	}
	return fmt.Sprintf("<rule name=%q file=%q>\n%s\n</rule>\n\n", r.Name, r.RelPath, body)
}

func truncateRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	i := 0
	for pos := range s {
		if i == n {
			return s[:pos]
		}
		i++
	}
	return s
}
