---
layout: app

permalink: /Svelpix/
description: "Svelpix image optimizer and converter"
license: "Apache-2.0"

icons:
  - Svelpix/icons/scalable/pt.ptrtech.svelpix.svg
screenshots:
- https://raw.githubusercontent.com/sn4k3/Svelpix/main/media/svelpix-desktop-main.png

authors:
  - name: "sn4k3"
    url: "https://github.com/sn4k3"

links:
  - type: GitHub
    url: sn4k3/Svelpix
  - type: Download
    url: https://github.com/sn4k3/Svelpix/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Svelpix
    Comment: Svelpix image optimizer and converter
    Exec: svelpix-desktop %F
    Icon: pt.ptrtech.svelpix
    Terminal: false
    StartupWMClass: pt.ptrtech.svelpix
    Categories: Graphics
    MimeType: image/jpeg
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
    X-AppImage-Payload-License: Apache-2.0
---
