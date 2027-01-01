---
layout: app

permalink: /Blodo/
description: "Look at your files, find them and move them around"
license: "MIT"

icons:
  - Blodo/icons/scalable/blodo.svg

screenshots:
  - Blodo/screenshot.png

authors:
  - name: "sogik"
    url: "https://github.com/sogik"

links:
  - type: GitHub
    url: sogik/blodo
  - type: Download
    url: https://github.com/sogik/blodo/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Blodo
    GenericName: File Manager
    GenericName[es]: Gestor de archivos
    Comment: Look at your files, find them and move them around
    Comment[es]: Mira tus archivos, búscalos y muévelos
    Keywords: files
    Keywords[es]: archivos
    Exec: blodo %f
    Icon: blodo
    Categories: System
    MimeType: inode/directory
    StartupWMClass: blodo
    StartupNotify: false
    X-AppImage-Version: v0.2.0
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT
---
