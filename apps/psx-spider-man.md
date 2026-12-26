---
layout: app

permalink: /psx-spider-man/
description: "PC-native port of Spider-Man and Spider-Man 2: Enter Electro"
license: "MIT"

icons:
  - psx-spider-man/icons/scalable/dev.someoneisworking.spiderman.svg

screenshots:
  - psx-spider-man/screenshot.png

authors:
  - name: "SomeoneIsWorking"
    url: "https://github.com/SomeoneIsWorking"

links:
  - type: GitHub
    url: SomeoneIsWorking/psx-spider-man
  - type: Download
    url: https://github.com/SomeoneIsWorking/psx-spider-man/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Spider-Man Revamped Collection
    X-OpenSU-BoxArt: psx/Spider-Man (USA)
    GenericName: Action-adventure game
    Comment: 'PC-native port of Spider-Man and Spider-Man 2: Enter Electro'
    Icon: dev.someoneisworking.spiderman
    Terminal: false
    Categories: Game
    Keywords: Spider-Man
    StartupNotify: true
    Exec: spiderman_port
    X-AppImage-Version: v0.4.2
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|SomeoneIsWorking|psx-spider-man|latest|Spider-Man_Revamped_Collection-*-x86_64.AppImage.zsync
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
