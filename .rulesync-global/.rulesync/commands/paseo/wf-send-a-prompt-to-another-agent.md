---
targets:
  - '*'
description: "Paseo workflow: send a prompt to another agent"
---
Read $ARGUMENTS as: the first token is the target agent id, everything after it is the prompt to deliver. If no id is given, resolve the target from this conversation, or run `paseo ls` and ask me which agent to use.

Use Paseo to send that prompt to that agent id. From the CLI this is `paseo send <id> "<prompt>"`.

If the agent is working, the prompt waits until its current turn ends. Only for a message that cannot wait, such as a course correction, set MCP `activeTurnBehavior` or CLI `--behavior`: `steer` adds it to the running turn, `interrupt` stops the turn and starts a new one with it. The response says which happened; do not resend the message.
