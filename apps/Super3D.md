---
layout: app

permalink: /Super3D/
description: "Super Mario 3D World + Bowser's Fury, recompiled for PC (bring your own game files)"

icons:
  - Super3D/icons/512x512/super3d.png

screenshots:
  - Super3D/screenshot.png

authors:
  - name: "vfjoo888"
    url: "https://github.com/vfjoo888"

links:
  - type: GitHub
    url: vfjoo888/Super3D
  - type: Download
    url: https://github.com/vfjoo888/Super3D/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Super3D
    Comment: Super Mario 3D World + Bowser's Fury, recompiled for PC (bring your own
      game files)
    Exec: Super3D
    Icon: super3d
    Categories: Game
    Terminal: false
    Actions: Configuration
  Desktop Action Configuration:
    Name: Super3D Launcher
    Exec: Super3D --config
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
---
