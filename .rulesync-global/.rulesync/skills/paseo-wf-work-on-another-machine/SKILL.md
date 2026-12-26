---
name: paseo-wf-work-on-another-machine
description: "Paseo workflow: work on another machine"
targets:
  - '*'
user-invocable: true
disable-model-invocation: true
---
Read $ARGUMENTS as: the first token is the remote host, everything after it is the task.

Use Paseo to list my connected hosts and pick that host. If it is a connected host, pass its `serverId` to `create_workspace` / `create_agent`; otherwise use the Paseo CLI with the global `--host` option for that destination. Launch an agent there, in the workspace I supplied, for that task, with an explicit provider and model. Inspect its output and summarize the findings here.
