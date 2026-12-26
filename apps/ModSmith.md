---
layout: app

permalink: /ModSmith/
description: "Linux-native mod manager with integrated BodySlide/Outfit Studio and Material Swap for Fallout 4"
license: "GPL-3.0"

icons:
  - ModSmith/icons/256x256/modsmith.png

screenshots:
  - ModSmith/screenshot.png

authors:
  - name: "madmedicnl"
    url: "https://github.com/madmedicnl"

links:
  - type: GitHub
    url: madmedicnl/modsmith
  - type: Download
    url: https://github.com/madmedicnl/modsmith/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: ModSmith
    GenericName: Mod Manager and BodySlide Studio
    Comment: Linux-native mod manager with integrated BodySlide/Outfit Studio and Material
      Swap for Fallout 4
    Exec: studio-gui %u
    Icon: modsmith
    Terminal: false
    Categories: Game
    Keywords: mod
    StartupNotify: true
    StartupWMClass: studio-gui
    MimeType: x-scheme-handler/nxm
    X-AppImage-Version: 2.1.4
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
