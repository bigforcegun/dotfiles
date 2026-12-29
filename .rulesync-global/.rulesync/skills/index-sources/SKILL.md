---
name: index-sources
description: Local open-source mirror catalog in ~/Sources
targets:
  - '*'
user-invocable: true
disable-model-invocation: true
---

Local read-only mirrors of third-party open-source repos live in `~/Sources/<category>/<repo>` (strict depth 2; non-git archives live in `~/Sources/_tarballs`).

Discover in 1 call (exhaustive — if absent, no local mirror exists; do not recursively scan `~/Sources`):

```bash
ls -1d ~/Sources/*/*
```

Or query via `mani`:

```bash
mani list projects -t sources --headers project,path,tag -o markdown
mani run fetch -p <name>   # optional: refresh only when asked
```

Rules:
- Treat `~/Sources` as read-only — do not edit files, switch branches, or commit.
- Reuse an existing local mirror instead of cloning into `/tmp`.
