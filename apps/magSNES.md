---
layout: app

permalink: /magSNES/
description: "Super Nintendo, Satellaview, Sufami Turbo and Super Game Boy emulator"
license: "GPL-2.0"

icons:
  - magSNES/icons/256x256/armsnes.png

screenshots:
  - magSNES/screenshot.png

authors:
  - name: "Armulation"
    url: "https://github.com/Armulation"

links:
  - type: GitHub
    url: Armulation/magSNES
  - type: Download
    url: https://github.com/Armulation/magSNES/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: armSNES
    Comment: Super Nintendo, Satellaview, Sufami Turbo and Super Game Boy emulator
    Exec: armsnes %f
    Icon: armsnes
    Terminal: false
    Categories: Game
    MimeType: application/vnd.nintendo.snes.rom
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
