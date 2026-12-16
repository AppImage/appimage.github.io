---
layout: app

permalink: /webuntis-frontend/
description: "Desktop GUI for the untis CLI"
license: "GPL-2.0"

icons:
  - webuntis-frontend/icons/128x128/untis-desktop.png

screenshots:
  - webuntis-frontend/screenshot.png

authors:
  - name: "seesee010"
    url: "https://github.com/seesee010"

links:
  - type: GitHub
    url: seesee010/webuntis-frontend
  - type: Download
    url: https://github.com/seesee010/webuntis-frontend/releases

desktop:
  Desktop Entry:
    Categories: 
    Comment: Desktop GUI for the untis CLI
    Exec: untis-desktop
    StartupWMClass: untis-desktop
    Icon: untis-desktop
    Name: Untis
    Terminal: false
    Type: Application
  AppImageHub:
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
    X-AppImage-Payload-License: GPL-2.0
---
