#!/bin/sh
set -eu
root=$1
install -Dm755 bin/ttymagotchi "$root/usr/bin/ttymagotchi"
install -Dm644 LICENSE "$root/usr/share/licenses/ttymagotchi/LICENSE"
install -Dm644 README.md "$root/usr/share/doc/ttymagotchi/README.md"
install -Dm644 packaging/ttymagotchi.desktop "$root/usr/share/applications/ttymagotchi.desktop"
for size in 16 32 48 64 128 256; do
  install -Dm644 "packaging/icons/ttymagotchi-$size.png" "$root/usr/share/icons/hicolor/${size}x${size}/apps/ttymagotchi.png"
done
