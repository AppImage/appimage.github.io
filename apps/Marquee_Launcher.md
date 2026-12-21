---
layout: app

permalink: /Marquee_Launcher/
description: "Browse and launch games with a controller or keyboard"
license: "GPL-3.0-only"

icons:
  - Marquee_Launcher/icons/128x128/app.marqueelauncher.MarqueeLauncher.png

screenshots:
  - Marquee_Launcher/screenshot.png

authors:
  - name: "OffbeatDX"
    url: "https://github.com/OffbeatDX"

links:
  - type: GitHub
    url: OffbeatDX/MarqueeLauncher
  - type: Download
    url: https://github.com/OffbeatDX/MarqueeLauncher/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Marquee Launcher
    GenericName: Game Launcher
    Comment: Browse and launch games with a controller or keyboard
    Exec: MarqueeLauncher
    Icon: app.marqueelauncher.MarqueeLauncher
    Terminal: false
    Categories: Game
    Keywords: arcade
    StartupNotify: true
    StartupWMClass: app.marqueelauncher.MarqueeLauncher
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
    X-AppImage-Payload-License: GPL-3.0
---
