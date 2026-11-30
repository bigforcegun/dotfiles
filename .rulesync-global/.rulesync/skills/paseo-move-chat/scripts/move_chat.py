#!/usr/bin/env python3
"""Move a Paseo agent into another workspace. Idempotent.

usage: move_chat.py <agent-id-prefix> <workspace-id|name> [--apply] [--force]
                    [--host <daemon-host>] [--help]

--host targets a non-default daemon. It only mutates; agent, workspace and
transcript state are still read locally, so it requires PASEO_HOME to point at
that daemon's state (this is how the eval stand drives a sandbox daemon).

REHOME (same cwd):  archiveAgent + importAgent(workspaceId) -> same agent id.
CLONE  (diff cwd):  cwd cannot change; copy the session under a new id with the
                    target cwd and import that. Original kept.
                    claude: rewrite the transcript under a deterministic sessionId.
                    codex:  `codex app-server` thread/fork with a cwd override
                            (no turn, no tokens).

Honours PASEO_HOME, CLAUDE_CONFIG_DIR and CODEX_HOME, so it can be pointed at a sandbox.
"""
import glob, json, os, queue, re, shutil, struct, subprocess, sys, tempfile, threading, time
import unicodedata, uuid

PASEO_HOME = os.environ.get("PASEO_HOME") or os.path.expanduser("~/.paseo")
PASEO_AGENTS = os.path.join(PASEO_HOME, "agents")
CLAUDE_CFG = os.environ.get("CLAUDE_CONFIG_DIR") or os.path.expanduser("~/.claude")
CLAUDE_PROJ = os.path.join(CLAUDE_CFG, "projects")
CODEX_HOME = os.environ.get("CODEX_HOME") or os.path.expanduser("~/.codex")
# thread/fork's threadSource lands in the fork's session_meta.thread_source: it marks the
# forks this script made, so a rerun finds its own fork instead of forking again.
# (Not originator: a fork inherits that from its parent, whatever clientInfo says.)
CODEX_MARK = "paseo_move_chat"
_BAK = None
TESTED = ("0.7", "0.8", "0.9", "0.18")
HOST = None
PROJECT_DIR_LENGTH_CAP = 200


def bak():
    """0700 dir with an unguessable name, created only when we are about to mutate.
    A fixed /tmp path is a symlink-swap invitation."""
    global _BAK
    if _BAK is None:
        _BAK = tempfile.mkdtemp(prefix="paseo-move-")
    return _BAK


def die(msg, code=1):
    print(f"FAIL: {msg}", file=sys.stderr)
    sys.exit(code)


_RUNTIME = None
CLI_CLIENT = os.path.join("@getpaseo", "cli", "dist", "utils", "client.js")
# >= 0.18.2 the CLI is an esbuild bundle without utils/client.js; the adapter rebuilds
# connectToDaemon from the public @getpaseo/client + @getpaseo/server/daemon-files.
ADAPTER = os.path.join(os.path.dirname(os.path.abspath(__file__)), "paseo_client.mjs")


def _client_in(node_modules, exists=os.path.exists):
    """(client.js, extra env) for a node_modules holding @getpaseo/*: the CLI's own
    module where it still exists (<= 0.18.1), else the adapter pointed at it.
    `exists` must see inside app.asar for Desktop — Python's os.path cannot."""
    old = os.path.join(node_modules, CLI_CLIENT)
    if exists(old):
        return old, {}
    if exists(os.path.join(node_modules, "@getpaseo", "client", "package.json")):
        return ADAPTER, {"PASEO_MOVE_NODE_MODULES": node_modules}
    return None, {}


def _electron_exists(exe):
    """os.path.exists as seen by Electron, which reads app.asar transparently."""
    def exists(path):
        r = subprocess.run([exe, "-e", "process.exit(require('fs').existsSync(process.argv[1]) ? 0 : 1)",
                            path], capture_output=True, env={**os.environ, "ELECTRON_RUN_AS_NODE": "1"})
        return r.returncode == 0
    return exists


