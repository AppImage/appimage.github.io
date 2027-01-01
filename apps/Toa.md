---
layout: app

permalink: /Toa/
description: "Play local music files"
license: "GPL-3.0"

icons:
  - Toa/icons/scalable/toa.svg

screenshots:
  - Toa/screenshot.png

authors:
  - name: "LimbatusDev"
    url: "https://github.com/LimbatusDev"

links:
  - type: GitHub
    url: LimbatusDev/toa-player
  - type: Download
    url: https://github.com/LimbatusDev/toa-player/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Toa
    GenericName: Music Player
    GenericName[es]: Reproductor de música
    Comment: Play local music files
    Comment[es]: Reproduce archivos de música locales
    Exec: toa -- %F
    MimeType: audio/mpeg
    Icon: toa
    Terminal: false
    Categories: AudioVideo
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
    X-AppImage-Payload-License: GPL-3.0
---
