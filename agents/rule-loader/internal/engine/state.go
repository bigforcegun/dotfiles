package engine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Ledger is per-session (and per-subagent) delivery state.
type Ledger struct {
	Delivered   map[string]string `json:"delivered"`    // rule name -> content hash
	Files       []string          `json:"files"`        // observed files (absolute)
	KeywordHits map[string]bool   `json:"keyword_hits"` // rules whose keywords matched a prompt
	Updated     time.Time         `json:"updated"`

	path string
}

const maxObservedFiles = 512

var unsafeChars = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// LedgerKey builds the ledger file name for a session, optionally scoped to a
// subagent so subagents get their own delivery history.
func LedgerKey(sessionID, agentID string) string {
	key := sessionID
	if key == "" {
		key = "no-session"
	}
	if agentID != "" {
		key += "__" + agentID
	}
	key = unsafeChars.ReplaceAllString(key, "_")
	if len(key) > 120 {
		key = key[:120]
	}
	return key
}

// LoadLedger reads a ledger; a missing or corrupt file yields an empty one.
func LoadLedger(stateDir, key string) *Ledger {
	l := &Ledger{path: filepath.Join(stateDir, key+".json")}
	if data, err := os.ReadFile(l.path); err == nil {
		if json.Unmarshal(data, l) != nil {
			*l = Ledger{path: l.path}
		}
	}
	l.init()
	return l
}

func (l *Ledger) init() {
	if l.Delivered == nil {
		l.Delivered = map[string]string{}
	}
	if l.KeywordHits == nil {
		l.KeywordHits = map[string]bool{}
	}
}

// Reset forgets everything delivered and observed.
func (l *Ledger) Reset() {
	p := l.path
	*l = Ledger{path: p}
	l.init()
}

// Observe records touched files, keeping the most recent ones.
func (l *Ledger) Observe(files ...string) {
	for _, f := range files {
		dup := false
		for _, o := range l.Files {
			if o == f {
				dup = true
				break
			}
		}
		if !dup {
			l.Files = append(l.Files, f)
		}
	}
	if len(l.Files) > maxObservedFiles {
		l.Files = l.Files[len(l.Files)-maxObservedFiles:]
	}
}

// Save writes atomically (temp file + rename).
func (l *Ledger) Save(now time.Time) error {
	l.Updated = now
	if err := os.MkdirAll(filepath.Dir(l.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(l.path), ".ledger-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), l.path)
}

// PruneLedgers removes ledgers not updated for maxAge.
func PruneLedgers(stateDir string, maxAge time.Duration, now time.Time) {
	entries, err := os.ReadDir(stateDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		if info, err := e.Info(); err == nil && now.Sub(info.ModTime()) > maxAge {
			os.Remove(filepath.Join(stateDir, e.Name()))
		}
	}
}
