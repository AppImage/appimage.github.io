---
layout: app

permalink: /Lataris/
description: "Lataris node and wallet"
license: "MIT"

icons:
  - Lataris/icons/128x128/lataris-desktop.png

screenshots:
  - Lataris/screenshot.png

authors:
  - name: "lataris-network"
    url: "https://github.com/lataris-network"

links:
  - type: GitHub
    url: lataris-network/lataris
  - type: Download
    url: https://github.com/lataris-network/lataris/releases

desktop:
  Desktop Entry:
    Categories: Office
    Comment: Lataris node and wallet
    Exec: lataris-desktop %U
    StartupWMClass: lataris-desktop
    Icon: lataris-desktop
    Name: Lataris
    Terminal: false
    Type: Application
    MimeType: x-scheme-handler/lataris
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
