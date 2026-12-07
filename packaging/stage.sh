#!/bin/sh
set -eu
root=$1
install -Dm755 bin/asciianimal "$root/usr/bin/asciianimal"
install -Dm755 packaging/asciianimal-launch "$root/usr/bin/asciianimal-launch"
install -Dm644 LICENSE "$root/usr/share/licenses/asciianimal/LICENSE"
install -Dm644 README.md "$root/usr/share/doc/asciianimal/README.md"
install -Dm644 packaging/asciianimal.desktop "$root/usr/share/applications/asciianimal.desktop"
for size in 16 32 48 64 128 256; do
  install -Dm644 "packaging/icons/asciianimal-$size.png" "$root/usr/share/icons/hicolor/${size}x${size}/apps/asciianimal.png"
done
