#!/bin/bash

# Which file system follows the runtime of a type 2 AppImage.
#
# Usage: code/payload-kind.sh FILE OFFSET
#   OFFSET: where the runtime ends (runtime --appimage-offset)
# Prints one of:
#   squashfs         a SquashFS image
#   hybrid           a hybrid SquashFS/DwarFS AppImage: a small SquashFS image
#                    (.DirIcon, the desktop file and a stub AppRun) in a slot of
#                    128 KiB, followed by a DwarFS image with the application; what
#                    appimagetool 0.6.0 and later writes with SQUASHFS_METADATA_SIDECAR=1
#                    (quick-sharun's default since
#                    https://github.com/pkgforge-dev/Anylinux-AppImages/pull/1066)
#   dwarfs           only a DwarFS image
#   unknown          anything else

FILE="$1"
OFFSET="$2"
SLOT=131072 # Size of the metadata slot (128 KiB), fixed by appimagetool and uruntime

hexbytes() { od -An -tx1 -j "$2" -N "$3" "$1" 2>/dev/null | tr -d ' \n' ; } # hexbytes FILE OFFSET COUNT
SQUASHFS=68737173 # "hsqs"
DWARFS=445741524653 # "DWARFS"

if ! [[ "$OFFSET" =~ ^[0-9]+$ ]] || [ ! -f "$FILE" ] ; then
  echo unknown
elif [ x"$(hexbytes "$FILE" "$OFFSET" 4)" == x"$SQUASHFS" ] ; then
  if [ x"$(hexbytes "$FILE" $((OFFSET + SLOT)) 6)" == x"$DWARFS" ] ; then
    echo hybrid
  else
    echo squashfs
  fi
elif [ x"$(hexbytes "$FILE" "$OFFSET" 6)" == x"$DWARFS" ] ; then
  echo dwarfs
else
  echo unknown
fi
