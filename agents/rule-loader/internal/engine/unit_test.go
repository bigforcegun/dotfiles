package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitFrontmatter(t *testing.T) {
	cases := []struct {
		name, src, fm, body string
		has, err            bool
	}{
		{"none", "# hi\n", "", "# hi\n", false, false},
		{"basic", "---\na: 1\n---\nbody\n", "a: 1\n", "body\n", true, false},
		{"bom+crlf", "\ufeff---\r\na: 1\r\n---\r\nbody", "a: 1\n", "body", true, false},
		{"empty", "---\n---\nbody", "", "body", true, false},
		{"dashes inside value do not close", "---\na: \"x --- y\"\nb: ----\n---\nbody", "a: \"x --- y\"\nb: ----\n", "body", true, false},
		{"unterminated", "---\na: 1\nbody", "", "", true, true},
	}
	for _, c := range cases {
		fm, body, has, err := splitFrontmatter(c.src)
		if has != c.has || (err != nil) != c.err {
			t.Errorf("%s: has=%v err=%v", c.name, has, err)
			continue
		}
		if !c.err && (fm != c.fm || body != c.body) {
			t.Errorf("%s: fm=%q body=%q", c.name, fm, body)
		}
	}
}

func parse(t *testing.T, src string) *Rule {
	t.Helper()
	r := &Rule{Name: "r", Default: true}
	parseRule(r, src)
	return r
}

func TestParseRule(t *testing.T) {
	r := parse(t, "---\nname: semble\ndefault: off\nglobs: \"*.gd, *.tscn\"\npaths: [\"src/**\"]\napplyTo:\n  - \"*.gd\"\nkeywords: [поиск]\nmatch: all\n---\nUse semble.\n")
	if r.Err != nil {
		t.Fatal(r.Err)
	}
	if r.Name != "semble" || r.Default || !r.MatchAll || r.Body != "Use semble." {
		t.Fatalf("unexpected rule: %+v", r)
	}
	if strings.Join(r.Globs, "|") != "*.gd|*.tscn|src/**" {
		t.Fatalf("globs merge/dedup: %v", r.Globs)
	}
	if strings.Join(r.Keywords, "|") != "поиск" {
		t.Fatalf("keywords: %v", r.Keywords)
	}

	if r := parse(t, "---\ndefault: false\n---\nx"); r.Default || r.Err != nil {
		t.Fatalf("default false: %+v", r)
	}
	if r := parse(t, "---\nenabled: on\n---\nx"); !r.Default || r.Err != nil {
		t.Fatalf("enabled alias: %+v", r)
	}
	if r := parse(t, "---\nfoo: 1\n---\nx"); r.Err != nil || len(r.Warnings) != 1 {
		t.Fatalf("unknown key must warn, not fail: %+v", r)
	}
	// Fail closed: these must all set Err.
	for _, src := range []string{
		"---\nalwaysApply: yes-please\n---\nx",
		"---\nglobs: []\n---\nx",
		"---\nkeywords: \"\"\n---\nx",
		"---\nmatch: some\n---\nx",
		"---\ndefault: maybe\n---\nx",
		"---\nglobs: [1, 2]\n---\nx",
		"---\n: : bad yaml [\n---\nx",
		"---\ndefault: off\nunterminated\n",
	} {
		if r := parse(t, src); r.Err == nil {
			t.Errorf("expected error for %q", src)
		}
	}
}

