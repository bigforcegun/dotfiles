package engine

import (
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bmatcuk/doublestar/v4"
)

// GlobMatch reports whether a file matches the rule globs.
//
// Semantics:
//   - relative patterns match the path relative to the repository root;
//   - patterns without "/" also match the base name at any depth (*.ts);
//   - patterns starting with "/" or "~" match the absolute path;
//   - "!pattern" excludes; dot files are matched by "*".
func GlobMatch(patterns []string, root, file string) bool {
	abs := file
	if !filepath.IsAbs(abs) && root != "" {
		abs = filepath.Join(root, abs)
	}
	abs = filepath.ToSlash(filepath.Clean(abs))
	rel := ""
	if root != "" {
		if r, err := filepath.Rel(root, filepath.FromSlash(abs)); err == nil && !strings.HasPrefix(r, "..") {
			rel = filepath.ToSlash(r)
		}
	}
	base := pathBase(abs)

	test := func(pat string) bool {
		pat = strings.TrimSpace(pat)
		if pat == "" {
			return false
		}
		if strings.HasPrefix(pat, "/") || strings.HasPrefix(pat, "~") {
			ok, _ := doublestar.Match(filepath.ToSlash(expandHome(pat)), abs)
			return ok
		}
		pat = strings.TrimPrefix(pat, "./")
		if rel != "" {
			if ok, _ := doublestar.Match(pat, rel); ok {
				return true
			}
		}
		if !strings.Contains(pat, "/") {
			ok, _ := doublestar.Match(pat, base)
			return ok
		}
		return false
	}

	matched := false
	for _, p := range patterns {
		if strings.HasPrefix(p, "!") {
			if test(p[1:]) {
				return false
			}
			continue
		}
		if !matched && test(p) {
			matched = true
		}
	}
	return matched
}

func pathBase(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

// KeywordMatch reports whether any keyword occurs in text starting at a word
// boundary. Matching is case-insensitive and Unicode-aware, and is a prefix
// match: "тест" matches "тесты" and "тестирование", "test" matches "testing",
// but "test" does not match "contest".
func KeywordMatch(keywords []string, text string) (bool, string) {
	if text == "" {
		return false, ""
	}
	hay := strings.ToLower(text)
	for _, kw := range keywords {
		needle := strings.ToLower(strings.TrimSpace(kw))
		if needle == "" {
			continue
		}
		start := 0
		for start <= len(hay) {
			i := strings.Index(hay[start:], needle)
			if i < 0 {
				break
			}
			i += start
			if i == 0 {
				return true, kw
			}
			prev, _ := utf8.DecodeLastRuneInString(hay[:i])
			if !isWordRune(prev) {
				return true, kw
			}
			start = i + len(needle)
		}
	}
	return false, ""
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
