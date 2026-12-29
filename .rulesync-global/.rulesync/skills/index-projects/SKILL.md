---
name: index-projects
description: Local project repository catalog in ~/Projects via mani
targets:
  - '*'
user-invocable: true
disable-model-invocation: true
---

Local git repositories live in `~/Projects` (nested tree) and are indexed by `mani`.

Query the catalog instead of blind `find ~/Projects`:

```bash
mani list tags --headers tag -o markdown
mani list projects -t <tag> --headers project,path -o markdown
mani list projects <name> --headers project,path,tag -o markdown
```

Status and sync state:

```bash
mani run <status|dirty|stale> -t <tag>
~/bin/repo-sync status
```

Rules:
- Treat repos outside the current workspace as read-only unless explicitly asked to modify them.
- Never switch branches, reset, or disturb uncommitted changes in other projects.
