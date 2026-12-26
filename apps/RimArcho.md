---
layout: app

permalink: /RimArcho/
description: "RimWorld launcher and Mod manager"
license: "MIT"

icons:
  - RimArcho/icons/256x256/rimarcho.png

screenshots:
  - RimArcho/screenshot.png

authors:
  - name: "ToumanLin"
    url: "https://github.com/ToumanLin"

links:
  - type: GitHub
    url: ToumanLin/RimArcho
  - type: Download
    url: https://github.com/ToumanLin/RimArcho/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: RimArcho
    GenericName: RimWorld Mod manager
    Comment: RimWorld launcher and Mod manager
    Exec: rimarcho
    Icon: rimarcho
    Terminal: false
    Categories: Game
    Keywords: RimWorld
    StartupWMClass: rimarcho
    X-AppImage-Version: 1.1.11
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
    X-AppImage-Payload-License: MIT
---
