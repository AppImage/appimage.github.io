---
layout: app

permalink: /Mukyu_Launcher/
description: "A multi-purpose Touhou launcher for Linux"
license: "AGPL-3.0-or-later"

icons:
  - Mukyu_Launcher/icons/256x256/mukyulauncher.png

screenshots:
  - Mukyu_Launcher/screenshot.png

authors:
  - name: "Lyrilika"
    url: "https://github.com/Lyrilika"

links:
  - type: GitHub
    url: Lyrilika/mukyu-launcher
  - type: Download
    url: https://github.com/Lyrilika/mukyu-launcher/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Mukyu Launcher
    Comment: A multi-purpose Touhou launcher for Linux
    Exec: AppRun
    Icon: mukyulauncher
    Categories: Game
    Terminal: false
    StartupWMClass: mukyulauncher
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Lyrilika|mukyu-launcher|latest|Mukyu_Launcher-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: AGPL-3.0
---
