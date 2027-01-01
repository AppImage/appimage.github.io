---
layout: app

permalink: /Rekarina/
description: "Builds the game for this PC from your own game files and starts it"
license: "GPL-3.0"

icons:
  - Rekarina/icons/256x256/rekarina.png

screenshots:
  - Rekarina/screenshot.png

authors:
  - name: "hooxielooxie"
    url: "https://github.com/hooxielooxie"

links:
  - type: GitHub
    url: hooxielooxie/Rekarina
  - type: Download
    url: https://github.com/hooxielooxie/Rekarina/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Rekarina
    Comment: Builds the game for this PC from your own game files and starts it
    Exec: AppRun
    Icon: rekarina
    Categories: Game
    Terminal: false
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-3.0
---
