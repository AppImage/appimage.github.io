---
layout: app

permalink: /LiveSub/
description: "Real-time bilingual live caption server"
license: "MIT"

icons:
  - LiveSub/icons/512x512/livesub.png

screenshots:
  - LiveSub/screenshot.png

authors:
  - name: "nexustar"
    url: "https://github.com/nexustar"

links:
  - type: GitHub
    url: nexustar/livesub
  - type: Download
    url: https://github.com/nexustar/livesub/releases

desktop:
  Desktop Entry:
    Name: LiveSub
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: livesub
    StartupWMClass: LiveSub
    X-AppImage-Version: 0.6.0
    Comment: Real-time bilingual live caption server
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
    X-AppImage-Glibc-Required: GLIBC_2.27
    X-AppImage-Payload-License: MIT
---
