---
layout: app

permalink: /Bootible/
description: "The bootible desktop app (Electron) — the player surface for setting up a handheld."
license: "MIT"

icons:
  - Bootible/icons/512x512/bootible.png

screenshots:
  - Bootible/screenshot.png

authors:
  - name: "bootible"
    url: "https://github.com/bootible"

links:
  - type: GitHub
    url: bootible/bootible
  - type: Download
    url: https://github.com/bootible/bootible/releases

desktop:
  Desktop Entry:
    Name: bootible
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: bootible
    StartupWMClass: bootible
    X-AppImage-Version: 2.0.0-alpha.14
    Comment: The bootible desktop app (Electron) — the player surface for setting up
      a handheld.
    Categories: Utility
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"@bootible/app","version":"2.0.0-alpha.14","license":"MIT","author":"Gavin McFall","private":true,"type":"module","description":"The bootible desktop app (Electron) — the player surface for setting up a handheld.","main":"out/main/index.js","dependencies":{"qrcode":"^1.5.4"}}
---
