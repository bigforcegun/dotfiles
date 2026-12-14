---
name: paseo-heartbeat
description: "Paseo: set a heartbeat for the current work"
targets:
  - '*'
user-invocable: true
disable-model-invocation: true
---
Create a Paseo heartbeat for the current task ($ARGUMENTS if given). Pick the cadence and expiry yourself from the chat's load and running subagents: heavier load or longer waits → rarer ticks. Report cron, expiry, and why in one line. Delete it when the work is done.
