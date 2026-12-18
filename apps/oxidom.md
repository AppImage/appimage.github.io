---
layout: app

permalink: /oxidom/
description: "oxided freedom — a GTK4 Xray client"
license: "MIT"

icons:
  - oxidom/icons/scalable/dev.keepinfov.oxidom.svg

screenshots:
  - oxidom/screenshot.png

authors:
  - name: "keepinfov"
    url: "https://github.com/keepinfov"

links:
  - type: GitHub
    url: keepinfov/oxidom
  - type: Download
    url: https://github.com/keepinfov/oxidom/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: oxidom
    GenericName: Xray Client
    Comment: oxided freedom — a GTK4 Xray client
    Exec: oxidom-gui
    Icon: dev.keepinfov.oxidom
    StartupWMClass: dev.keepinfov.oxidom
    Terminal: false
    Categories: Network
    Keywords: vpn
    StartupNotify: true
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: MIT
---
