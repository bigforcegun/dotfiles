---
name: semble-search
description: Semantic code search through the semble CLI
default: off
---
Code search in this repository goes through `semble`, a local CLI with a semantic + BM25 index. It is the first tool for questions like "where is X implemented" or "how does Y work", and for finding a symbol by name.

- `semble search "<what the code does, or a symbol>" [path] -k 10` returns the best chunks with file and line.
- `--content docs` searches documentation, `--content config` searches config files (Godot `.tscn`/`.tres` count as config), `--content all` searches everything. The default is code only.
- `semble find-related <file> <line> [path]` finds code similar to a known location from a previous result.
- After a result, open the file at the returned line instead of searching again.
- grep/rg stay the tool for listing every literal occurrence of a string, such as all callers before a rename.
