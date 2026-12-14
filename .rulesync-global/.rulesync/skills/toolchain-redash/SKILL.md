---
name: toolchain-redash
description: Redash queries via the toolchain proxy
targets:
  - '*'
user-invocable: true
disable-model-invocation: false
---
Scope `/toolchain` to Redash: `retrieve_tools` with `query: "redash query <English action from $ARGUMENTS>"`.

Prefer an existing saved query and its latest result over authoring a new one. Report which query id produced the numbers.
