#!/bin/bash
# usage: read.sh OUTPUT_DIR
# Reads the whole flash twice from the bootloader and compares the two reads.
set -euo pipefail

out="${1:?usage: read.sh OUTPUT_DIR}"
name="$out/va100-dump-$(date +%Y%m%d-%H%M%S)"

echo "waiting for the bootloader"
until dfu-util -l 2>/dev/null | grep -qi '\[0483:df11\]'; do sleep 1; done
for n in 1 2; do
  dfu-util -d 0483:df11 -a 0 -s 0x08000000:131072 -U "$name-$n.bin" 2>&1 | tail -3
done
shasum -a 256 "$name"-[12].bin
cmp "$name-1.bin" "$name-2.bin" && echo "READS MATCH"
