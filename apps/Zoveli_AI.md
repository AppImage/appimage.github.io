---
layout: app

permalink: /Zoveli_AI/
description: "Zoveli desktop shell (Electron): spawns the local web server and opens it in a window"
license: "MIT"

icons:
  - Zoveli_AI/icons/512x512/zoveli.png

screenshots:
  - Zoveli_AI/screenshot.png

authors:
  - name: "blessandy9104-hue"
    url: "https://github.com/blessandy9104-hue"

links:
  - type: GitHub
    url: blessandy9104-hue/zoveli-ai
  - type: Download
    url: https://github.com/blessandy9104-hue/zoveli-ai/releases

desktop:
  Desktop Entry:
    Name: Zoveli
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: zoveli
    StartupWMClass: Zoveli
    X-AppImage-Version: 0.1.8
    Comment: 'Zoveli desktop shell (Electron): spawns the local web server and opens
      it in a window'
    Categories: Utility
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT
---
