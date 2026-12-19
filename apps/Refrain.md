---
layout: app

permalink: /Refrain/
description: "Local-first music library and player"
license: "MIT"

icons:
  - Refrain/icons/scalable/refrain.svg
screenshots:
- https://raw.githubusercontent.com/Drewlius/refrain/main/data/refrain-albums.png

authors:
  - name: "Drewlius"
    url: "https://github.com/Drewlius"

links:
  - type: GitHub
    url: Drewlius/refrain
  - type: Download
    url: https://github.com/Drewlius/refrain/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Refrain
    GenericName: Music Player
    Comment: Local-first music library and player
    Exec: refrain %U
    Icon: refrain
    Terminal: false
    Categories: AudioVideo
    MimeType: audio/mpeg
    Keywords: music
    StartupWMClass: refrain
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Drewlius|refrain|latest|Refrain-*x86_64.AppImage.zsync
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
