#!/bin/bash

# Check a screenshot for things a passing test must not show: an empty
# window (e.g., only a menu bar on white, typical for Electron applications
# that failed to render) or text that is not in English. An error message on
# screen does not fail the test, so that the entry gets into the catalog if a
# maintainer merges the pull request; its warning gives the pull request the
# label error-message-on-screen (code/diagnose.sh), which keeps the bots from
# merging it.
#
# Usage: [MANAGER_APP=true] check-screenshot.sh screenshot.png [terminal|tray]
# Prints ERROR: and WARNING: lines; exits 1 if there is an ERROR.
# With "terminal" (the application was run with --help in xterm), only
# warnings are given: help texts often contain words like "fatal".
# With "tray" (a system tray application: the screenshot shows its icon in a
# system tray, or what clicking it opened), the empty-window check is skipped.
# With MANAGER_APP=true (a launcher or manager), "not installed" is only a warning.
#
# The thresholds were chosen by running this over the ~1500 screenshots in
# database/: it fails ~50 of them, nearly all of which are blank or stuck
# loading, and finds an error message in ~20, nearly all of which are real.

SCREENSHOT="$1"
TERMINAL="$2"

# Share of the most common color
read -r TOP TOTAL < <(convert "$SCREENSHOT" -alpha off -depth 8 -format "%c" histogram:info:- \
  | sort -rn | awk -v size="$(identify -format '%w %h' "$SCREENSHOT")" \
      'NR == 1 { top = $1 + 0 } END { split(size, s, " "); print top, s[1] * s[2] }')
SHARE=$(awk -v t="$TOP" -v n="$TOTAL" 'BEGIN { printf "%d", (n > 0 ? 100 * t / n : 0) }')

# Text on screen; upscaled because tesseract does badly with small UI fonts
TEXT=$(convert "$SCREENSHOT" -resize 200% -colorspace Gray png:- \
  | OMP_THREAD_LIMIT=1 timeout 60 tesseract stdin stdout -l eng --psm 11 2>/dev/null \
  | tr -s '[:space:]' ' ')

# Words of at least 3 letters that are not typical menu entries
WORDS=$(echo "$TEXT" | tr 'A-Z' 'a-z' | tr -cs 'a-z' '\n' | awk 'length($0) >= 3' \
  | grep -cvxE 'file|edit|view|help|tools|settings|window|options|search|about|preferences|image|insert|format|project|run|build|debug|item|history|bookmarks|game|sound|video|audio|playback|media|home|explore|library|application|actions|menu')

echo "Screenshot: ${SHARE}% one color, ${WORDS} words of text"

RESULT=0
if [ "$TERMINAL" != terminal ] && [ "$TERMINAL" != tray ] ; then
  if { [ "$SHARE" -ge 99 ] && [ "$WORDS" -lt 5 ] ; } || { [ "$SHARE" -ge 95 ] && [ "$WORDS" -lt 3 ] ; } ; then
    echo "ERROR: The window appears to be empty (${SHARE}% one color, almost no text)"
    RESULT=1
  elif [ "$SHARE" -ge 90 ] && [ "$WORDS" -lt 4 ] ; then
    echo "WARNING: The window is mostly empty (${SHARE}% one color, almost no text)"
  fi
fi

# Dark mode by default? The test at appimage.github.io runs on a plain X session with no
# dark-mode preference set, so a window that is mostly dark means the
# application chose a dark theme on its own. Applications should start in a
# light theme and only go dark when the system is configured for dark mode or
# the user chooses it in the settings (README). A warning, not an error: a
# video player's or game's canvas is dark by nature. Measured on a downscaled
# gray version: the share of pixels darker than 35 % gray, and the mean.
if [ "$TERMINAL" != terminal ] && [ "$TERMINAL" != tray ] ; then
  MEAN_PCT=$(convert "$SCREENSHOT" -alpha off -resize '160x160>' -colorspace Gray -format "%[fx:int(mean*100)]" info:- 2>/dev/null)
  DARK_PCT=$(convert "$SCREENSHOT" -alpha off -resize '160x160>' -colorspace Gray -threshold 35% -format "%[fx:int((1-mean)*100)]" info:- 2>/dev/null)
  if [[ "$DARK_PCT" =~ ^[0-9]+$ && "$MEAN_PCT" =~ ^[0-9]+$ ]] && [ "$DARK_PCT" -ge 60 ] && [ "$MEAN_PCT" -lt 35 ] ; then
    echo "WARNING: The window is mostly dark (${DARK_PCT}% of it darker than 35% gray): the application seems to default to a dark theme, although the test system is not set to dark mode"
  fi
