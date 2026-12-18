---
layout: app

permalink: /meshtastic-plus/
description: "Message your friends over Meshtastic radios, with no cell signal or internet"
license: "MIT"

icons:
  - meshtastic-plus/icons/256x256/meshplus.png

screenshots:
  - meshtastic-plus/screenshot.png

authors:
  - name: "backmeupplz"
    url: "https://github.com/backmeupplz"

links:
  - type: GitHub
    url: backmeupplz/meshtastic-plus
  - type: Download
    url: https://github.com/backmeupplz/meshtastic-plus/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Mesh+
    Comment: Message your friends over Meshtastic radios, with no cell signal or internet
    Exec: meshplus
    Icon: meshplus
    Terminal: false
    Categories: Network
    Keywords: Meshtastic
    StartupWMClass: meshplus
    X-AppImage-Version: 0.8.13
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
