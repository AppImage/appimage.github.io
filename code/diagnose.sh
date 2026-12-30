#!/bin/bash

# Explain common test failures in plain words, so that contributors can fix
# their AppImage without a maintainer having to read the log for them.
#
# Usage: diagnose.sh log.txt            Print the hints that apply to this log
#        diagnose.sh --labels log.txt   Print the labels for the PR that apply
#        diagnose.sh --excerpt log.txt  Print the lines around the first error
#        diagnose.sh --list             Print all possible hints (used to validate
#                                       hints coming from an untrusted artifact)
#        diagnose.sh --list-labels      Print all possible labels (likewise)
#
# HINTS holds triples: pattern, label ("-" for none), hint. Labels are applied
# to the PR by publish-pr-screenshot.yml when the test fails
# (error-message-on-screen also when it passes).
#
# worker.sh runs with "set -v", so the log also contains its source lines,
# e.g. 'echo "Could not find icon file"'. Patterns for our own messages are
# therefore anchored at the start of the line.

HINTS=(
  "GLIBC_[0-9.]*' not found|GLIBCXX_[0-9.]*' not found|CXXABI_[0-9.]*' not found"
  "error-glibc-too-new"
  "The AppImage needs a newer C library (glibc, or the C++ library libstdc++) than the test system has; the error names the version that is missing (e.g. GLIBC_2.38). The test runs on the oldest Ubuntu LTS release that is still in standard support (see https://ubuntu.com/about/release-cycle), because an AppImage is meant to run on any current Linux distribution, including older ones, and glibc can only be as old as the system the AppImage was built on: a program built on a newer system links against symbols that older systems do not have. The fix is to build on the oldest still-supported LTS release (in GitHub Actions, the oldest ubuntu-* runner still offered, or a container of that release), not on the newest system. If the program itself needs a newer compiler, build in a container of the old release with a newer toolchain (e.g. the toolchain PPAs), statically link what needs it, or bundle the C library together with its dynamic loader (ld-linux) in the AppImage: then the host's glibc does not matter at all (the test reports X-AppImage-Libc=bundled). See https://docs.appimage.org/reference/best-practices.html#binaries-compiled-on-old-enough-base-system"

  "Running as root without --no-sandbox is not supported|SUID sandbox helper binary"
  "error-electron-sandbox"
  "The Electron sandbox could not start. See https://github.com/AppImage/appimage.github.io/issues/2563."

  "AppRun[^ ]*: Permission denied|: Permission denied$"
  "error-not-executable"
  "A file inside the AppImage is not executable. Please check the file permissions before packaging the AppImage."

  "AppRun\\.wrapped: Permission denied"
  "-"
  "AppRun.wrapped (or the launcher it starts) could not be executed. This typically happens with Tauri and linuxdeploy builds when a cached launcher was packaged with mode 0770 and is owned by root, so that it is not executable for the test user. Please make the AppDir readable and executable for everyone before packaging, e.g. \`chmod -R a+rX AppDir\` (and \`chmod a+x\` on AppRun and AppRun.wrapped) before running appimagetool."

  "error while loading shared libraries|[Ll]ibrary [^ ]+ could not be loaded|lib[^ ]*\.so[^ ]* could not be loaded|[Cc]ould not load (shared )?library"
  "error-missing-library"
  "The application needs a library that is neither in the AppImage nor on the test system (\"error while loading shared libraries\" or \"Library ... could not be loaded\", the first error under \"First error in the log\" names it). Please bundle this library, and what it depends on, in the AppImage: an AppImage cannot rely on libraries that are not installed on every target system."

  "^ERROR: The application exited within [0-9]+ seconds"
  "error-app-exits"
  "The application quit or crashed right after starting; the error under \"First error in the log\" usually shows why. Note that the test runs the application without network access, on purpose, and that this is a requirement for the catalog: an AppImage must start without network (users are offline too). If the application needs a server, a login or an update check to start, please make it show its window (or at least a message) first and connect afterwards, and handle a failed connection instead of exiting."

  "^ERROR: Could not find a single window on screen"
  "error-no-window"
  "The application did not open a window within 30 seconds. It must show its main window when started without arguments."

  "^ERROR: Timed out after"
  "error-timeout"
  "The test took too long and was stopped."

  "^No http link detected"
  "error-data-file"
  "The first line of the file in data/ must be the download URL (or GitHub, Codeberg or GitLab repository URL) of the AppImage."

  "^Unable to get the releases of the (GitHub )?repository"
  "error-download"
  "The repository in the file in data/ was not found (it may have been renamed, deleted or made private). Please put the current repository URL (or the download URL of the AppImage) into the file in data/."

  "^Unable to get download URL for the AppImage"
  "error-no-appimage-in-release"
  "No AppImage was found in the releases of this project. The file name of the AppImage must contain \"AppImage\"."

  "^Unable to decide which AppImage of the( GitHub)? release to test"
  "error-no-appimage-in-release"
  "The latest release has several AppImages for x86_64, and it is not clear which one to test (they are listed in the log). Put the direct download URL of the AppImage into the file in data/ instead of the repository URL, or publish only one x86_64 AppImage per release."

  "ERROR (40[0-9]|50[0-9]):"
  "error-download"
  "The AppImage could not be downloaded. The URL must be publicly downloadable with wget, without login or cookies."

  "^Unknown file detected"
  "error-not-an-appimage"
  "The downloaded file is not an AppImage (maybe an HTML page). Please use a direct download link."

  "^ERROR: Cannot read metadata from DwarFS"
  "error-not-squashfs"
  "The AppImage has only a DwarFS file system. appimage.github.io supports AppImages with a SquashFS file system and hybrid SquashFS/DwarFS AppImages; see https://github.com/pkgforge-dev/Anylinux-AppImages/pull/1066 on how to create one."

  "^ERROR: Could not mount the AppImage"
  "error-not-squashfs"
  "The AppImage could not be mounted. appimage.github.io supports AppImages with a SquashFS file system, and hybrid SquashFS/DwarFS AppImages (uruntime, quick-sharun), whose SquashFS part holds the desktop file and the icon (appimagetool 0.6.0 or later with SQUASHFS_METADATA_SIDECAR=1, the default of quick-sharun); AppImages with only a DwarFS file system are not supported."

  "^ERROR: File name "
  "error-filename"
  "The name of the file in data/ does not follow the rules (see the remarks under \"Names\"): it must be the name of the application, without blanks (use _), architecture, file extension, \"AppImage\" or \"Linux\"."

  "^WARNING: (File name|AppImage name) "
  "-"
  "Please check the remarks under \"Names\"."

  "^WARNING: The names of the .* differ: "
  "-"
  "The repository, the AppImage and the README (whichever exist) call the application by different names (see the remarks under \"Names\"). Please check that they all belong to the same application, and that the name of the file in data/ is the right one."

  "^FATAL: AppRun is missing"
  "error-not-an-appimage"
  "The downloaded file is not a valid AppImage."

  "^ERROR: A pull request must change exactly one file in data/"
  "error-multiple-files"
  "Please submit each application in a pull request of its own that adds or changes only its file in data/, as described in the README."

  "^ERROR: The window appears to be empty"
  "error-blank-window"
  "The window is empty, e.g., only a menu bar on a blank background. The application must show its content when started without arguments and without network access."

  "^WARNING: The screenshot shows an error message"
  "error-message-on-screen"
  "The screenshot shows an error message, so this pull request is not merged automatically: a maintainer decides. Please check the screenshot; the application should start without an error message."

  "^WARNING: The window is mostly empty"
  "-"
  "The window is mostly empty; please check that the screenshot shows the application's main window."

  "^WARNING: The screenshot shows a system tray application"
  "-"
  "The application showed no window but an icon in the system tray, so it was tested as a system tray application: the screenshot shows what clicking its icon opened (its window, or its menu with the icon). Please check that it shows the application working."

  "^WARNING: The window is mostly dark"
  "-"
  "The window is mostly dark, so the application seems to start in a dark theme although the test system is not set to dark mode. Please use a light mode by default and use the dark theme only when the system is configured for dark mode (e.g. the GTK/Qt or theme setting) or the user chooses it in the settings."

  "^WARNING: The screenshot may show an error message"
  "-"
  "The screenshot may show an error message; please check it."

  "^WARNING: The AppImage contains no update information"
  "-"
  "The AppImage contains no update information, so users cannot update it with AppImageUpdate or similar tools. Please consider embedding it when building the AppImage (e.g., appimagetool -u) and publishing the .zsync file next to the AppImage; see https://docs.appimage.org/packaging-guide/optional/updates.html"

  "^WARNING: The update information of the AppImage (points to Bintray|has an unknown format)"
  "-"
  "The update information embedded in the AppImage does not work (see the log), so users cannot update it with AppImageUpdate. Please fix it when building the AppImage; see https://docs.appimage.org/packaging-guide/optional/updates.html"

  "^(ERROR|WARNING): The screenshot shows text mostly not in English"
  "error-not-english"
  "The text on the screenshot is mostly not in English. appimage.github.io is in English: please make the application start in English when the system language is English or not set (the test runs it with the C locale), e.g. by falling back to English instead of to another language."

  "^FATAL: \\.DirIcon is missing"
  "error-no-icon"
  "The AppImage has no .DirIcon, the icon file that file managers show for it. Please add a PNG icon (256x256 pixels recommended) as .DirIcon at the top level of the AppDir: appimagetool creates it by itself from <Icon>.png in the AppDir root, where <Icon> is the Icon= value of your .desktop file, so put your PNG there (an SVG is not accepted). See https://docs.appimage.org/reference/appdir.html"

  "^FATAL: ([^.]|\\.[^D]).* (is missing|not found|missing in)"
  "error-missing-file"
  "The AppImage is missing a required file (see \"First error in the log\"). See https://docs.appimage.org/reference/appdir.html for what an AppImage must contain."

  "^Could not find icon file"
  "error-no-icon"
  "No icon was found. The AppImage needs an icon matching the Icon= entry of its desktop file."

  "^Could not determine the size of the icon"
  "error-no-icon"
  "The icon could not be read. If it is the .DirIcon of the AppImage: it must be a PNG (or SVG) file, or a symlink with a relative target that stays inside the AppImage; a symlink with an absolute target (e.g. into /home/runner/..., as some Tauri builds write it) does not work on other systems; please replace .DirIcon with a copy of the icon."
)

