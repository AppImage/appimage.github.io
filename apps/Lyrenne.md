---
layout: app

permalink: /Lyrenne/
description: "YouTube Music player for your desktop"
license: "GPL-3.0"

icons:
  - Lyrenne/icons/512x512/lyrenne.png

screenshots:
  - Lyrenne/screenshot.png

authors:
  - name: "Doctordefector"
    url: "https://github.com/Doctordefector"

links:
  - type: GitHub
    url: Doctordefector/Lyrenne
  - type: Download
    url: https://github.com/Doctordefector/Lyrenne/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Lyrenne
    GenericName: Music Player
    Comment: YouTube Music player for your desktop
    Exec: lyrenne %U
    Icon: lyrenne
    Terminal: false
    Categories: AudioVideo
    Keywords: music
    StartupWMClass: com-lyrenne-desktop-MainKt
    X-AppImage-Version: 2.27.7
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
