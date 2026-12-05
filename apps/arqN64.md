---
layout: app

permalink: /arqN64/
description: "Nintendo 64 emulator"
license: "GPL-2.0"

icons:
  - arqN64/icons/256x256/armn64.png

screenshots:
  - arqN64/screenshot.png

authors:
  - name: "Arqulation"
    url: "https://github.com/Arqulation"

links:
  - type: GitHub
    url: Arqulation/arqN64
  - type: Download
    url: https://github.com/Arqulation/arqN64/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: armN64
    Comment: Nintendo 64 emulator
    Exec: armn64 %f
    Icon: armn64
    Terminal: false
    Categories: Game
    MimeType: application/x-n64-rom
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
    X-AppImage-Glibc-Required: GLIBC_2.29
    X-AppImage-Payload-License: GPL-2.0
---
