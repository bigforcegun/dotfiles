# paseo-move-chat internals

Read this when the script fails in a way its own error message does not explain, when Paseo
has been upgraded past the tested range, or before changing `move_chat.py`. None of it is
needed for a normal move — the script already encodes every rule below.

## Why there is no move operation

`update_agent_request` carries `name` and `labels` only. Every `moveAgent` hit in the bundle
is a substring of `removeAgent`. Verified by reading the 0.7.0 install and the 0.8.0 npm
tarball. The rehome trick is the daemon's own archive/unarchive path, used sideways.

## The two cwd gates

These are why `cwd` cannot change and why the REHOME/CLONE split exists:

```js
// agent/import-sessions.js — compares against the ARCHIVED RECORD's cwd, not the jsonl
if (!createRealpathAwarePathMatcher(cwd)(archivedRecord.cwd))
  throw new Error(`Provider session cwd does not match import cwd: ${providerHandleId}`);

// session/workspace-provisioning/workspace-provisioning-service.js
if (!createRealpathAwarePathMatcher(workspace.cwd)(input.cwd)) throw ...
```

Both present and byte-identical in 0.7.0 and 0.8.0.

## What REHOME actually does

For an archived record, `importProviderSessionNow` calls
`unarchiveAgentState(storage, manager, archivedRecord.id, {workspaceId, labels})` — the same
agent id is reused, the archive flag is cleared, and title/model/thinking/fast_mode survive.
That is the whole mechanism. If `ensureAgentLoaded` then fails, the daemon calls
`rollbackArchivedImport` and re-archives, which is why a failed import leaves the chat
invisible rather than half-moved.

## Why labels must be echoed back

```js
const requestedParentAgentId = getParentAgentIdFromLabels(input.request.labels);
const labelPatch = { ...input.request.labels };
if (Object.hasOwn(archivedRecord.labels, PARENT_AGENT_ID_LABEL) ||
    Object.hasOwn(input.request.labels ?? {}, PARENT_AGENT_ID_LABEL)) {
  labelPatch[PARENT_AGENT_ID_LABEL] = requestedParentAgentId;
}
```

If the stored record has `paseo.parent-agent-id` and the request omits labels, the patch sets
that label to `undefined` — a subagent silently loses its parent link. `ImportAgentInput.labels`
is `Record<string, string>`; the client drops it entirely when empty, so passing the agent's
own labels back is always safe.

## sessionId

Take `persistence.sessionId` from `~/.paseo/agents/<cwd-slug>/<agent-id>.json`, never
`runtimeInfo.sessionId` — for codex the latter is a fresh fork rollout. Agent id always equals
the state file's basename (checked across every local agent).

## CLONE details

- New id is `uuid5(NAMESPACE_URL, "paseo-move:<old-sid>:<target-ws>")`. Deterministic on
  purpose: a rerun lands on the same file and the same agent instead of spawning a duplicate.
- (claude) Only top-level `sessionId` / `cwd` / `gitBranch` are rewritten. Paths inside `message` and
  `toolUseResult` are conversation history and stay as they were — which is why the moved
  agent must be told its cwd changed.
- Claude's project dir is **not** a naive `[^a-zA-Z0-9] -> '-'` substitution. `claude_slug()`
  is a verbatim port of the daemon's `claudeProjectDirSync` encode (`providers/claude/project-dir.js`):
  NFC normalisation on darwin, iteration over **UTF-16 code units** (a non-BMP char is two
  units and becomes two dashes), and — the part that actually bites — a 200-character cap
  after which a base36 djb2-ish hash of the canonical path is appended. Deep worktree paths
  exceed that cap, so the naive rule silently writes the clone into a directory the daemon
  never reads. Covered by the `>200-char path` eval.
- `canonicalizeSync` uses `fs.realpathSync.native`, which on darwin also corrects path
  **case**; `os.path.realpath` does not. `rp()` therefore shells out to node for the same
  answer. Skipping that is a silent-success bug: a mis-cased workspace cwd puts the clone in
  a directory the daemon never reads, and the final check — computed from the same wrong
  path — still reports `verified: true`.