def _npm_client(start):
    """Walk up from a `paseo` executable to its @getpaseo/cli root."""
    d = os.path.dirname(os.path.realpath(start))
    for _ in range(4):
        pkg = os.path.join(d, "package.json")
        if os.path.exists(pkg):
            try:
                name = json.load(open(pkg)).get("name")
            except Exception:
                name = None
            if name == "@getpaseo/cli":
                # <d>/node_modules for nested deps, else the hoisted parent of @getpaseo/
                for nm in (os.path.join(d, "node_modules"), os.path.dirname(os.path.dirname(d))):
                    cand, env = _client_in(nm)
                    if cand:
                        return cand, env
                return None
        d = os.path.dirname(d)
    return None


def _desktop_exe(resources):
    """The Electron binary the Desktop launcher (Resources/bin/paseo) itself execs.
    macOS must go through the Helper: the main APPL executable drags in app UI
    lifecycle. Mirrors the launcher's own lookup order."""
    helper = os.path.join(resources, "..", "Frameworks", "Paseo Helper.app",
                          "Contents", "MacOS", "Paseo Helper")
    for exe in (helper, os.path.join(resources, "..", "Paseo.bin"),
                os.path.join(resources, "..", "Paseo")):
        if os.access(exe, os.X_OK):
            return os.path.normpath(exe)
    return None


def _desktop_runtime(start):
    """A Desktop install has no node and no npm package: its CLI runs inside the
    app's Electron with ELECTRON_RUN_AS_NODE=1, which reads app.asar transparently.
    Same trick, same binary, so the client is imported in place — no extraction."""
    resources = os.path.dirname(os.path.dirname(os.path.realpath(start)))
    if not os.path.isfile(os.path.join(resources, "app.asar")):
        return None
    exe = _desktop_exe(resources)
    if not exe:
        return None
    client, env = _client_in(os.path.join(resources, "app.asar", "node_modules"),
                             _electron_exists(exe))
    if not client:
        return None
    return ([exe], {"ELECTRON_RUN_AS_NODE": "1", "PASEO_NODE_ENV": "production", **env},
            client)


def path_bins():
    """Every `paseo` on PATH, in PATH order, then the default Desktop location."""
    out = []
    for p in os.environ.get("PATH", "").split(os.pathsep):
        f = os.path.join(p, "paseo")
        if p and os.path.isfile(f) and f not in out:
            out.append(f)
    app = "/Applications/Paseo.app/Contents/Resources/bin/paseo"
    if os.path.isfile(app) and app not in out:
        out.append(app)
    return out


def js_runtime():
    """(argv, env, client.js) to run the shipped daemon client with. Desktop build
    first-class: its own Electron is the JS runtime and app.asar holds the client.
    An npm @getpaseo/cli on PATH works too, with system node. PASEO_CLIENT_JS
    overrides the client (the eval stand injects failure shims through it) and
    keeps whatever runtime was found, so a shim importing an asar path still loads."""
    global _RUNTIME
    if _RUNTIME:
        return _RUNTIME
    tried, found = [], None
    for b in path_bins():
        tried.append(b)
        found = _desktop_runtime(b)
        if not found:
            cand = _npm_client(b)
            if cand and shutil.which("node"):
                found = (["node"], cand[1], cand[0])
        if found:
            break
    override = os.environ.get("PASEO_CLIENT_JS")
    if override:
        if not os.path.exists(override):
            die(f"PASEO_CLIENT_JS={override} does not exist")
        found = (found[0], found[1], override) if found else (["node"], {}, override)
    if not found:
        die("no runtime for the Paseo daemon client. Tried:\n  " + "\n  ".join(tried) +
            "\n  Expected a Paseo Desktop install (Resources/bin/paseo next to app.asar)\n"
            "  or an npm @getpaseo/cli with node on PATH.")
    _RUNTIME = found
    return found


def run_js(src, env=None):
    argv, rt_env, _ = js_runtime()
    return subprocess.run([*argv, "--input-type=module", "-e", src], capture_output=True,
                          text=True, env={**os.environ, **rt_env, **(env or {})})


def client_js():
    return js_runtime()[2]


def paseo(*argv):
    cmd = ["paseo", *argv] + (["--host", HOST] if HOST else [])
    return subprocess.run(cmd, capture_output=True, text=True)


