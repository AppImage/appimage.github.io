---
layout: app

permalink: /psx-crash-team-racing/
description: "PC-native port of CTR: Crash Team Racing"
license: "MIT"

icons:
  - psx-crash-team-racing/icons/scalable/dev.someoneisworking.ctr.svg

screenshots:
  - psx-crash-team-racing/screenshot.png

authors:
  - name: "SomeoneIsWorking"
    url: "https://github.com/SomeoneIsWorking"

links:
  - type: GitHub
    url: SomeoneIsWorking/psx-crash-team-racing
  - type: Download
    url: https://github.com/SomeoneIsWorking/psx-crash-team-racing/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: 'CTR: Crash Team Racing Revamped'
    X-OpenSU-BoxArt: psx/CTR - Crash Team Racing (USA)
    X-OpenSU-Label: Revamped
    GenericName: Racing game
    Comment: 'PC-native port of CTR: Crash Team Racing'
    Icon: dev.someoneisworking.ctr
    Terminal: false
    Categories: Game
    Keywords: Crash
    StartupNotify: true
    X-Psxport-Updates: true
    Exec: ctr_port
    X-AppImage-Version: v0.5.3
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|SomeoneIsWorking|psx-crash-team-racing|latest|CTR__Crash_Team_Racing_Revamped-x86_64.AppImage.zsync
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
