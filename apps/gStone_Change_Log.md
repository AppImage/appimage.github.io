---
layout: app

permalink: /gStone_Change_Log/
description: "Keep a dated log of changes on this computer"
license: "GPL-3.0-or-later"

icons:
  - gStone_Change_Log/icons/scalable/gstone-change-log.svg
screenshots:
- https://raw.githubusercontent.com/gstone-apps/gstone-changelog/main/screenshots/demo-main.png

authors:
  - name: "gstone-apps"
    url: "https://github.com/gstone-apps"

links:
  - type: GitHub
    url: gstone-apps/gstone-changelog
  - type: Download
    url: https://github.com/gstone-apps/gstone-changelog/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: gStone Change Log
    Comment: Keep a dated log of changes on this computer
    Exec: gstone-change-log
    Icon: gstone-change-log
    Terminal: false
    Categories: Utility
    StartupNotify: true
    StartupWMClass: gstone-change-log
    X-AppImage-Version: 1.0.0
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|gstone-apps|gstone-changelog|latest|gStone-Change-Log-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: GPL-3.0
---
