---
layout: app

permalink: /psx-spyro/
description: "PC-native port of Spyro the Dragon, Spyro 2: Ripto's Rage! and Spyro: Year of the Dragon"
license: "MIT"

icons:
  - psx-spyro/icons/scalable/dev.someoneisworking.spyro.svg

screenshots:
  - psx-spyro/screenshot.png

authors:
  - name: "SomeoneIsWorking"
    url: "https://github.com/SomeoneIsWorking"

links:
  - type: GitHub
    url: SomeoneIsWorking/psx-spyro
  - type: Download
    url: https://github.com/SomeoneIsWorking/psx-spyro/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Spyro Revamped Collection
    X-OpenSU-BoxArt: psx/Spyro the Dragon (USA)
    GenericName: Platform game
    Comment: 'PC-native port of Spyro the Dragon, Spyro 2: Ripto''s Rage! and Spyro:
      Year of the Dragon'
    Icon: dev.someoneisworking.spyro
    Terminal: false
    Categories: Game
    Keywords: Spyro
    StartupNotify: true
    Exec: spyro_port
    X-AppImage-Version: v0.3.0
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|SomeoneIsWorking|psx-spyro|latest|Spyro_Revamped_Collection-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: MIT
---
