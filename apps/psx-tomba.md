---
layout: app

permalink: /psx-tomba/
description: "PC-native port of Tomba! and Tomba! 2: The Evil Swine Return"
license: "MIT"

icons:
  - psx-tomba/icons/scalable/dev.someoneisworking.tomba.svg

screenshots:
  - psx-tomba/screenshot.png

authors:
  - name: "SomeoneIsWorking"
    url: "https://github.com/SomeoneIsWorking"

links:
  - type: GitHub
    url: SomeoneIsWorking/psx-tomba
  - type: Download
    url: https://github.com/SomeoneIsWorking/psx-tomba/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Tomba! Revamped Collection
    X-OpenSU-BoxArt: psx/Tomba! (USA)
    X-OpenSU-Games: tomba1:psx/Tomba! (USA)
    X-OpenSU-Label: Revamped
    GenericName: Platform-adventure game
    Comment: 'PC-native port of Tomba! and Tomba! 2: The Evil Swine Return'
    Icon: dev.someoneisworking.tomba
    Terminal: false
    Categories: Game
    Keywords: Tomba
    StartupNotify: true
    X-Psxport-Updates: true
    Exec: tomba2_port
    X-AppImage-Version: v0.4.5
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|SomeoneIsWorking|psx-tomba|latest|Tomba__Revamped_Collection-x86_64.AppImage.zsync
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