def paseo_version():
    """The DAEMON's version, not the CLI's. They differ routinely — a Desktop-managed
    0.8.0 daemon next to a brew 0.7.0 CLI is the normal setup — and the gate is about
    the process we are about to mutate. `paseo --version` reports the CLI and ignores
    --host entirely, so it cannot answer this. `daemon status` is local-only and takes
    --home, which is exactly why --host demands a matching PASEO_HOME."""
    home = os.environ.get("PASEO_HOME") or os.path.expanduser("~/.paseo")
    r = subprocess.run(["paseo", "daemon", "status", "--json", "--home", home],
                       capture_output=True, text=True)
    try:
        v = json.loads(r.stdout).get("daemonVersion")
        if v:
            return v
    except Exception:
        pass
    r = subprocess.run(["paseo", "--version"], capture_output=True, text=True)
    lines = (r.stdout or r.stderr or "").strip().splitlines()
    return f"{lines[0]}?cli" if r.returncode == 0 and lines else "?"


_RP_CACHE = {}


def rp(p):
    """Canonicalise the way the daemon does. `claudeProjectDirSync` uses
    fs.realpathSync.native, which also corrects path CASE on darwin;
    os.path.realpath does not. A workspace cwd stored with the wrong case would
    otherwise put the clone in a directory the daemon never reads — and the final
    check, computed from the same wrong path, would still report verified."""
    # NOT os.path.realpath first: canonicalizeSync's catch returns the RAW input,
    # so for a cwd that no longer exists (deleted worktree, stale record) a POSIX
    # pre-resolve would hand encode() a different string than the daemon uses.
    p = os.path.expanduser(p)
    if p in _RP_CACHE:
        return _RP_CACHE[p]
    r = run_js("import{realpathSync} from 'node:fs';"
               "process.stdout.write(realpathSync.native(process.env.PASEO_MOVE_RP))",
               {"PASEO_MOVE_RP": p})
    _RP_CACHE[p] = r.stdout if r.returncode == 0 and r.stdout else p
    return _RP_CACHE[p]


def _hash_suffix(s):
    """Port of the SDK's djb2-ish hash: ((h << 5) - h + utf16unit) | 0, abs, base36."""
    h = 0
    units = struct.unpack(f"<{len(s.encode('utf-16-le')) // 2}H", s.encode("utf-16-le"))
    for cu in units:
        h = (h * 31 + cu) & 0xFFFFFFFF
        if h >= 0x80000000:                      # emulate `| 0` (signed 32-bit)
            h -= 0x100000000
    h = abs(h)
    if h == 0:
        return "0"
    digits = "0123456789abcdefghijklmnopqrstuvwxyz"
    out = ""
    while h:
        h, rem = divmod(h, 36)
        out = digits[rem] + out
    return out


def claude_slug(path):
    """Verbatim port of claudeProjectDirSync's encode() — see the daemon's
    providers/claude/project-dir.js. The 200-char cap and its hash suffix matter:
    deep worktree paths land in a different directory than the naive rule gives."""
    canonical = unicodedata.normalize("NFC", path) if sys.platform == "darwin" else path
    # JS strings are UTF-16: a non-BMP char is TWO units and becomes TWO dashes,
    # and both .length and .slice() count units. Operate on units, not code points.
    units = struct.unpack(f"<{len(canonical.encode('utf-16-le')) // 2}H",
                          canonical.encode("utf-16-le"))
    replaced = "".join(chr(cu) if chr(cu).isascii() and chr(cu).isalnum() else "-"
                       for cu in units)
    if len(replaced) <= PROJECT_DIR_LENGTH_CAP:
        return replaced
    return f"{replaced[:PROJECT_DIR_LENGTH_CAP]}-{_hash_suffix(canonical)}"


def project_dir(cwd):
    return f"{CLAUDE_PROJ}/{claude_slug(cwd)}"


def connect_opts():
    """0.9 takes a DaemonTarget; 0.7/0.8 took a flat {host}. Send both shapes — each
    version ignores the other's key. Without `target`, 0.9 dies in its own error
    builder with "Cannot read properties of undefined (reading 'kind')"."""
    if HOST:
        return {"host": HOST, "target": {"kind": "endpoint", "host": HOST}}
    return {"target": {"kind": "instance", "home": PASEO_HOME}}