fi

HARD='traceback|exception|segmentation fault|fatal|error while loading|glibc|not installed|cannot open display|permission denied|no such file|could not (load|find|open|start|initiali)|failed to (load|start|open|initiali|create)|cannot (load|find|open|execute|configure)|unable to (load|find|open|start)|command not found|core dumped'
SOFT='error|failed|failure|could not|cannot|unable to|not found'
# A launcher or manager (code/manager-hint.sh; worker.sh sets MANAGER_APP=true) shows
# "Not installed" next to an "Install" button in normal operation (#9233): only a
# warning for them; every other AppImage has to be complete in itself
if [ "${MANAGER_APP:-}" = true ] ; then
  HARD=${HARD/not installed|/}
  SOFT="$SOFT|not installed"
fi
MATCH=$(echo "$TEXT" | grep -oiE ".{0,40}(${HARD}).{0,60}" | head -n 1)
if [ -n "$MATCH" ] && [ "$TERMINAL" != terminal ] ; then
  echo "WARNING: The screenshot shows an error message: ${MATCH}"
else
  [ -n "$MATCH" ] || MATCH=$(echo "$TEXT" | grep -oiE ".{0,40}(${SOFT}).{0,60}" | head -n 1)
  [ -z "$MATCH" ] || echo "WARNING: The screenshot may show an error message: ${MATCH}"
fi

# Script of the text: appimage.github.io is in English, so an application must
# start in English (the test runs with the C locale). OCR with models for
# Latin, Chinese, Arabic, Cyrillic and Greek (Japanese and Korean models
# made up characters from icons and textures), counting only letters of words
# recognized with a confidence of at least 80 (below, icons and grids turn
# into random characters). Chinese characters count three times, as one
# stands for about a word. On the ~1600 screenshots in database/, this flags
# 16, all of them indeed Chinese, Arabic, Russian or Greek.
LANGS=$(tesseract --list-langs 2>/dev/null)
if echo "$LANGS" | grep -qx chi_sim && echo "$LANGS" | grep -qx ara && echo "$LANGS" | grep -qx rus && echo "$LANGS" | grep -qx ell ; then
  read -r LATIN HAN ARABIC CYRILLIC < <(convert "$SCREENSHOT" -resize 200% -colorspace Gray png:- \
    | OMP_THREAD_LIMIT=1 timeout 120 tesseract stdin stdout -l eng+chi_sim+ara+rus+ell --psm 11 tsv 2>/dev/null \
    | awk -F '\t' 'NR > 1 && $11 + 0 >= 80 && $12 != "" { print $12 }' \
    | perl -CSD -ne '$l += () = /\p{Latin}/g; $h += () = /[\p{Han}\p{Hiragana}\p{Katakana}\p{Hangul}]/g;
        $a += () = /\p{Arabic}/g; $c += () = /[\p{Cyrillic}\p{Greek}]/g;
        END { printf "%d %d %d %d\n", $l, $h, $a, $c }')
  echo "Screenshot: letters by script: ${LATIN:-0} Latin, ${HAN:-0} Chinese/Japanese/Korean, ${ARABIC:-0} Arabic, ${CYRILLIC:-0} Cyrillic/Greek"
  if [ $((HAN + ARABIC + CYRILLIC)) -ge 10 ] && [ $((3 * HAN + ARABIC + CYRILLIC)) -gt "${LATIN:-0}" ] ; then
    SCRIPT=$( { echo "$((3 * HAN)) Chinese" ; echo "$ARABIC Arabic" ; echo "$CYRILLIC Cyrillic or Greek" ; } | sort -rn | head -n 1 | cut -d " " -f 2-)
    if [ "$TERMINAL" != terminal ] ; then
      echo "ERROR: The screenshot shows text mostly not in English but in $SCRIPT script"
      RESULT=1
    else
      echo "WARNING: The screenshot shows text mostly not in English but in $SCRIPT script"
    fi
  fi
fi

exit $RESULT
