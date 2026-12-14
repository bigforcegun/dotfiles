---
name: agent-artificer
description: "Delegate to the artificer subagent"
targets:
  - '*'
user-invocable: true
disable-model-invocation: true
---
Delegate this task to the `artificer` subagent. Pass it the facts it needs and, if known, the output path: $ARGUMENTS
