---
layout: app

permalink: /Link705/
description: "Use your radio from programs on your network"
license: "MIT"

icons:
  - Link705/icons/256x256/link705.png

screenshots:
  - Link705/screenshot.png

authors:
  - name: "AC8L"
    url: "https://github.com/AC8L"

links:
  - type: GitHub
    url: AC8L/Link705
  - type: Download
    url: https://github.com/AC8L/Link705/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Link705
    Comment: Use your radio from programs on your network
    Exec: link705
    Icon: link705
    Terminal: false
    Categories: AudioVideo
    Actions: stop
    StartupNotify: false
  Desktop Action stop:
    Name: Stop Link705
    Exec: link705 stop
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
