---
name: paseo-link
description: "Paseo: link existing chats to a parent chat"
targets:
  - '*'
user-invocable: true
disable-model-invocation: true
---
Link the chats in $ARGUMENTS to one parent chat. No parent named → this chat, `$PASEO_AGENT_ID`. Sidebar lines join chats, not projects: for a workspace take its main chat, and ask if several fit.

```bash
# find: id, workspace, current parent, name
paseo ls -g --json | jq -r '.[] | [.id, .workspaceId, .labels["paseo.parent-agent-id"] // "-", .name] | @tsv'

# link
paseo agent update <child-id> \
  --label paseo.parent-server-id="$(cat ~/.paseo/server-id)" \
  --label paseo.parent-agent-id=<parent-id>

# verify: children of the parent
paseo ls -g --label paseo.parent-agent-id=<parent-id>

# unlink
paseo agent detach <child-id>
```

- Link through the CLI: MCP `update_agent` rejects these labels. If the CLI rejects them too, stop and report.
- Child already has another parent → ask before replacing it.
- Archiving the parent also archives its children. Say so in the report.
