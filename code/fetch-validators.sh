#!/bin/bash

# Put the desktop file and AppStream validators that code/appdir-lint.sh uses
# into code/bin/, unless the ones that are there (restored from the cache) are
# current. They are released by
# https://github.com/probonopd/desktop-appstream-validate: non-breaking changes
# replace the files of v1, a breaking change gets the next version.
#
# Usage: code/fetch-validators.sh SHA256SUMS   (that file of the release)

set -e
URL=https://github.com/probonopd/desktop-appstream-validate/releases/download/v1
BIN="$(dirname "$(readlink -f "$0")")/bin"
mkdir -p "$BIN"

for TOOL in desktop-file-validate appstreamcli ; do
  SUM=$(awk -v f="$TOOL-x86_64" '$2 == f { print $1 }' "$1")
  [ -n "$SUM" ] || { echo "No checksum for $TOOL-x86_64 in $1" >&2 ; exit 1 ; }
  if ! echo "$SUM  $BIN/$TOOL" | sha256sum -c --status 2>/dev/null ; then
    wget -q -O "$BIN/$TOOL" "$URL/$TOOL-x86_64"
    echo "$SUM  $BIN/$TOOL" | sha256sum -c -
  fi
  chmod +x "$BIN/$TOOL"
done
