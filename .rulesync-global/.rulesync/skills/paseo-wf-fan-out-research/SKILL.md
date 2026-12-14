---
name: paseo-wf-fan-out-research
description: "Paseo workflow: fan out research"
targets:
  - '*'
user-invocable: true
disable-model-invocation: true
---
Split this into independent research angles, one per worker: $ARGUMENTS

Create one Paseo subagent in this workspace per angle (three if the split is not obvious), and give each its own angle. Do not edit files. Synthesize their findings when all of them report back.
