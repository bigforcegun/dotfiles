package engine

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/bmatcuk/doublestar/v4"
)

// RepoID identifies the repository a session runs in. All worktrees of one
// repository share CommonDir and MainRoot.
type RepoID struct {
	Cwd       string `json:"cwd"`
	IsRepo    bool   `json:"is_repo"`
	Toplevel  string `json:"toplevel,omitempty"`   // current worktree root
	CommonDir string `json:"common_dir,omitempty"` // shared .git dir
	MainRoot  string `json:"main_root,omitempty"`  // main checkout (parent of common dir)
	Remote    string `json:"remote,omitempty"`     // normalized origin: host/owner/repo
}

// Root is the directory file globs are relative to.
func (r RepoID) Root() string {
	if r.Toplevel != "" {
		return r.Toplevel
	}
	return r.Cwd
}

// Label is a short human-readable name for output.
func (r RepoID) Label() string {
	switch {
	case r.Remote != "":
		return r.Remote
	case r.MainRoot != "":
		return r.MainRoot
	}
	return r.Cwd
}

// Identities lists every string a repo pattern may match, including
// symlink-resolved variants of paths (/tmp vs /private/tmp on macOS).
func (r RepoID) Identities() []string {
	var out []string
	add := func(s string) {
		if s == "" {
			return
		}
		for _, v := range []string{s, realPath(s)} {
			if v == "" {
				continue
			}
			dup := false
			for _, o := range out {
				if o == v {
					dup = true
					break
				}
			}
			if !dup {
				out = append(out, v)
			}
		}
	}
	add(r.Remote)
	if r.IsRepo {
		add(r.CommonDir)
		add(r.MainRoot)
		add(r.Toplevel)
	}
	return out
}

// MatchesAny reports whether any pattern matches any identity of the repo.
func (r RepoID) MatchesAny(patterns []string) (bool, string) {
	ids := r.Identities()
	for _, p := range patterns {
		pat := expandHome(strings.TrimSpace(p))
		if pat == "" {
			continue
		}
		pat = strings.TrimSuffix(pat, "/")
		for _, id := range ids {
			if ok, _ := doublestar.Match(pat, id); ok {
				return true, p
			}
		}
	}
	return false, ""
}

// IdentifyRepo inspects cwd with git. Outside a repository only Cwd is set.
func IdentifyRepo(cwd string) RepoID {
	id := RepoID{Cwd: cwd}
	if cwd == "" {
		return id
	}
	out, err := git(cwd, "rev-parse", "--path-format=absolute", "--git-common-dir", "--show-toplevel")
	if err != nil {
		return id
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) < 1 || lines[0] == "" {
		return id
	}
	id.IsRepo = true
	id.CommonDir = filepath.Clean(lines[0])
	if len(lines) >= 2 {
		id.Toplevel = filepath.Clean(lines[1])
	}
	if filepath.Base(id.CommonDir) == ".git" {
		id.MainRoot = filepath.Dir(id.CommonDir)
	} else {
		id.MainRoot = id.CommonDir // bare repo
	}
	if remote, err := git(cwd, "config", "--get", "remote.origin.url"); err == nil {
		id.Remote = NormalizeRemote(strings.TrimSpace(remote))
	}
	return id
}

// NormalizeRemote turns any git remote URL form into host/owner/repo.
func NormalizeRemote(u string) string {
	u = strings.TrimSpace(u)
	if u == "" {
		return ""
	}
	switch {
	case strings.Contains(u, "://"):
		u = u[strings.Index(u, "://")+3:]
	case strings.HasPrefix(u, "/"), strings.HasPrefix(u, "."), strings.HasPrefix(u, "~"):
		return "" // local path remote: no stable network identity
	default:
		// scp-like: [user@]host:owner/repo
		colon := strings.Index(u, ":")
		slash := strings.Index(u, "/")
		if colon < 0 || (slash >= 0 && slash < colon) {
			return ""
		}
		u = u[:colon] + "/" + strings.TrimPrefix(u[colon+1:], "/")
	}
	if at := strings.Index(u, "@"); at >= 0 {
		if slash := strings.Index(u, "/"); slash < 0 || at < slash {
			u = u[at+1:]
		}
	}
	host, path, _ := strings.Cut(u, "/")
	if h, _, ok := strings.Cut(host, ":"); ok {
		host = h // drop port
	}
	path = strings.TrimSuffix(strings.TrimSuffix(path, "/"), ".git")
	if host == "" || path == "" {
		return ""
	}
	return strings.ToLower(host) + "/" + path
}

func git(dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	b, err := cmd.Output()
	return string(b), err
}

func realPath(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return ""
}

func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimPrefix(p, "~"))
		}
	}
	return p
}
