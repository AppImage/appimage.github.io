---
layout: app

permalink: /Horizon_Launcher/
description: "Install, prepare and play Horizon, Minecraft: Java Edition rewritten in Rust"
license: "LGPL-3.0"

icons:
  - Horizon_Launcher/icons/scalable/horizon.svg

screenshots:
  - Horizon_Launcher/screenshot.png

authors:
  - name: "horizon-rust"
    url: "https://github.com/horizon-rust"

links:
  - type: GitHub
    url: horizon-rust/horizon
  - type: Download
    url: https://github.com/horizon-rust/horizon/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Horizon
    GenericName: Game launcher
    Comment: 'Install, prepare and play Horizon, Minecraft: Java Edition rewritten in
      Rust'
    Exec: horizon-launcher
    Icon: horizon
    Terminal: false
    Categories: Game
    StartupWMClass: horizon-launcher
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
    X-AppImage-Payload-License: LGPL-3.0
---
