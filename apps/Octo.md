---
layout: app

permalink: /Octo/
description: "A music player for Subsonic, Navidrome and Octo servers"
license: "GPL-3.0"

icons:
  - Octo/icons/512x512/octo.png

screenshots:
  - Octo/screenshot.png

authors:
  - name: "winters27"
    url: "https://github.com/winters27"

links:
  - type: GitHub
    url: winters27/octo
  - type: Download
    url: https://github.com/winters27/octo/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Octo
    GenericName: Music Player
    Comment: A music player for Subsonic, Navidrome and Octo servers
    Exec: Octo %U
    Icon: octo
    Terminal: false
    Categories: AudioVideo
    Keywords: music
    MimeType: audio/mpeg
    StartupWMClass: app-winters-octo-desktop-MainKt
    X-AppImage-Version: 1.15.1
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
