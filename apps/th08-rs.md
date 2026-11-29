---
layout: app

permalink: /th08-rs/
description: "Clean-room reimplementation of Touhou 8: Imperishable Night (needs your own copy of the game)"
license: "GPL-3.0"

icons:
  - th08-rs/icons/256x256/th08.png

screenshots:
  - th08-rs/screenshot.png

authors:
  - name: "kauri-off"
    url: "https://github.com/kauri-off"

links:
  - type: GitHub
    url: kauri-off/th08-rs
  - type: Download
    url: https://github.com/kauri-off/th08-rs/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: TH08
    GenericName: Touhou 8 port
    Comment: 'Clean-room reimplementation of Touhou 8: Imperishable Night (needs your
      own copy of the game)'
    Exec: th08
    Icon: th08
    Terminal: false
    Categories: Game
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|kauri-off|th08-rs|latest|TH08-*-x86_64.AppImage.zsync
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
