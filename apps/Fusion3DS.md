---
layout: app

permalink: /Fusion3DS/
description: "Nintendo 3DS video game console emulator"
license: "GPL-3.0"

icons:
  - Fusion3DS/icons/512x512/app.fusion3ds.Fusion3DS.png

screenshots:
  - Fusion3DS/screenshot.png

authors:
  - name: "LinkFarore"
    url: "https://github.com/LinkFarore"

links:
  - type: GitHub
    url: LinkFarore/Fusion3DS
  - type: Download
    url: https://github.com/LinkFarore/Fusion3DS/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: Fusion3DS
    GenericName: 3DS Emulator
    GenericName[fr]: Émulateur 3DS
    Comment: Nintendo 3DS video game console emulator
    Comment[fr]: Émulateur de console de jeu Nintendo 3DS
    Icon: app.fusion3ds.Fusion3DS
    TryExec: fusion3ds
    Exec: fusion3ds %f
    Categories: Game
    MimeType: application/x-ctr-3dsx
    Keywords: 3DS
    StartupWMClass: app.fusion3ds.Fusion3DS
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
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: GPL-3.0
---
