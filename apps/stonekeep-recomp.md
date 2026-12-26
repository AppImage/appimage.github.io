---
layout: app

permalink: /stonekeep-recomp/
description: "Native recompilation of Stonekeep (bring your own game files)"
license: "MIT"

icons:
  - stonekeep-recomp/icons/256x256/stonekeep-recompiled.png

screenshots:
  - stonekeep-recomp/screenshot.png

authors:
  - name: "saulob"
    url: "https://github.com/saulob"

links:
  - type: GitHub
    url: saulob/stonekeep-recomp
  - type: Download
    url: https://github.com/saulob/stonekeep-recomp/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Stonekeep Recompiled
    Comment: Native recompilation of Stonekeep (bring your own game files)
    Exec: AppRun
    Icon: stonekeep-recompiled
    Categories: Game
    Terminal: false
    StartupWMClass: stonekeep-recompiled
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
    X-AppImage-Payload-License: MIT
---
