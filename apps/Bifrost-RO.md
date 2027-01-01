---
layout: app

permalink: /Bifrost-RO/
description: "Bifrost’s desktop setup app: checks Docker, finds Ragnarok Online, starts the host and shows the Play and Friends links."
license: "GPL-3.0"

icons:
  - Bifrost-RO/icons/512x512/bifrost-launcher.png

screenshots:
  - Bifrost-RO/screenshot.png

authors:
  - name: "LemonMantis5571"
    url: "https://github.com/LemonMantis5571"

links:
  - type: GitHub
    url: LemonMantis5571/Bifrost-RO
  - type: Download
    url: https://github.com/LemonMantis5571/Bifrost-RO/releases

desktop:
  Desktop Entry:
    Name: Bifrost
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: bifrost-launcher
    StartupWMClass: Bifrost
    X-AppImage-Version: 0.11.13
    Comment: 'Bifrost’s desktop setup app: checks Docker, finds Ragnarok Online, starts
      the host and shows the Play and Friends links.'
    Categories: Game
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

electron: {"name":"bifrost-launcher","productName":"Bifrost","version":"0.11.13","private":true,"license":"GPL-3.0-only","description":"Bifrost's desktop setup app: checks Docker, finds Ragnarok Online, starts the host and shows the Play and Friends links.","author":"Bifrost","homepage":"https://github.com/LemonMantis5571/Bifrost-RO","main":"out/main/index.js","dependencies":{"electron-updater":"^6.8.11"}}
---
