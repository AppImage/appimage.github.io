---
layout: app

permalink: /pawse-music/
description: "Pawse for Mac, Windows and Linux"
license: "GPL-3.0"

icons:
  - pawse-music/icons/128x128/pawse.png

screenshots:
  - pawse-music/screenshot.png

authors:
  - name: "thenetaji"
    url: "https://github.com/thenetaji"

links:
  - type: GitHub
    url: thenetaji/pawse-music
  - type: Download
    url: https://github.com/thenetaji/pawse-music/releases

desktop:
  Desktop Entry:
    Name: Pawse
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: pawse
    StartupWMClass: pawse
    X-AppImage-Version: 1.17.9
    Comment: Pawse for Mac, Windows and Linux
    Categories: Audio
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

electron: {"name":"pawse-desktop","productName":"Pawse","version":"1.17.9","private":true,"description":"Pawse for Mac, Windows and Linux","author":"thenetaji","license":"GPL-3.0-or-later","homepage":"https://github.com/thenetaji/pawse-music","type":"module","main":"src/main.mjs","desktopName":"pawse.desktop","repository":{"type":"git","url":"https://github.com/thenetaji/pawse-music.git"},"dependencies":{"electron-updater":"^6.8.11"}}
---
