---
name: paseo-wf-send-work-to-a-different-model
description: "Paseo workflow: send work to a different model"
targets:
  - '*'
user-invocable: true
disable-model-invocation: true
---
Use Paseo to check my agent profiles and their notes. Choose one for implementation, create a workspace with worktree isolation, and launch a subagent there to implement: $ARGUMENTS

Have it run the focused tests and report back.
