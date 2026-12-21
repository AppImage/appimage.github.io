---
layout: app

permalink: /VI_Launcher/
description: "Linux desktop launcher for compatibility runtimes"
license: "MPL-2.0"

icons:
  - VI_Launcher/icons/256x256/vi-launcher.png

screenshots:
  - VI_Launcher/screenshot.png

authors:
  - name: "Benflex1"
    url: "https://github.com/Benflex1"

links:
  - type: GitHub
    url: Benflex1/VI-Launcher
  - type: Download
    url: https://github.com/Benflex1/VI-Launcher/releases

desktop:
  Desktop Entry:
    Categories: Game
    Comment: Linux desktop launcher for compatibility runtimes
    Exec: vi-launcher
    StartupWMClass: vi-launcher
    Icon: vi-launcher
    Name: VI Launcher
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
    X-AppImage-Payload-License: MPL-2.0
---
