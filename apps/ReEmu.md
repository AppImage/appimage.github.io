---
layout: app

permalink: /ReEmu/
description: "ReEmu — shell desktop (Tauri v2)"
license: "MIT"

icons:
  - ReEmu/icons/128x128/reemu-desktop.png

screenshots:
  - ReEmu/screenshot.png

authors:
  - name: "Kluis6"
    url: "https://github.com/Kluis6"

links:
  - type: GitHub
    url: Kluis6/reemu
  - type: Download
    url: https://github.com/Kluis6/reemu/releases

desktop:
  Desktop Entry:
    Categories: 
    Comment: ReEmu — shell desktop (Tauri v2)
    Exec: reemu-desktop
    StartupWMClass: reemu-desktop
    Icon: reemu-desktop
    Name: ReEmu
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
    X-AppImage-Payload-License: MIT
---
