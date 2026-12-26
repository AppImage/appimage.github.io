---
layout: app

permalink: /Triforge/
description: "Play A Link to the Past from your own copy, with mods and games made by players"
license: "MIT"

icons:
  - Triforge/icons/256x256/io.github.lejiww.triforge.png

screenshots:
  - Triforge/screenshot.png

authors:
  - name: "Lejiww"
    url: "https://github.com/Lejiww"

links:
  - type: GitHub
    url: Lejiww/Triforge
  - type: Download
    url: https://github.com/Lejiww/Triforge/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Triforge
    Comment: Play A Link to the Past from your own copy, with mods and games made by
      players
    Comment[fr]: Jouez à A Link to the Past depuis votre propre copie, avec des mods
      et des jeux faits par des joueurs
    Exec: TriforgeLauncher %F
    MimeType: application/x-triforge-mod
    Icon: io.github.lejiww.triforge
    Categories: Game
    Keywords: mods
    StartupWMClass: TriforgeLauncher
    Terminal: false
    X-AppImage-Version: 1.0.3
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
---
