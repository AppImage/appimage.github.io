---
layout: app

permalink: /faceship-ps5/
description: "Builds FaceShip for a PS5 from your own copy of the game"
license: "GPL-3.0"

icons:
  - faceship-ps5/icons/512x512/faceship-ps5.png

screenshots:
  - faceship-ps5/screenshot.png

authors:
  - name: "ayanemran"
    url: "https://github.com/ayanemran"

links:
  - type: GitHub
    url: ayanemran/faceship-ps5
  - type: Download
    url: https://github.com/ayanemran/faceship-ps5/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: FaceShip for PS5
    Comment: Builds FaceShip for a PS5 from your own copy of the game
    Exec: AppRun
    Icon: faceship-ps5
    Categories: Game
    Terminal: false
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
