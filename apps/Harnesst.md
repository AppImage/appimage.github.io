---
layout: app

permalink: /Harnesst/
description: "Harnesst for macOS, Windows and Linux"
license: "AGPL-3.0"

icons:
  - Harnesst/icons/1024x1024/harnesst-desktop.png

screenshots:
  - Harnesst/screenshot.png

authors:
  - name: "jr-k"
    url: "https://github.com/jr-k"

links:
  - type: GitHub
    url: jr-k/harnesst
  - type: Download
    url: https://github.com/jr-k/harnesst/releases

desktop:
  Desktop Entry:
    Name: Harnesst
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: harnesst-desktop
    StartupWMClass: Harnesst
    X-AppImage-Version: 2026.12.6
    Comment: Harnesst for macOS, Windows and Linux
    Categories: Office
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
    X-AppImage-Glibc-Required: GLIBC_2.36
    X-AppImage-Payload-License: AGPL-3.0

electron: {"name":"harnesst-desktop","productName":"Harnesst","version":"2026.12.6","description":"Harnesst for macOS, Windows and Linux","license":"AGPL-3.0-or-later","private":true,"author":{"name":"Harnesst","email":"hello@harnesst.app"},"homepage":"https://github.com/jr-k/harnesst","main":"out/main.js","dependencies":{"electron-updater":"^6.8.11"}}
---
