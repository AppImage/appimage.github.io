---
layout: app

permalink: /Zeptar/
description: "Shadow Tower (PS1) as a native PC game"
license: "MIT"

icons:
  - Zeptar/icons/scalable/zeptar.svg

screenshots:
  - Zeptar/screenshot.png

authors:
  - name: "verdite-project"
    url: "https://github.com/verdite-project"

links:
  - type: GitHub
    url: verdite-project/zeptar
  - type: Download
    url: https://github.com/verdite-project/zeptar/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Zeptar
    Comment: Shadow Tower (PS1) as a native PC game
    Exec: zeptar-launcher
    Icon: zeptar
    Categories: Game
    Terminal: false
    Actions: launcher
  Desktop Action launcher:
    Name: Zeptar launcher (disc, data folder, updates)
    Exec: zeptar-launcher --launcher
    X-AppImage-Version: 0.1.0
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
