---
layout: app

permalink: /psx-crash/
description: "PC-native port of Crash Bandicoot, Crash Bandicoot 2 and Crash Bandicoot: Warped"
license: "MIT"

icons:
  - psx-crash/icons/scalable/dev.someoneisworking.crash.svg

screenshots:
  - psx-crash/screenshot.png

authors:
  - name: "SomeoneIsWorking"
    url: "https://github.com/SomeoneIsWorking"

links:
  - type: GitHub
    url: SomeoneIsWorking/psx-crash
  - type: Download
    url: https://github.com/SomeoneIsWorking/psx-crash/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Crash Bandicoot Revamped Collection
    X-OpenSU-BoxArt: psx/Crash Bandicoot (USA)
    X-OpenSU-Games: crash1:psx/Crash Bandicoot (USA)
    X-OpenSU-Label: Revamped
    GenericName: Platform game
    Comment: 'PC-native port of Crash Bandicoot, Crash Bandicoot 2 and Crash Bandicoot:
      Warped'
    Icon: dev.someoneisworking.crash
    Terminal: false
    Categories: Game
    Keywords: Crash
    StartupNotify: true
    X-Psxport-Updates: true
    Exec: crash_port
    X-AppImage-Version: v0.5.1
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|SomeoneIsWorking|psx-crash|latest|Crash_Bandicoot_Revamped_Collection-x86_64.AppImage.zsync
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
