---
layout: app

permalink: /OpenAntiGrav/
description: "A clean-room reimplementation of Wipeout Pulse, Pure, HD/Fury and 2048, played from your own disc image"
license: "Apache-2.0"

icons:
  - OpenAntiGrav/icons/256x256/oag-game.png

screenshots:
  - OpenAntiGrav/screenshot.png

authors:
  - name: "topaxi"
    url: "https://github.com/topaxi"

links:
  - type: GitHub
    url: topaxi/OpenAntiGrav
  - type: Download
    url: https://github.com/topaxi/OpenAntiGrav/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: OpenAntiGrav
    GenericName: Anti-gravity racer
    Comment: A clean-room reimplementation of Wipeout Pulse, Pure, HD/Fury and 2048,
      played from your own disc image
    Exec: oag-game
    Icon: oag-game
    Terminal: false
    Categories: Game
    Keywords: racing
    X-AppImage-Version: 0.5.0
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
    X-AppImage-Payload-License: Apache-2.0
---
