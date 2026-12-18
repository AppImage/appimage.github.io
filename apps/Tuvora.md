---
layout: app

permalink: /Tuvora/
description: "Tuvora IPTV and media player"
license: "GPL-3.0"

icons:
  - Tuvora/icons/512x512/Tuvora.png

screenshots:
  - Tuvora/screenshot.png

authors:
  - name: "paradox-kush"
    url: "https://github.com/paradox-kush"

links:
  - type: GitHub
    url: paradox-kush/TuvoraDesktop
  - type: Download
    url: https://github.com/paradox-kush/TuvoraDesktop/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Tuvora
    Comment: Tuvora IPTV and media player
    Exec: AppRun %u
    Icon: Tuvora
    Terminal: false
    Categories: AudioVideo
    StartupNotify: true
    StartupWMClass: com-nuvio-app-MainKt
    MimeType: x-scheme-handler/tuvora
    X-AppImage-Website: https://tuvora.co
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
    X-AppImage-Glibc-Required: GLIBC_2.17
    X-AppImage-Payload-License: GPL-3.0
---
