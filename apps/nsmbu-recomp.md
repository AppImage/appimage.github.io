---
layout: app

permalink: /nsmbu-recomp/
description: "New Super Mario Bros. U (native PC port); the first start prepares the game from your own disc dump"
license: "MPL-2.0"

icons:
  - nsmbu-recomp/icons/192x192/nsmbu.png

screenshots:
  - nsmbu-recomp/screenshot.png

authors:
  - name: "nsmbu-recomp"
    url: "https://github.com/nsmbu-recomp"

links:
  - type: GitHub
    url: nsmbu-recomp/nsmbu-recomp
  - type: Download
    url: https://github.com/nsmbu-recomp/nsmbu-recomp/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: NSMBU
    Comment: New Super Mario Bros. U (native PC port)
    Exec: nsmbu-launcher
    Icon: nsmbu
    Categories: Game
    Terminal: false
    Actions: setup
    X-AppImage-Version: v0.12.0
  Desktop Action setup:
    Name: Setup (repair, update, change the game)
    Exec: nsmbu-launcher --setup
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
    X-AppImage-Payload-License: MPL-2.0
---
