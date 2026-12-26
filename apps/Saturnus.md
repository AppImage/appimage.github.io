---
layout: app

permalink: /Saturnus/
description: "Emulator of the HP 48SX, 48GX, 49G, 38G, 39G, 40G, 42S, 27S, 17BII, 17B, 28S and 19BII calculators, with file transfer"

icons:
  - Saturnus/icons/128x128/saturnus-app.png

screenshots:
  - Saturnus/screenshot.png

authors:
  - name: "ractive"
    url: "https://github.com/ractive"

links:
  - type: GitHub
    url: ractive/saturnus
  - type: Download
    url: https://github.com/ractive/saturnus/releases

desktop:
  Desktop Entry:
    Categories: Education
    Comment: Emulator of the HP 48SX, 48GX, 49G, 38G, 39G, 40G, 42S, 27S, 17BII, 17B,
      28S and 19BII calculators, with file transfer
    Exec: saturnus-app
    StartupWMClass: saturnus-app
    Icon: saturnus-app
    Name: Saturnus
    Terminal: false
    Type: Application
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
