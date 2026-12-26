---
layout: app

permalink: /gowc-pc/
description: "God of War Collection launcher"
license: "LicenseRef-proprietary"

icons:
  - gowc-pc/icons/256x256/io.github.supermedo.gowc_pc.png

screenshots:
  - gowc-pc/screenshot.png

authors:
  - name: "Supermedo"
    url: "https://github.com/Supermedo"

links:
  - type: GitHub
    url: Supermedo/gowc-pc
  - type: Download
    url: https://github.com/Supermedo/gowc-pc/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: God of War Collection
    GenericName: Game Launcher
    Comment: God of War Collection launcher
    Exec: gowc-launcher
    Icon: io.github.supermedo.gowc_pc
    Categories: Game
    Keywords: God of War
    StartupNotify: true
    StartupWMClass: io.github.supermedo.gowc_pc
    Terminal: false
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Supermedo|gowc-pc|latest|God_of_War_Collection-*x86_64.AppImage.zsync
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
