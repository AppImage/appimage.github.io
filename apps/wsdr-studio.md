---
layout: app

permalink: /wsdr-studio/
description: "Live Wi-Fi spectrum from an RTL8812BU/8812CU/8812EU USB dongle"
license: "GPL-2.0"

icons:
  - wsdr-studio/icons/scalable/wsdr-studio.svg

screenshots:
  - wsdr-studio/screenshot.png

authors:
  - name: "snokvist"
    url: "https://github.com/snokvist"

links:
  - type: GitHub
    url: snokvist/wsdr-studio
  - type: Download
    url: https://github.com/snokvist/wsdr-studio/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: wsdr-studio
    Comment: Live Wi-Fi spectrum from an RTL8812BU/8812CU/8812EU USB dongle
    Exec: wsdr-studio
    Icon: wsdr-studio
    Terminal: false
    Categories: HamRadio
    StartupWMClass: wsdr-studio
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
    X-AppImage-Payload-License: GPL-2.0
---
