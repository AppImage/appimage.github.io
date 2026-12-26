---
layout: app

permalink: /Nettle/
description: "See and control your network traffic, per app"
license: "GPL-3.0-or-later"

icons:
  - Nettle/icons/128x128/nettle-gui.png

screenshots:
  - Nettle/screenshot.png

authors:
  - name: "hasi98"
    url: "https://github.com/hasi98"

links:
  - type: GitHub
    url: hasi98/nettle
  - type: Download
    url: https://github.com/hasi98/nettle/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: Nettle
    GenericName: Network Monitor
    Comment: See and control your network traffic, per app
    Exec: nettle-gui
    Icon: nettle-gui
    Terminal: false
    Categories: Network
    Keywords: network
    StartupNotify: true
    StartupWMClass: nettle-gui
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
    X-AppImage-Payload-License: GPL-3.0
---
