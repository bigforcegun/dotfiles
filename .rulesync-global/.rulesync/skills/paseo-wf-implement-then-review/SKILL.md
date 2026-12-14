---
name: paseo-wf-implement-then-review
description: "Paseo workflow: implement, then review"
targets:
  - '*'
user-invocable: true
disable-model-invocation: true
---
Check my Paseo profiles and their notes for implementation and review. Create a workspace with worktree isolation and launch an implementation worker there for: $ARGUMENTS

When it finishes, launch an independent reviewer in that workspace to check correctness, missing tests, and unnecessary complexity.
