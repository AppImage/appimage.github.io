---
layout: app

permalink: /Silux/
description: "Qué hardware tienes y qué está haciendo ahora mismo"
license: "GPL-3.0"

icons:
  - Silux/icons/scalable/silux.svg

screenshots:
  - Silux/screenshot.png

authors:
  - name: "rcv11x"
    url: "https://github.com/rcv11x"

links:
  - type: GitHub
    url: rcv11x/silux
  - type: Download
    url: https://github.com/rcv11x/silux/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.4
    Name: Silux
    Name[en]: Silux
    GenericName: Información y sensores del equipo
    GenericName[en]: Hardware information and sensors
    Comment: Qué hardware tienes y qué está haciendo ahora mismo
    Comment[en]: What hardware you have and what it is doing right now
    Exec: silux
    TryExec: silux
    Icon: silux
    Terminal: false
    Categories: System
    Keywords: hardware
    StartupNotify: true
    StartupWMClass: silux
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
