---
layout: app

permalink: /Neo_Geo_Launcher/
description: "Runs Neo Geo CD and cartridge games as statically recompiled native code"

icons:
  - Neo_Geo_Launcher/icons/256x256/neogeo-launcher.png

screenshots:
  - Neo_Geo_Launcher/screenshot.png

authors:
  - name: "vornoff"
    url: "https://github.com/vornoff"

links:
  - type: GitHub
    url: vornoff/neogeo-launcher
  - type: Download
    url: https://github.com/vornoff/neogeo-launcher/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Neo Geo Launcher
    Comment: Runs Neo Geo CD and cartridge games as statically recompiled native code
    Exec: neogeo-launcher
    Icon: neogeo-launcher
    Categories: Game
    Terminal: false
    X-AppImage-Version: 0.18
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
---
