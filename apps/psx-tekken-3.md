---
layout: app

permalink: /psx-tekken-3/
description: "PC-native port of Tekken 3"
license: "MIT"

icons:
  - psx-tekken-3/icons/scalable/dev.someoneisworking.tekken3.svg

screenshots:
  - psx-tekken-3/screenshot.png

authors:
  - name: "SomeoneIsWorking"
    url: "https://github.com/SomeoneIsWorking"

links:
  - type: GitHub
    url: SomeoneIsWorking/psx-tekken-3
  - type: Download
    url: https://github.com/SomeoneIsWorking/psx-tekken-3/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Tekken 3 Revamped
    X-OpenSU-BoxArt: psx/Tekken 3 (USA)
    GenericName: Fighting game
    Comment: PC-native port of Tekken 3
    Icon: dev.someoneisworking.tekken3
    Terminal: false
    Categories: Game
    Keywords: Tekken
    StartupNotify: true
    Exec: tekken3_port
    X-AppImage-Version: v0.3.0
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|SomeoneIsWorking|psx-tekken-3|latest|Tekken_3_Revamped-*-x86_64.AppImage.zsync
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