def node(call):
    """Only channel for mutations: the shipped daemon client. Never touch state files."""
    src = (
        "import { pathToFileURL } from 'node:url';\n"
        "import(pathToFileURL(process.env.PASEO_MOVE_CLIENT).href).then(async (m) => {\n"
        f"  const client = await m.connectToDaemon({json.dumps(connect_opts())});\n"
        f"  try {{ const r = await ({call}); console.log(JSON.stringify(r ?? {{}})); }}\n"
        "  finally { await client.close(); }\n"
        "}).catch(e => { console.error('ERR:' + e.message); process.exit(1); });"
    )
    r = run_js(src, {"PASEO_MOVE_CLIENT": client_js()})
    if r.returncode:
        raise RuntimeError(r.stderr.strip())
    try:
        return json.loads(r.stdout.strip() or "{}")
    except ValueError as e:
        # exit 0 but unreadable stdout (a dependency logging through console.log).
        # Must be a RuntimeError or it flies past the rollback handlers — and REHOME
        # has already archived the agent by then.
        raise RuntimeError(f"unreadable client output ({e}): {r.stdout.strip()[:200]}")


def load_agent(prefix):
    hits = glob.glob(f"{PASEO_AGENTS}/*/{prefix}*.json")
    if len(hits) != 1:
        die(f"agent {prefix!r}: {len(hits)} matches")
    return hits[0], json.load(open(hits[0]))


def agent_by_session(sid):
    for f in glob.glob(f"{PASEO_AGENTS}/*/*.json"):
        try:
            d = json.load(open(f))
        except Exception:
            continue
        if (d.get("persistence") or {}).get("sessionId") == sid and not d.get("archivedAt"):
            return d
    return None


def wait_until_gone(sid, tries=12):
    """True once no live agent holds `sid`. Same asynchronous-state grace as
    wait_for_session, asked the other way round."""
    for _ in range(tries):
        if not agent_by_session(sid):
            return True
        time.sleep(0.25)
    return False


def wait_for_session(sid, tries=12):
    """A client-side error does not prove the import did not land: the daemon writes
    agent state asynchronously, so give it the same grace the final check gets.
    Returns the live (non-archived) agent holding `sid`, or None."""
    for _ in range(tries):
        a = agent_by_session(sid)
        if a:
            return a
        time.sleep(0.25)
    return None


def load_workspace(ref):
    r = paseo("workspace", "ls", "--json")
    if r.returncode or not r.stdout.strip():
        die(f"`paseo workspace ls --json` failed: {(r.stderr or '').strip()[:200]}")
    ws = json.loads(r.stdout)
    low = ref.lower()
    tok = re.compile(rf"(?<!\w){re.escape(low)}(?!\w)")   # "GE" must not match "chanGEs"
    hits = ([w for w in ws if w["workspaceId"] == ref]
            or [w for w in ws if (w.get("name") or "").lower() == low]
            or [w for w in ws if tok.search((w.get("name") or "").lower())]
            or [w for w in ws if low in (w.get("name") or "").lower()])
    if len(hits) != 1:
        die(f"workspace {ref!r}: {len(hits)} matches" +
            ("\n  " + "\n  ".join(f'{w["workspaceId"]}  {w.get("name")}' for w in hits)
             if hits else ""))
    return hits[0]


def newest_transcript(sid):
    # copies of one session can sit in several project dirs; take the longest/freshest
    c = sorted(glob.glob(f"{CLAUDE_PROJ}/*/{sid}.jsonl"),
               key=lambda f: (sum(1 for _ in open(f, errors="replace")), os.path.getmtime(f)))
    if not c:
        die(f"no transcript for session {sid}")
    return c[-1]


