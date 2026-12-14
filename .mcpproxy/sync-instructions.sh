#!/usr/bin/env bash
set -euo pipefail

dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cfg="$dir/mcp_config.json"
tmp="$(mktemp "$dir/.mcp_config.XXXXXX")"
trap 'rm -f "$tmp"' EXIT

jq --rawfile i "$dir/instructions.md" '.instructions = ($i | sub("\\s+$"; ""))' "$cfg" > "$tmp"
cat "$tmp" > "$cfg"
