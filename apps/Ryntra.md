---
layout: app

permalink: /Ryntra/
description: "Unofficial Modrinth dashboard"
license: "GPL-3.0"

icons:
  - Ryntra/icons/128x128/ryntra.png

screenshots:
  - Ryntra/screenshot.png

authors:
  - name: "Ryntra-App"
    url: "https://github.com/Ryntra-App"

links:
  - type: GitHub
    url: Ryntra-App/Ryntra
  - type: Download
    url: https://github.com/Ryntra-App/Ryntra/releases

desktop:
  Desktop Entry:
    Name: ryntra
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: ryntra
    StartupWMClass: com-ryntra-desktop-MainKt
    X-AppImage-Version: 3.6.0
    MimeType: x-scheme-handler/ryntra
    Comment: Unofficial Modrinth dashboard
    Categories: Network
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: GPL-3.0
---
