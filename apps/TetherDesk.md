---
layout: app

permalink: /TetherDesk/
description: "Zero-relay-cost encrypted P2P mesh for direct RustDesk & SSH/IDE remote dev"
license: "MIT"

icons:
  - TetherDesk/icons/128x128/tether-desktop.png

screenshots:
  - TetherDesk/screenshot.png

authors:
  - name: "1PengYuyan1"
    url: "https://github.com/1PengYuyan1"

links:
  - type: GitHub
    url: 1PengYuyan1/TetherDesk
  - type: Download
    url: https://github.com/1PengYuyan1/TetherDesk/releases

desktop:
  Desktop Entry:
    Categories: Utility
    Comment: Zero-relay-cost encrypted P2P mesh for direct RustDesk & SSH/IDE remote
      dev
    Exec: tether-desktop
    StartupWMClass: tether-desktop
    Icon: tether-desktop
    Name: TetherDesk
    Terminal: false
    Type: Application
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
