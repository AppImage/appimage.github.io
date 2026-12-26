---
layout: app

permalink: /Daphne/
description: "Electron shell: window management, projector display, file save"
license: "GPL-3.0"

icons:
  - Daphne/icons/1024x1024/@oramicsshell.png

screenshots:
  - Daphne/screenshot.png

authors:
  - name: "stuart78"
    url: "https://github.com/stuart78"

links:
  - type: GitHub
    url: stuart78/daphne
  - type: Download
    url: https://github.com/stuart78/daphne/releases

desktop:
  Desktop Entry:
    Name: Daphne
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: "@oramicsshell"
    StartupWMClass: Daphne
    X-AppImage-Version: 0.5.0
    Comment: 'Electron shell: window management, projector display, file save'
    Categories: AudioVideo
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"@oramics/shell","version":"0.5.0","private":true,"description":"Electron shell: window management, projector display, file save","author":"Stuart Smith","main":"main.cjs"}
---
