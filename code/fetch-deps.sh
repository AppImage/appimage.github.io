#!/bin/bash

# Download the files that worker.sh needs for every test into deps/, unless
# they are there already. The workflow caches deps/ between runs (keyed on
# this file, so changing a URL or version here refreshes the cache) and
# copies it into the working directory, where worker.sh looks for them.

set -e
mkdir -p deps
cd deps

get() { # get URL [FILENAME]
  local NAME="${2:-$(basename "$1")}"
  [ -s "$NAME" ] || wget -q -O "$NAME" "$1"
}

get https://raw.githubusercontent.com/AppImage/AppImages/master/excludelist
get https://github.com/AppImage/appimage.github.io/releases/download/deps/runtime-fuse2-x86_64
# uruntime v0.8.5 (https://github.com/VHSgunzo/uruntime), the dwarfs-lite variant:
# extracts the DwarFS part of hybrid SquashFS/DwarFS AppImages; also pinned by its checksum
get https://github.com/AppImage/appimage.github.io/releases/download/deps/uruntime-appimage-dwarfs-lite-x86_64
echo "57ae5846262a1d1063f758d9a7ade463e62ad37d5996a67a8a95172572257678  uruntime-appimage-dwarfs-lite-x86_64" | sha256sum -c -
# The desktop file and AppStream validators used by code/appdir-lint.sh
# (https://github.com/probonopd/desktop-appstream-validate), pinned by their checksums
VALIDATORS=https://github.com/probonopd/desktop-appstream-validate/releases/download/v2
get "$VALIDATORS/desktop-file-validate-x86_64"
get "$VALIDATORS/appstreamcli-x86_64"
echo "5d45cdef4fde1399fcd2a4241f2563e8fb483fdb0f565a19ccc67a8e433238b4  desktop-file-validate-x86_64" | sha256sum -c -
echo "b2a82c45a5e40523ff8335bfff4c41339e97e7d77dd1a885987130eb37787577  appstreamcli-x86_64" | sha256sum -c -
get https://github.com/AppImage/appimage.github.io/releases/download/deps/alpine-firejail-git20230825.tar.gz
get https://github.com/AppImage/appimage.github.io/releases/download/deps/appstreamcli-x86_64.AppImage
if ! ls musl-1*.apk >/dev/null 2>&1 ; then
  MUSL=$(wget -q "https://dl-cdn.alpinelinux.org/alpine/v3.13/main/x86_64/" -O - | grep -o 'musl-1[^"]*\.apk' | head -n 1)
  get "https://dl-cdn.alpinelinux.org/alpine/v3.13/main/x86_64/$MUSL"
fi
chmod +x desktop-file-validate-x86_64 appstreamcli-x86_64 runtime-fuse2-x86_64 uruntime-appimage-dwarfs-lite-x86_64 appstreamcli-x86_64.AppImage
ls -l
