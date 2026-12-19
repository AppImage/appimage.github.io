---
layout: app

permalink: /RadeonVI/
description: "Set up, tune and launch the RadeonVI engine on Linux with AMD GPUs"
license: "GPL-3.0-or-later"

icons:
  - RadeonVI/icons/scalable/io.github.andbal23.RadeonVILauncher.svg

screenshots:
  - RadeonVI/screenshot.png

authors:
  - name: "Andbal23"
    url: "https://github.com/Andbal23"

links:
  - type: GitHub
    url: Andbal23/RadeonVI
  - type: Download
    url: https://github.com/Andbal23/RadeonVI/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: RadeonVI Launcher
    Name[hu]: RadeonVI Launcher
    GenericName: Game Launcher
    GenericName[hu]: Játékindító
    Comment: Set up, tune and launch the RadeonVI engine on Linux with AMD GPUs
    Comment[hu]: A RadeonVI motor beállítása, finomhangolása és indítása Linuxon, AMD
      GPU-val
    Exec: radeonvi-launcher %U
    Icon: io.github.andbal23.RadeonVILauncher
    Terminal: false
    Categories: Game
    Keywords: GTA
    StartupWMClass: radeonvi-launcher
    Actions: Play
    X-AppImage-Name: RadeonVI Launcher
    X-AppImage-Version: 0.1.1
  Desktop Action Play:
    Name: Play
    Name[hu]: Játék
    Exec: radeonvi-launcher --play
  Desktop Action Report:
    Name: Create diagnostic report
    Name[hu]: Diagnosztikai jelentés
    Exec: radeonvi-launcher --diagnostics --open
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Andbal23|RadeonVI|latest|RadeonVI-Launcher-x86_64.AppImage.zsync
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
