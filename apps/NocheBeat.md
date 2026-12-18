---
layout: app

permalink: /NocheBeat/
description: "Reproductor de música local"
license: "GPL-3.0-only"

icons:
  - NocheBeat/icons/scalable/io.github.ronnypro1.NocheBeat.svg
screenshots:
- https://raw.githubusercontent.com/ronnypro1/nochebeat/main/docs/canciones.png

authors:
  - name: "ronnypro1"
    url: "https://github.com/ronnypro1"

links:
  - type: GitHub
    url: ronnypro1/nochebeat
  - type: Download
    url: https://github.com/ronnypro1/nochebeat/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: NocheBeat
    Comment: Reproductor de música local
    Comment[en]: Local music player
    Exec: nochebeat
    Icon: io.github.ronnypro1.NocheBeat
    Terminal: false
    Categories: AudioVideo
    Keywords: música
    Keywords[en]: music
    StartupWMClass: nochebeat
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
