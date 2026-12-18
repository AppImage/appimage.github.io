---
layout: app

permalink: /FocusPath/
description: "Track focus sessions and see where your attention went"
license: "MIT"

icons:
  - FocusPath/icons/scalable/io.github.alihaydarsucu.FocusPath.svg
screenshots:
- https://raw.githubusercontent.com/alihaydarsucu/FocusPath/main/docs/screenshots/after-report.png

authors:
  - name: "alihaydarsucu"
    url: "https://github.com/alihaydarsucu"

links:
  - type: GitHub
    url: alihaydarsucu/FocusPath
  - type: Download
    url: https://github.com/alihaydarsucu/FocusPath/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: FocusPath
    GenericName: Focus Tracker
    Comment: Track focus sessions and see where your attention went
    Exec: focuspath
    Icon: io.github.alihaydarsucu.FocusPath
    Terminal: false
    Categories: Utility
    Keywords: focus
    StartupNotify: true
    StartupWMClass: FocusPath
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|alihaydarsucu|FocusPath|latest|FocusPath-*x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT
---