class CodexAppServer:
    """JSON-RPC over stdio to `codex app-server` — the binary the daemon's codex provider
    runs, reading the same CODEX_HOME. thread/fork copies the history under a new thread
    id with a new cwd and writes the rollout at once: no turn, no model call. Codex keeps
    threads in sqlite next to the rollouts, so copying files by hand is not an option."""

    def __init__(self, cwd, timeout=30):
        exe = shutil.which("codex")
        if not exe:
            raise RuntimeError("`codex` is not on PATH")
        self.timeout, self.n = timeout, 0
        self.p = subprocess.Popen([exe, "app-server"], stdin=subprocess.PIPE,
                                  stdout=subprocess.PIPE, stderr=subprocess.DEVNULL,
                                  text=True, cwd=cwd)
        # a reader thread, not select(): a text pipe buffers several lines at once and
        # select() cannot see the ones already buffered
        self.q = queue.Queue()
        threading.Thread(target=self._pump, daemon=True).start()
        try:
            self.call("initialize", {"clientInfo": {"name": CODEX_MARK, "version": "1"}})
            self._send({"method": "initialized"})
        except Exception:
            self.close()
            raise

    def _pump(self):
        for line in self.p.stdout:
            self.q.put(line)
        self.q.put(None)

    def _send(self, msg):
        self.p.stdin.write(json.dumps(msg) + "\n")
        self.p.stdin.flush()

    def call(self, method, params):
        self.n += 1
        rid = self.n
        self._send({"id": rid, "method": method, "params": params})
        deadline = time.time() + self.timeout
        while True:
            try:
                line = self.q.get(timeout=max(0.1, deadline - time.time()))
            except queue.Empty:
                raise RuntimeError(f"codex app-server: {method} timed out")
            if line is None:
                raise RuntimeError(f"codex app-server exited during {method}")
            try:
                msg = json.loads(line)
            except ValueError:
                continue
            if msg.get("id") == rid and "method" not in msg:
                if msg.get("error"):
                    err = msg["error"]
                    raise RuntimeError(f"codex {method}: {err.get('message', err)}")
                return msg.get("result") or {}
            if time.time() > deadline:
                raise RuntimeError(f"codex app-server: {method} timed out")

    def close(self):
        try:
            self.p.stdin.close()
            self.p.wait(timeout=5)
        except Exception:
            self.p.kill()

    def __enter__(self):
        return self

    def __exit__(self, *exc):
        self.close()


def codex_forks(sid, dst_cwd):
    """Thread ids this script already forked from `sid` into `dst_cwd`, newest first.
    Codex fork ids are random, so idempotency comes from the rollout's session_meta:
    forked_from_id + our thread_source + cwd. Read-only; first line of each rollout."""
    out = []
    for f in glob.glob(f"{CODEX_HOME}/sessions/**/rollout-*.jsonl", recursive=True):
        try:
            with open(f, errors="replace") as fh:
                meta = json.loads(fh.readline())
        except (OSError, ValueError):
            continue
        p = meta.get("payload") or {}
        if (meta.get("type") == "session_meta" and p.get("forked_from_id") == sid
                and p.get("thread_source") == CODEX_MARK and p.get("id") and p.get("cwd")
                and rp(p["cwd"]) == dst_cwd):
            out.append((os.path.getmtime(f), p["id"]))
    return [i for _, i in sorted(out, reverse=True)]


# model before thinking: the thinking options a model accepts depend on the model
SETTINGS = (("model", "setAgentModel"), ("thinkingOptionId", "setAgentThinkingOption"),
            ("modeId", "setAgentMode"))


def carry_settings(orig, new_id):
    """A CLONE is a fresh import and starts on provider defaults; REHOME keeps them
    because it unarchives the same record. Re-apply what the original ran with.
    Best effort: the clone already exists, so a refused setter is a warning."""
    want = orig.get("config") or {}
    hits = glob.glob(f"{PASEO_AGENTS}/*/{new_id}.json")
    have = (json.load(open(hits[0])).get("config") or {}) if hits else {}
    applied, failed = {}, {}
    for key, setter in SETTINGS:
        v = want.get(key)
        if not v or have.get(key) == v:
            continue
        try:
            node(f"client.{setter}({json.dumps(new_id)}, {json.dumps(v)})")
            applied[key] = v
        except RuntimeError as e:
            failed[key] = f"{v}: {e}"
    return applied, failed


