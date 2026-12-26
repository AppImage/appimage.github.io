---
layout: app

permalink: /UC2/
description: "Launcher for the UC2 native static recompilation"
license: "GPL-3.0"

icons:
  - UC2/icons/scalable/uc2-native.svg

screenshots:
  - UC2/screenshot.png

authors:
  - name: "linuxopt"
    url: "https://github.com/linuxopt"

links:
  - type: GitHub
    url: linuxopt/uc2-linux
  - type: Download
    url: https://github.com/linuxopt/uc2-linux/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: UC2 Native
    Comment: Launcher for the UC2 native static recompilation
    Exec: uc2-launcher
    Icon: uc2-native
    Categories: Game
    Terminal: false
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: GPL-3.0
---
