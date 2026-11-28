---
layout: app

permalink: /Cubic_Heroes/
description: "3D Dot Game Heroes Recomp: native PC port of the PS3 version (static recompilation)"
license: "GPL-3.0"

icons:
  - Cubic_Heroes/icons/256x256/cubicheroes.png

screenshots:
  - Cubic_Heroes/screenshot.png

authors:
  - name: "irnutsmurt"
    url: "https://github.com/irnutsmurt"

links:
  - type: GitHub
    url: irnutsmurt/Cubic.Heroes
  - type: Download
    url: https://github.com/irnutsmurt/Cubic.Heroes/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Cubic.Heroes
    Comment: '3D Dot Game Heroes Recomp: native PC port of the PS3 version (static recompilation)'
    Exec: CubicHeroes
    Icon: cubicheroes
    Terminal: false
    Categories: Game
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
    X-AppImage-Glibc-Required: GLIBC_2.30
    X-AppImage-Payload-License: GPL-3.0
---
