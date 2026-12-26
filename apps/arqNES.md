---
layout: app

permalink: /arqNES/
description: "NES and Famicom Disk System emulator"
license: "GPL-2.0"

icons:
  - arqNES/icons/256x256/arq_nes.png

screenshots:
  - arqNES/screenshot.png

authors:
  - name: "Arqulation"
    url: "https://github.com/Arqulation"

links:
  - type: GitHub
    url: Arqulation/arqNES
  - type: Download
    url: https://github.com/Arqulation/arqNES/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: arqNES
    Comment: NES and Famicom Disk System emulator
    Exec: arq_nes %f
    Icon: arq_nes
    Terminal: false
    Categories: Game
    MimeType: application/x-nes-rom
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