- Copies of one session can exist in several project dirs. Resolve the source (longest, then
  newest) *before* evicting same-sid copies from the target dir, or the eviction may take the
  copy you were about to clone.

## Codex CLONE

Codex keeps a thread in a rollout (`$CODEX_HOME/sessions/<y>/<m>/<d>/rollout-*-<id>.jsonl`)
**and** in sqlite (`state_5.sqlite`, `thread_history_1.sqlite`, `session_index.jsonl`). A
hand-copied rollout is unknown to the databases, so the claude recipe does not transfer. Codex
forks itself instead: the script spawns `codex app-server` (stdio JSON-RPC, the binary the
daemon's codex provider also runs, same `CODEX_HOME`) and calls

```json
{"method": "thread/fork", "params": {"threadId": "<sid>", "cwd": "<dst>", "excludeTurns": true,
                                     "threadSource": "paseo_move_chat"}}
```

Verified on codex-cli 0.169.0: the fork's rollout is written immediately with the full history,
`session_meta.cwd = <dst>`, `forked_from_id = <sid>`, and **no turn runs** — zero tokens. Then
it is a fresh `importAgent` with the new thread id, like a claude CLONE. `codex exec … fork`
is not an alternative: it needs a prompt and runs a model turn.

- **Idempotency.** Fork ids are random (uuid7), so there is no deterministic id. A rerun scans
  the first line of every rollout for `forked_from_id == sid`, `thread_source ==
  "paseo_move_chat"` and `cwd == dst`. Not `originator`: a fork inherits that from its parent
  whatever `clientInfo.name` says. A marked fork no agent holds — a run whose import failed
  and whose `thread/delete` also failed — is reused, not forked again.
- **Rollback** is `thread/delete` on the fork, and only for a fork this run created.
- **`--host`** additionally needs `CODEX_HOME` pointed away from `~/.codex`, or the fork lands on
  this machine while the import goes to the other daemon.
- `runtimeInfo.sessionId` is not the thread to fork — see sessionId above.

## Settings carry-over (both CLONEs)

A CLONE is a fresh import and starts on provider defaults; REHOME does not need this because it
unarchives the same record. After a verified import the script re-applies the original's
`config.model`, `config.thinkingOptionId`, `config.modeId` through `setAgentModel` →
`setAgentThinkingOption` → `setAgentMode` (model first: valid thinking options depend on it),
skipping values that already match. A refused setter is a warning (`settingsFailed`), not a
failure — the clone already exists. `providerOptions` and features are not carried.

## Locating the daemon client

`js_runtime()` returns `(argv, env, client.js)`. The Desktop launcher
`Paseo.app/Contents/Resources/bin/paseo` (commonly symlinked into `~/.local/bin`) is a shell
script that execs the app's own Electron — `Frameworks/Paseo Helper.app/.../Paseo Helper` on
macOS, `Paseo.bin`/`Paseo` elsewhere — with `ELECTRON_RUN_AS_NODE=1`. In that mode Electron is
plain node **plus transparent `app.asar` reads**, so the client is imported in place from
`Resources/app.asar/node_modules/`: up to 0.18.1 that is `@getpaseo/cli/dist/utils/client.js`;
from 0.18.2 the CLI is a minified esbuild bundle with no such module, and
`scripts/paseo_client.mjs` rebuilds the same `connectToDaemon` from the public
`@getpaseo/client/node/lean` + `@getpaseo/server/daemon-files` (env `PASEO_MOVE_NODE_MODULES`).
Python cannot see inside `app.asar`, so which one exists is probed through Electron. No system
node, no npm package, no extraction; startup is ~50 ms. `rp()` uses the same runtime.

Lookup order: every `paseo` on `PATH`, then `/Applications/Paseo.app`. A Desktop launcher wins
outright; an npm `@getpaseo/cli` is used only with `node` on `PATH`. `PASEO_CLIENT_JS` replaces
the client but keeps the runtime found — the eval stand's failure shims import the asar path
and must run under Electron to resolve it.

## `--host`

`--host` redirects **mutations only**: the agent record, the workspace list and the transcript
are still read from the local `PASEO_HOME` / `CLAUDE_CONFIG_DIR`. An id prefix that is unique
here can name a different agent there, so the script refuses `--host` unless **both** variables
are set away from their defaults — `PASEO_HOME` alone would still send CLONE to read the
production `~/.claude` transcripts. The eval stand is the intended user: it points
`PASEO_HOME`, `CLAUDE_CONFIG_DIR` and `--host` at the same sandbox.

## The version gate reads the DAEMON

`paseo --version` reports the CLI and ignores `--host`. On this machine that is 0.7.0 while
`paseo daemon status --json` reports `daemonVersion: 0.8.0` — a Desktop-managed daemon beside
a brew CLI is the normal setup, so the two routinely disagree. The gate is about the process
being mutated, so `paseo_version()` reads `daemonVersion` from `daemon status --json --home
$PASEO_HOME`, falling back to the CLI version tagged `?cli`. `daemon status` is local-only and
takes `--home`, not `--host` — another reason `--host` insists on a matching `PASEO_HOME`.

## Upstream quirks

- **Forked claude chats are missing from the import list.** The descriptor parser does
  `if (!acc.sessionId) acc.sessionId = entry.sessionId`, and a fork carries the parent's id
  for hundreds of lines, so the fork is reported under the parent's id. Still present in
  0.8.0. Workaround: call `importAgent` with the real id taken from the filename.
- **Sessions already bound to an agent are filtered out of that list.** Not a bug — but
  combined with the above it is why a fork looks like it does not exist.

## 0.7.0 → 0.8.0

Unchanged: both cwd gates, `ImportAgentInput`, `paseo agent import` (still `--cwd`/`--label`,
still no `--workspace`), `workspace create --isolation`, the fork parser.

Changed:
- `createWorkspaceForDirectory` → `findOrCreateWorkspaceForDirectory`: an import without
  `workspaceId` no longer creates an orphan workspace, it silently reuses the **oldest active**
  workspace on that cwd. Quieter, not safer — passing `workspaceId` is still mandatory.
- `rollbackFailedImportWorkspace` now fires only if that import created the workspace.
- Import-session listing gained `query`, `scanLimit: 500`, `providerErrors`.
- Session titles: `custom-title` → `ai-title` → first prompt, instead of first match.
- New `paseo workspace setup <id>`.

## 0.8 → 0.9

Verified against the 0.9.2 Desktop bundle, by code reading and a green eval stand.

Unchanged: both cwd gates (`import-sessions.js:107`, `workspace-provisioning-service.js:44`),
the label patch, `unarchiveAgentState`/`rollbackArchivedImport`, the fresh-session import path,
the `import_agent_request` schema (`provider`, `sessionId`, `cwd`, `workspaceId`, `labels`),
`claudeProjectDirSync`, `paseo agent import` (still no `--workspace`).

Changed — both broke this skill silently:
- **`connectToDaemon` takes a `DaemonTarget`**: `{target: {kind: "instance", home}}` or
  `{target: {kind: "endpoint", host}}`. Given the old flat `{host}` it throws inside its own
  error builder: `Cannot read properties of undefined (reading 'kind')`. A dry-run never
  connected, so it passed and `--apply` failed. `connect_opts()` now sends both shapes, and the
  dry-run connects once as a preflight.
- **The daemon ignores `PASEO_LISTEN` / `PASEO_RELAY_ENABLED`**; listen address and relay live in
  `$PASEO_HOME/config.json` (`daemon.listen`, `daemon.relay.enabled`), and `daemon start` has no
  flag for them. An unseeded sandbox home goes for the production port 6767. The eval stand
  seeds `config.json` and refuses to run if the daemon reports any other listen address.

- **0.18.2 bundled the CLI** (esbuild, `dist/index.js` + `dist/chunks/`): `dist/utils/client.js`
  is gone, every call died with `Cannot find module …/utils/client.js`. Fixed by the adapter
  above; upstream source of truth is `packages/cli/src/utils/client.ts` → `connectSelectedDaemon`.

- **0.22.0 moved local CLI auth to the owner socket**: `waitForDaemonReady` returns
  `ownerEndpoint`, the client connects there with no credential, and
  `readLocalCredentialForTarget` is gone from `daemon-files` — every call died with
  `files.readLocalCredentialForTarget is not a function`. The adapter connects to `ownerEndpoint`
  when present and keeps the older credential paths for daemons that do not publish it.

## Re-checking after an upgrade

Pull these out of the new `app.asar` (`node_modules/@getpaseo/...`; the Desktop bundle ships no
`.d.ts`) and diff them against the previous version — they are the entire contract this skill
depends on:

```
@getpaseo/server  dist/server/server/agent/import-sessions.js
@getpaseo/server  dist/server/server/session/workspace-provisioning/workspace-provisioning-service.js
@getpaseo/client  dist/daemon-client.js            # importAgent, archiveAgent
@getpaseo/client  dist/node/lean.js                # createLeanHostClient (adapter, >= 0.18.2)
@getpaseo/server  dist/server/server/daemon-files.js  # waitForDaemonReady (ownerEndpoint >= 0.22), readLocalCredentialForTarget (< 0.22)
@getpaseo/cli     dist/commands/agent/import.js    # did --workspace finally appear?
```

Then run the eval stand — it is the only check that actually connects.

Do not upgrade Paseo from inside a Paseo agent: it restarts the daemon and kills every live
session, including yours.

## The eval stand

`references/eval_run.py` — hermetic: its own daemon (`PASEO_HOME` with a seeded `config.json`
for listen address and relay off),
its own `CLAUDE_CONFIG_DIR`, a throwaway git repo and worktrees. Transcripts are synthesized, so
it makes **zero provider calls and costs no tokens**, and it asserts the real `~/.paseo` state is
unchanged when it finishes.

```bash
python3 references/eval_run.py      # ~1 min;  --keep leaves the stand up,  --port N pins a port
```

Each case prints its duration. Every external call is bounded by `--timeout SEC` (default 120);
one that hits it fails its case with `timed out after …: <command>` and its process group is
killed. A run far over a minute, or timeouts, means a slow daemon or provider on this host, not
a broken script.

The stand root is a private `tempfile.mkdtemp()` (0700) and the opencode fixture binds an
ephemeral port, so it cannot collide with a real `opencode serve` or with a second run. The
deep-path fixture sizes its *leaf* rather than its depth — the root lives under `$TMPDIR`,
whose length is platform-specific, and fixed-size steps can jump clean over the 205–245
window. `setup()`/`teardown()` are paired in a `try/finally`: a crash during setup still stops
the sandbox daemon, otherwise every later run dies on "port busy" and the production-state
check never executes.

Cases needing a provider CLI that is not installed report **SKIP**, not FAIL, and the exit code
ignores them — "green" means nothing that ran is broken. The summary always names what it
skipped, so a skip cannot quietly pass for coverage.

19 cases: REHOME (id kept, workspace moved), label preservation, REHOME idempotency, no-op when
already in target, CLONE (new session, history intact), CLONE idempotency, rollback after a failed
import, broken client aborts before archiving, ambiguous name mutates nothing, CLONE into a
>200-char path uses the hashed dir, typo'd flag rejected, running agent refused without `--force`,
REHOME for codex, REHOME for opencode, `rp()` matches the daemon's
`canonicalizeSync` (mis-cased path, symlinked-and-absent path), CLONE rollback restores the
transcript and leaves no orphan, codex CLONE (fork with new cwd, history copied, idempotent
rerun, mode carried over), codex CLONE rollback deletes the fork, production state untouched.
The codex cases fork synthetic rollouts in the sandbox `CODEX_HOME` — still no provider call.

Run it after any edit to `scripts/move_chat.py`. Green is the only acceptable state — the two
bugs it pins (labels wiped on re-import, transcripts landing outside the hashed directory for
paths over 200 chars) were both silent in normal use.
