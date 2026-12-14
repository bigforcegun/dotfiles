---
name: paseo-wf-send-a-prompt-to-another-agent
description: "Paseo workflow: send a prompt to another agent"
targets:
  - '*'
user-invocable: true
disable-model-invocation: true
---
Read $ARGUMENTS as: the first token is the target agent id, everything after it is the prompt to deliver. If no id is given, resolve the target from this conversation, or run `paseo ls` and ask me which agent to use.

Use Paseo to send that prompt to that agent id. From the CLI this is `paseo send <id> "<prompt>"`.

Leave MCP `activeTurnBehavior` / CLI `--behavior` out by default. If the agent is working, the prompt steers its running turn; a provider that cannot steer holds it until the turn ends instead. Set `queue` when the message must wait for the turn to end, or `interrupt` when the turn must stop and restart with it. A steer that is not read before the turn stops is lost, so a message that must arrive uses `queue` or `interrupt`. The response says which happened; if the message is waiting and cannot wait, send a short `interrupt` follow-up instead of resending.