def main():
    global HOST
    argv = sys.argv[1:]
    if "-h" in argv or "--help" in argv:
        print(__doc__)
        return
    if "--host" in argv:
        i = argv.index("--host")
        if i + 1 >= len(argv):
            die("--host needs a value", 2)
        HOST = argv[i + 1]
        del argv[i:i + 2]
        stale = [n for n, d in (("PASEO_HOME", "~/.paseo"),
                                ("CLAUDE_CONFIG_DIR", "~/.claude"))
                 if rp(os.environ.get(n) or d) == rp(d)]
        if stale:
            die(f"--host sends the mutations to another daemon, but "
                f"{' and '.join(stale)}\n"
                f"  still {'point' if len(stale) > 1 else 'points'} at THIS machine, so the agent record, the workspace list and\n"
                "  the transcript would be read from local state. A prefix that matches\n"
                "  here may name a different agent there. Point both at that daemon's\n"
                "  state first — the defaults do not count — or drop --host.", 2)
    apply = "--apply" in argv
    force = "--force" in argv
    rest = [x for x in argv if x not in ("--apply", "--force")]
    unknown = [x for x in rest if x.startswith("-")]
    if unknown:
        die(f"unknown option(s): {' '.join(unknown)}", 2)
    if len(rest) != 2:
        die(__doc__, 2)
    agent_ref, ws_ref = rest

    state_path, a = load_agent(agent_ref)
    ws = load_workspace(ws_ref)
    provider = a["provider"]
    sid = (a.get("persistence") or {}).get("sessionId")   # NOT runtimeInfo.sessionId
    if not sid:
        die("persistence.sessionId missing")
    src_cwd, dst_cwd = rp(a["cwd"]), rp(ws["cwd"])
    labels = a.get("labels") or {}

    if (a.get("workspaceId") == ws["workspaceId"] and src_cwd == dst_cwd
            and not a.get("archivedAt")):
        print(f"nothing to do: {a['id']} already in {ws['name']}")
        return

    mode = "REHOME" if src_cwd == dst_cwd else "CLONE"
    if mode == "CLONE" and provider not in ("claude", "codex"):
        die(f"CLONE supports claude and codex only (provider={provider}). "
            "opencode: move-session first, then rerun.")
    if mode == "CLONE" and provider == "codex" and HOST and rp(CODEX_HOME) == rp("~/.codex"):
        die("--host with a codex CLONE needs CODEX_HOME pointed at that daemon's codex "
            "state too, or the fork lands in THIS machine's ~/.codex.", 2)
    status = a.get("lastStatus")
    if status not in (None, "idle", "archived") and not force:
        die(f"agent is {status}; archiving a live agent is untested. "
            "Stop it first, or pass --force.")

    client = client_js()          # preflight: fail here, not half-way through
    try:                          # a dry-run that never connects proves nothing
        node("Promise.resolve({})")
    except RuntimeError as e:
        die(f"cannot drive the daemon through {client}: {e}")
    if mode == "CLONE" and provider == "codex":
        try:                      # same reasoning: prove the fork channel before --apply
            CodexAppServer(dst_cwd).close()
        except (OSError, RuntimeError) as e:
            die(f"cannot start `codex app-server` for the fork: {e}")
    ver = paseo_version()
    if not ver.startswith(TESTED):
        print(f"warn: daemon {ver} is outside the tested range {TESTED}; "
              "re-check the two cwd gates and ImportAgentInput before --apply",
              file=sys.stderr)
    print(f"daemon {ver}  client={client}\nmode={mode} agent={a['id']} provider={provider}\n"
          f"  from {a.get('workspaceId')} {src_cwd}\n"
          f"  to   {ws['workspaceId']} ({ws['name']}) {dst_cwd}")
    if not apply:
        print("dry-run; pass --apply")
        return

    B = bak()
    shutil.copy2(state_path, f"{B}/{a['id']}.json.bak")
    # re-import rewrites labels from the request; echo them back or every label is
    # wiped, including paseo.parent-agent-id (the subagent loses its parent silently)
    lbl = {"labels": labels} if labels else {}

    if mode == "REHOME":
        orig_ws, orig_cwd = a.get("workspaceId"), a["cwd"]
        if not a.get("archivedAt"):
            try:
                node(f"client.archiveAgent({json.dumps(a['id'])})")   # irreversible half
            except RuntimeError as e:
                # The archive may have landed and only the client leg (close, stdout)
                # failed. Letting this propagate would skip the import AND its rollback,
                # leaving the agent archived and invisible — the one outcome this whole
                # script exists to avoid.
                if not wait_until_gone(sid):
                    die(f"archive failed ({e}); agent untouched, nothing to undo. "
                        f"Backup: {B}")
                print(f"archive reported an error ({e}) but the agent did leave the "
                      "active set, so it landed; continuing to the import",
                      file=sys.stderr)
        try:
            r = node("client.importAgent(%s)" % json.dumps(
                {"provider": provider, "sessionId": sid,
                 "cwd": a["cwd"], "workspaceId": ws["workspaceId"], **lbl}))
        except RuntimeError as e:
            landed = wait_for_session(sid)
            if landed:
                die(f"the client reported an error ({e}) but agent {landed['id']} is live "
                    f"in {landed.get('workspaceId')} — the import landed. Nothing rolled "
                    f"back; check `paseo agent ls`. Backup: {B}")
            print(f"import failed ({e}); restoring original placement", file=sys.stderr)
            try:
                node("client.importAgent(%s)" % json.dumps(
                    {"provider": provider, "sessionId": sid,
                     "cwd": orig_cwd, "workspaceId": orig_ws, **lbl}))
            except RuntimeError as e2:
                die(f"ROLLBACK ALSO FAILED: {e2}\n"
                    f"  Agent {a['id']} is archived and invisible in the UI.\n"
                    f"  Recover by re-running against its original workspace:\n"
                    f"    {sys.argv[0]} {a['id'][:8]} {orig_ws} --apply\n"
                    f"  State backup: {B}")
            die("rolled back, agent left where it was")
    elif provider == "codex":
        forks = codex_forks(sid, dst_cwd)
        new_sid, made = None, False
        for tid in forks:
            done = agent_by_session(tid)
            if not done:
                continue
            if done.get("workspaceId") == ws["workspaceId"]:
                print(f"clone already imported: {done['id']} ws={done.get('workspaceId')}")
                return
            die(f"clone {done['id']} already exists but sits in {done.get('workspaceId')}, "
                "not the requested target. Move or archive that one first.")
        if forks:
            new_sid = forks[0]        # a fork from a run whose import never landed
            print(f"fork: reusing {new_sid}")
        else:
            try:
                with CodexAppServer(dst_cwd) as cx:
                    t = cx.call("thread/fork", {"threadId": sid, "cwd": dst_cwd,
                                                "excludeTurns": True,
                                                "threadSource": CODEX_MARK})["thread"]
            except (OSError, RuntimeError, KeyError) as e:
                die(f"codex fork failed ({e}); nothing imported, original untouched")
            new_sid, made = t["id"], True
            if rp(t.get("cwd") or "") != dst_cwd:
                die(f"codex fork {new_sid} recorded cwd {t.get('cwd')!r}, not {dst_cwd}; "
                    f"not importing it. Rollout: {t.get('path')}")
            print(f"fork: {sid} -> {new_sid}  {t.get('path')}")
        try:
            r = node("client.importAgent(%s)" % json.dumps(
                {"provider": "codex", "sessionId": new_sid,
                 "cwd": dst_cwd, "workspaceId": ws["workspaceId"], **lbl}))
        except RuntimeError as e:
            landed = wait_for_session(new_sid)
            if landed:
                die(f"the client reported an error ({e}) but agent {landed['id']} now holds "
                    f"the forked thread in {landed.get('workspaceId')} — the import landed. "
                    f"Nothing rolled back; check `paseo agent ls`. Backup: {B}")
            gone = "fork kept, a rerun reuses it"
            if made:
                try:
                    with CodexAppServer(dst_cwd) as cx:
                        cx.call("thread/delete", {"threadId": new_sid})
                    gone = "fork deleted"
                except (OSError, RuntimeError) as e2:
                    gone = f"could not delete fork {new_sid} ({e2}); a rerun reuses it"
            die(f"clone import failed ({e}); rolled back ({gone}). Original untouched.")
    else:
        new_sid = str(uuid.uuid5(uuid.NAMESPACE_URL,
                                 f"paseo-move:{sid}:{ws['workspaceId']}"))
        done = agent_by_session(new_sid)
        if done:
            if (done.get("workspaceId") == ws["workspaceId"]
                    and rp(done["cwd"]) == dst_cwd):
                print(f"clone already imported: {done['id']} ws={done.get('workspaceId')}")
                return
            die(f"clone {done['id']} already exists but sits in "
                f"{done.get('workspaceId')} {done.get('cwd')}, not the requested target. "
                "Move or archive that one first.")
        dst_dir = project_dir(dst_cwd)
        dst_file = f"{dst_dir}/{new_sid}.jsonl"
        made_dir = not os.path.isdir(dst_dir)
        os.makedirs(dst_dir, exist_ok=True)
        wrote_clone = not os.path.exists(dst_file)

        if wrote_clone:
            # read from the backup copy: the source may itself live in dst_dir and
            # is evicted below, so resolving it afterwards could pick a shorter copy
            shutil.copy2(newest_transcript(sid), f"{B}/{sid}.jsonl.bak")
            src_file = f"{B}/{sid}.jsonl.bak"
            branch = subprocess.run(
                ["git", "-C", dst_cwd, "rev-parse", "--abbrev-ref", "HEAD"],
                capture_output=True, text=True).stdout.strip()
            n = 0
            with open(dst_file + ".tmp", "w") as out:
                for ln in open(src_file, errors="replace"):
                    if not ln.strip():
                        continue
                    d = json.loads(ln)
                    # structural top-level fields only; message text is history
                    if d.get("sessionId"):
                        d["sessionId"] = new_sid
                    if d.get("cwd") and rp(d["cwd"]) == src_cwd:
                        d["cwd"] = dst_cwd
                    if branch and d.get("gitBranch"):
                        d["gitBranch"] = branch
                    out.write(json.dumps(d, ensure_ascii=False) + "\n")
                    n += 1
            os.replace(dst_file + ".tmp", dst_file)
            print(f"clone: {n} lines -> {dst_file}")

        evicted = []
        for stale in glob.glob(f"{dst_dir}/{sid}.jsonl"):   # one session in two dirs
            shutil.move(stale, f"{B}/stale-{sid}.jsonl.bak")
            evicted.append(stale)

        try:
            r = node("client.importAgent(%s)" % json.dumps(
                {"provider": "claude", "sessionId": new_sid,
                 "cwd": dst_cwd, "workspaceId": ws["workspaceId"], **lbl}))
        except RuntimeError as e:
            landed = wait_for_session(new_sid)
            if landed:
                die(f"the client reported an error ({e}) but agent {landed['id']} now holds "
                    f"the cloned session in {landed.get('workspaceId')} — the import landed. "
                    f"Nothing rolled back; check `paseo agent ls`. Backups: {B}")
            # CLONE has no archive to undo, but it did move files: put them back so a
            # failed run leaves no orphan clone and no missing original.
            undone = []
            for stale in evicted:
                try:
                    shutil.move(f"{B}/stale-{sid}.jsonl.bak", stale)
                    undone.append(stale)
                except OSError as e2:
                    print(f"warn: could not restore {stale}: {e2}", file=sys.stderr)
            if wrote_clone:
                try:
                    os.remove(dst_file)
                    if made_dir and not os.listdir(dst_dir):
                        os.rmdir(dst_dir)          # we created it; leave no empty shell
                except OSError as e2:
                    print(f"warn: could not remove {dst_file}: {e2}", file=sys.stderr)
            die(f"clone import failed ({e}); rolled back "
                f"({len(undone)}/{len(evicted)} transcripts restored"
                f"{', clone removed' if wrote_clone else ''}). Backups: {B}")

    fresh = None
    for _ in range(12):                       # the daemon writes state asynchronously
        time.sleep(0.25)
        hits = glob.glob(f"{PASEO_AGENTS}/*/{r['id']}.json")
        if hits:
            fresh = json.load(open(hits[0]))
            if fresh.get("workspaceId") == ws["workspaceId"]:
                break
    if fresh is None:
        die(f"imported {r['id']} but no state file appeared under {PASEO_AGENTS}; "
            f"check `paseo agent ls`. Backups: {B}")
    ok = (fresh.get("workspaceId") == ws["workspaceId"] and rp(fresh["cwd"]) == dst_cwd
          and not fresh.get("archivedAt"))
    report = {"agent": fresh["id"], "title": fresh.get("title"),
              "cwd": fresh["cwd"], "workspaceId": fresh.get("workspaceId"),
              "archived": bool(fresh.get("archivedAt")),
              "labels": fresh.get("labels"),
              "verified": ok, "backups": B}
    if mode == "CLONE" and ok:
        applied, failed = carry_settings(a, fresh["id"])
        report["settings"] = applied
        if failed:
            report["settingsFailed"] = failed
            print("warn: could not carry over " + ", ".join(failed) +
                  "; set them in the UI", file=sys.stderr)
    print(json.dumps(report, ensure_ascii=False, indent=2))
    if mode == "CLONE":
        print("reminder: tell the agent its cwd changed; original kept as backup")
    sys.exit(0 if ok else 1)


main()
