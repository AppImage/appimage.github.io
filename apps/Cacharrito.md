---
layout: app

permalink: /Cacharrito/
description: "Native terminal emulator built with Rust and Rune"
license: "MIT"

icons:
  - Cacharrito/icons/scalable/io.github.javicordero.Cacharrito.svg

screenshots:
  - Cacharrito/screenshot.png

authors:
  - name: "javicordero"
    url: "https://github.com/javicordero"

links:
  - type: GitHub
    url: javicordero/cacharrito
  - type: Download
    url: https://github.com/javicordero/cacharrito/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Cacharrito
    Name[es]: Cacharrito
    GenericName: Terminal Emulator
    GenericName[es]: Emulador de terminal
    Comment: Native terminal emulator built with Rust and Rune
    Comment[es]: Emulador de terminal nativo escrito en Rust con Rune
    Exec: cacharrito
    Icon: io.github.javicordero.Cacharrito
    Terminal: false
    Categories: System
    Keywords: terminal
    Keywords[es]: terminal
    StartupNotify: true
    StartupWMClass: io.github.javicordero.Cacharrito
    Actions: NewWindow
  Desktop Action NewWindow:
    Name: New Window
    Name[es]: Nueva ventana
    Exec: cacharrito
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|javicordero|cacharrito|latest|Cacharrito-*-x86_64.AppImage.zsync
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