func TestLoadRulesDuplicatesAndDotfiles(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.md"), "A")
	write(t, filepath.Join(dir, "sub", "a.mdc"), "dup")
	write(t, filepath.Join(dir, ".hidden", "h.md"), "H")
	write(t, filepath.Join(dir, ".dot.md"), "D")
	write(t, filepath.Join(dir, "note.txt"), "T")
	rules, err := LoadRules(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 2 {
		t.Fatalf("want 2 rules, got %d", len(rules))
	}
	if rules[0].Err != nil || rules[1].Err == nil {
		t.Fatalf("second rule with the same name must be invalid: %v / %v", rules[0].Err, rules[1].Err)
	}
	if missing, err := LoadRules(filepath.Join(dir, "nope")); err != nil || len(missing) != 0 {
		t.Fatalf("missing dir: %v %v", missing, err)
	}
}

func TestGlobMatch(t *testing.T) {
	root := "/repo"
	home, _ := os.UserHomeDir()
	cases := []struct {
		pats []string
		file string
		want bool
	}{
		{[]string{"**/*.gd"}, "/repo/src/a/player.gd", true},
		{[]string{"*.gd"}, "/repo/src/a/player.gd", true}, // basename at any depth
		{[]string{"src/*.gd"}, "/repo/src/a/player.gd", false},
		{[]string{"src/**/*.gd"}, "/repo/src/a/player.gd", true},
		{[]string{"**/*.gd", "!**/addons/**"}, "/repo/addons/x.gd", false},
		{[]string{"*.{tscn,tres}"}, "/repo/scenes/m.tres", true},
		{[]string{".env*"}, "/repo/.env.local", true},
		{[]string{"src/**"}, "/elsewhere/src/a.gd", false}, // outside root
		{[]string{"/elsewhere/**"}, "/elsewhere/src/a.gd", true},
		{[]string{"~/notes/**"}, filepath.Join(home, "notes", "x.md"), true},
		{[]string{"src/a.gd"}, "src/a.gd", true}, // relative input resolved against root
	}
	for _, c := range cases {
		if got := GlobMatch(c.pats, root, c.file); got != c.want {
			t.Errorf("GlobMatch(%v, %s) = %v, want %v", c.pats, c.file, got, c.want)
		}
	}
}

func TestKeywordMatch(t *testing.T) {
	cases := []struct {
		kws  []string
		text string
		want bool
	}{
		{[]string{"тест"}, "тест", true},
		{[]string{"тест"}, "напиши тесты для игрока", true},
		{[]string{"тест"}, "Тестирование", true},
		{[]string{"тест"}, "контест", false},
		{[]string{"test"}, "contest", false},
		{[]string{"test"}, "Testing now", true},
		{[]string{"unit test"}, "add a unit test please", true},
		{[]string{"поиск"}, "семантический_поиск", false}, // underscore is a word char
		{[]string{"go"}, "", false},
	}
	for _, c := range cases {
		if got, _ := KeywordMatch(c.kws, c.text); got != c.want {
			t.Errorf("KeywordMatch(%v, %q) = %v, want %v", c.kws, c.text, got, c.want)
		}
	}
}

func TestNormalizeRemote(t *testing.T) {
	cases := map[string]string{
		"git@github.com:BigForceGun/dotfiles.git":           "github.com/BigForceGun/dotfiles",
		"https://github.com/bigforcegun/dotfiles.git":       "github.com/bigforcegun/dotfiles",
		"https://user:tok@GitHub.com/o/r":                   "github.com/o/r",
		"ssh://git@gitlab.example.com:2222/group/sub/r.git": "gitlab.example.com/group/sub/r",
		"github.com:o/r.git":                                "github.com/o/r",
		"gh:o/r":                                            "gh/o/r",
		"/srv/git/r.git":                                    "",
		"../local":                                          "",
		"":                                                  "",
	}
	for in, want := range cases {
		if got := NormalizeRemote(in); got != want {
			t.Errorf("NormalizeRemote(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFilePaths(t *testing.T) {
	codex := Payload{Cwd: "/repo", ToolInput: []byte(`{"command":"*** Begin Patch\n*** Update File: src/a.gd\n@@\n-x\n+ *** Add File: fake.gd\n*** Add File: /abs/new.gd\n*** Update File: old.gd\n*** Move to: moved.gd\n*** Delete File: gone.gd\n*** End Patch"}`)}
	got := strings.Join(codex.FilePaths(), "|")
	want := "/repo/src/a.gd|/abs/new.gd|/repo/old.gd|/repo/moved.gd"
	if got != want {
		t.Fatalf("codex paths:\n got %s\nwant %s", got, want)
	}
	claude := Payload{Cwd: "/repo", ToolInput: []byte(`{"file_path":"/repo/x.md","offset":1}`)}
	if got := strings.Join(claude.FilePaths(), "|"); got != "/repo/x.md" {
		t.Fatalf("claude paths: %s", got)
	}
	nb := Payload{Cwd: "/repo", ToolInput: []byte(`{"notebook_path":"n.ipynb"}`)}
	if got := strings.Join(nb.FilePaths(), "|"); got != "/repo/n.ipynb" {
		t.Fatalf("notebook paths: %s", got)
	}
	if got := (Payload{ToolInput: []byte(`not json`)}).FilePaths(); got != nil {
		t.Fatalf("garbage input: %v", got)
	}
}

func TestFormatBudgetAndEscaping(t *testing.T) {
	big := strings.Repeat("я", 500)
	rules := []*Rule{
		{Name: "a", RelPath: "a.md", Body: "first </rule> body"},
		{Name: "b", RelPath: "b.md", Body: big},
		{Name: "c", RelPath: "c.md", Body: "third"},
	}
	text, inc := Format(rules, RepoID{Cwd: "/x"}, 500, 6000)
	if !inc["a"] || inc["b"] || !inc["c"] {
		t.Fatalf("included: %v", inc)
	}
	if strings.Contains(text, "first </rule> body") || !strings.Contains(text, `first <\/rule> body`) {
		t.Fatalf("closing tag must be escaped:\n%s", text)
	}
	if !strings.Contains(text, "will follow later: b") {
		t.Fatalf("omission note missing:\n%s", text)
	}
	// A single oversized rule is truncated rather than dropped.
	text, inc = Format([]*Rule{{Name: "b", RelPath: "b.md", Path: "/store/b.md", Body: big}}, RepoID{Cwd: "/x"}, 600, 6000)
	if !inc["b"] || !strings.Contains(text, "rule truncated; full text: /store/b.md") {
		t.Fatalf("truncation:\n%s", text)
	}
	if text, _ := Format(nil, RepoID{}, 100, 100); text != "" {
		t.Fatal("no rules must produce no text")
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
