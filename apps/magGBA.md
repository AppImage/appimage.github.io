---
layout: app

permalink: /magGBA/
description: "Game Boy Advance, Game Boy, Game Boy Color and Mega Duck emulator"
license: "GPL-2.0"

icons:
  - magGBA/icons/256x256/armgba.png

screenshots:
  - magGBA/screenshot.png

authors:
  - name: "Armulation"
    url: "https://github.com/Armulation"

links:
  - type: GitHub
    url: Armulation/magGBA
  - type: Download
    url: https://github.com/Armulation/magGBA/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: armGBA
    Comment: Game Boy Advance, Game Boy, Game Boy Color and Mega Duck emulator
    Exec: armgba %f
    Icon: armgba
    Terminal: false
    Categories: Game
    MimeType: application/x-gba-rom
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
