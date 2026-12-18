---
layout: app

permalink: /foxhole-vpn/
description: "Foxhole VPN’s desktop app: Firefox’s free VPN for your whole system (unofficial)"
license: "MIT"

icons:
  - foxhole-vpn/icons/1024x1024/foxhole-desktop.png

screenshots:
  - foxhole-vpn/screenshot.png

authors:
  - name: "DierCohen"
    url: "https://github.com/DierCohen"

links:
  - type: GitHub
    url: DierCohen/foxhole-vpn
  - type: Download
    url: https://github.com/DierCohen/foxhole-vpn/releases

desktop:
  Desktop Entry:
    Name: Foxhole
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: foxhole-desktop
    StartupWMClass: Foxhole
    X-AppImage-Version: 2.0.0
    Comment: 'Foxhole VPN’s desktop app: Firefox’s free VPN for your whole system (unofficial)'
    Categories: Network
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT
---
