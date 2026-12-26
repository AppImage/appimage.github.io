---
layout: app

permalink: /adminlr/
description: "ADMINLR Desktop — Standalone Multi-Driver Database Manager by LAYRAGA OFFICIAL"
license: "MIT"

icons:
  - adminlr/icons/512x512/adminlr-desktop.png

screenshots:
  - adminlr/screenshot.png

authors:
  - name: "LAYRAGA-OFFICIAL"
    url: "https://github.com/LAYRAGA-OFFICIAL"

links:
  - type: GitHub
    url: LAYRAGA-OFFICIAL/adminlr
  - type: Download
    url: https://github.com/LAYRAGA-OFFICIAL/adminlr/releases

desktop:
  Desktop Entry:
    Name: ADMINLR
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: adminlr-desktop
    StartupWMClass: ADMINLR
    X-AppImage-Version: 1.0.0
    Comment: ADMINLR Desktop — Standalone Multi-Driver Database Manager by LAYRAGA OFFICIAL
    Categories: Development
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"adminlr-desktop","version":"1.0.0","description":"ADMINLR Desktop — Standalone Multi-Driver Database Manager by LAYRAGA OFFICIAL","author":"Dumkis Julmensir Lay Raga <LAYRAGA OFFICIAL>","license":"MIT","main":"main.js"}
---