if [ "$1" == "--list" ] ; then
  for ((i = 2; i < ${#HINTS[@]}; i += 3)) ; do
    echo "${HINTS[$i]}"
  done
  exit 0
fi

if [ "$1" == "--list-labels" ] ; then
  {
    for ((i = 1; i < ${#HINTS[@]}; i += 3)) ; do
      [ "${HINTS[$i]}" == - ] || echo "${HINTS[$i]}"
    done
    echo error-other # A failure with none of the known causes
  } | sort -u
  exit 0
fi

if [ "$1" == "--labels" ] ; then
  [ -f "$2" ] || exit 0
  for ((i = 0; i < ${#HINTS[@]}; i += 3)) ; do
    if [ "${HINTS[$((i + 1))]}" != - ] && grep -qE -- "${HINTS[$i]}" "$2" ; then
      echo "${HINTS[$((i + 1))]}"
    fi
  done | sort -u
  exit 0
fi

# Errors that are not worth a hint of their own but mark where things went wrong
GENERIC="error while loading shared libraries|[Ll]ibrary [^ ]+ could not be loaded|lib[^ ]*\.so[^ ]* could not be loaded|[Cc]ould not load (shared )?library|Segmentation fault|Traceback \\(most recent call last\\)|Exception in thread|^FATAL|^Error:|^ERROR|exited with a non-zero code"

if [ "$1" == "--excerpt" ] ; then
  LOG="$2"
  [ -f "$LOG" ] || exit 0
  # A missing library is almost always the real cause, wherever it appears;
  # otherwise the first line matching an error (not a warning or a remark:
  # hints without a label)
  PRIORITY="error while loading shared libraries|[Ll]ibrary [^ ]+ could not be loaded|lib[^ ]*\.so[^ ]* could not be loaded|[Cc]ould not load (shared )?library"
  PATTERN="$GENERIC"
  for ((i = 0; i < ${#HINTS[@]}; i += 3)) ; do
    [ "${HINTS[$((i + 1))]}" == "-" ] && continue
    PATTERN="$PATTERN|${HINTS[$i]}"
  done
  # Drop the source lines that "set -v" echoes, the commands that "set -x"
  # traces and the EXIT trap, so that only output remains; then squeeze runs
  # of empty lines
  CLEAN=$(mktemp)
  grep -vxF -f <(grep -v '^[[:space:]]*$' "$(dirname "$0")/worker.sh") "$LOG" \
    | grep -vE '^\++ |^cleanup$' | cat -s > "$CLEAN"
  FIRST=$(grep -nE -m 1 -- "$PRIORITY" "$CLEAN" | cut -d : -f 1)
  [ -n "$FIRST" ] || FIRST=$(grep -nE -m 1 -- "$PATTERN" "$CLEAN" | cut -d : -f 1)
  if [ -n "$FIRST" ] ; then
    sed -n "${FIRST},$((FIRST + 15))p" "$CLEAN"
  else
    tail -n 15 "$CLEAN"
  fi
  rm -f "$CLEAN"
  exit 0
fi

LOG="$1"
[ -f "$LOG" ] || exit 0
for ((i = 0; i < ${#HINTS[@]}; i += 3)) ; do
  if grep -qE -- "${HINTS[$i]}" "$LOG" ; then
    echo "${HINTS[$((i + 2))]}"
  fi
done
