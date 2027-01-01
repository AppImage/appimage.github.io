---
layout: app

permalink: /Torrent_VPN_stack/
description: "Desktop app that installs and looks after qBittorrent and media apps behind a VPN or on a seedbox."
license: "MIT"

icons:
  - Torrent_VPN_stack/icons/512x512/stack-setup.png

screenshots:
  - Torrent_VPN_stack/screenshot.png

authors:
  - name: "torrentsec"
    url: "https://github.com/torrentsec"

links:
  - type: GitHub
    url: torrentsec/torrent-vpn-stack
  - type: Download
    url: https://github.com/torrentsec/torrent-vpn-stack/releases

desktop:
  Desktop Entry:
    Name: Stack Setup
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: stack-setup
    StartupWMClass: Stack Setup
    X-AppImage-Version: 1.0.9
    Comment: Desktop app that installs and looks after qBittorrent and media apps behind
      a VPN or on a seedbox.
    Categories: Utility
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"stack-setup","productName":"Stack Setup","version":"1.0.9","private":true,"description":"Desktop app that installs and looks after qBittorrent and media apps behind a VPN or on a seedbox.","author":"torrentsec","license":"MIT","main":"src/main/main.js","engines":{"node":">=20"}}
---
