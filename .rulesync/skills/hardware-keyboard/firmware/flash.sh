#!/bin/bash
# usage: flash.sh install|restore IMAGES_DIR
# Writes only the two flash pages our patch touches, and only to a keyboard
# whose flash is the known 1.0.7 image, original or patched.
set -euo pipefail

mode="${1:-}"
images="${2:-}"
original="$images/va100-1.0.7-original.bin"
patched="$images/va100-1.0.7-led.bin"
code_size=122880
flash_size=131072
page_size=2048

case "$mode" in
  install) source="$patched";  pages="0xf800 0xa000" ;;
  restore) source="$original"; pages="0xa000 0xf800" ;;
  *) echo "usage: flash.sh install|restore IMAGES_DIR"; exit 2 ;;
esac
[ -d "$images" ] || { echo "no such directory: $images"; exit 2; }
command -v dfu-util >/dev/null || { echo "dfu-util is not installed"; exit 2; }

shasum -a 256 -c - <<SUMS
ef24620fa4ce2023ad471d17b095725519c92f571da98578bddf982959e76b86  $original
e1655ee17969290d5b63a64f50391637d78ca75212bb4c2f5d3b051433cd9337  $patched
SUMS

work=$(mktemp -d)
echo "working files: $work"

dfu() { dfu-util -d 0483:df11 -a 0 "$@"; }
page() { dd if="$1" bs=$page_size skip=$(($2 / page_size)) count=1 2>/dev/null; }

# dfu-util refuses to overwrite a file, so every read gets its own name.
read_flash() {
  now="$work/$1.bin"
  dfu -s 0x08000000:$flash_size -U "$now" >/dev/null 2>&1
  [ "$(stat -f%z "$now")" = $flash_size ]
}

is_known_firmware() {
  cp "$now" "$work/rest.bin"
  for p in $pages; do
    cmp -s <(page "$now" "$p") <(page "$original" "$p") ||
      cmp -s <(page "$now" "$p") <(page "$patched" "$p") || return 1
    page "$original" "$p" | dd of="$work/rest.bin" bs=$page_size seek=$((p / page_size)) conv=notrunc 2>/dev/null
  done
  cmp -s -n $code_size "$work/rest.bin" "$original"
}

echo "waiting for the bootloader"
until dfu-util -l 2>/dev/null | grep -qi '\[0483:df11\]'; do sleep 1; done

read_flash before || { echo "STOP: cannot read the flash, nothing written"; exit 1; }
is_known_firmware || { echo "STOP: this is not a VA100 with firmware 1.0.7, nothing written"; exit 1; }

for p in $pages; do
  page "$source" "$p" > "$work/page.bin"
  address=$(printf '0x%08x' $((0x08000000 + p)))
  echo "writing $page_size bytes at $address"
  dfu -s "$address" -D "$work/page.bin" 2>&1 | tail -3
done

read_flash after || { echo "cannot read back: do not unplug, run again"; exit 1; }
if cmp -n $code_size "$now" "$source"; then
  echo "VERIFIED: flash matches $(basename "$source")"
else
  echo "MISMATCH: do not unplug, run again"
  exit 1
fi
