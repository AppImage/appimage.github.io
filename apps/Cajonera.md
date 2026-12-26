---
layout: app

permalink: /Cajonera/
description: "A fast, lightweight and modern native file manager built with Rust and Rune."
license: "MIT"

icons:
  - Cajonera/icons/scalable/cajonera.svg

screenshots:
  - Cajonera/screenshot.png

authors:
  - name: "javicordero"
    url: "https://github.com/javicordero"

links:
  - type: GitHub
    url: javicordero/cajonera
  - type: Download
    url: https://github.com/javicordero/cajonera/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Cajonera
    Name[es]: Cajonera
    GenericName: File Manager
    GenericName[es]: Gestor de archivos
    Comment: A fast, lightweight and modern native file manager built with Rust and
      Rune.
    Comment[es]: Un gestor de archivos nativo, moderno, rápido y ligero, creado con
      Rust y Rune.
    Exec: cajonera %f
    Icon: cajonera
    Terminal: false
    Categories: System
    MimeType: inode/directory
    Keywords: files
    Keywords[es]: archivos
    StartupNotify: true
    X-AppImage-Homepage: https://github.com/javicordero/cajonera
    X-AppImage-Name: Cajonera
    X-AppImage-Version: 0.5.5
    X-AppImage-Arch: x86_64
    X-AppImage-UpdateURL: https://github.com/javicordero/cajonera
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|javicordero|cajonera|latest|Cajonera-*-x86_64.AppImage.zsync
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
