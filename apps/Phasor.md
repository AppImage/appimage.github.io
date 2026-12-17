---
layout: app

permalink: /Phasor/
description: "Phasor - Local-first cross-platform multi-agent orchestration workbench"
license: "GPL-3.0"

icons:
  - Phasor/icons/512x512/@phasordesktop.png

screenshots:
  - Phasor/screenshot.png

authors:
  - name: "emo-xiaoyu"
    url: "https://github.com/emo-xiaoyu"

links:
  - type: GitHub
    url: emo-xiaoyu/Phasor
  - type: Download
    url: https://github.com/emo-xiaoyu/Phasor/releases

desktop:
  Desktop Entry:
    Name: Phasor
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: "@phasordesktop"
    StartupWMClass: Phasor
    X-AppImage-Version: 3.0.1
    entry: "[object Object]"
    Comment: Phasor - Local-first cross-platform multi-agent orchestration workbench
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
    X-AppImage-Glibc-Required: GLIBC_2.39
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"@phasor/desktop","version":"3.0.1","license":"GPL-3.0-or-later","description":"Phasor - Local-first cross-platform multi-agent orchestration workbench","author":"Phasor Contributors <dev@phasor.app>","homepage":"https://github.com/emo-xiaoyu/Phasor","main":"./dist/main/index.js"}
---
