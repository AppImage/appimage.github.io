---
layout: app

permalink: /Termurion/
description: "Terminal emulator"
license: "GPL-3.0"

icons:
  - Termurion/icons/256x256/dev.termurion.Termurion.png

screenshots:
  - Termurion/screenshot.png

authors:
  - name: "datbird"
    url: "https://github.com/datbird"

links:
  - type: GitHub
    url: datbird/termurion
  - type: Download
    url: https://github.com/datbird/termurion/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Termurion
    Comment: Terminal emulator
    Exec: termurion %U
    Icon: dev.termurion.Termurion
    Terminal: false
    Categories: System
    StartupWMClass: dev.termurion.Termurion
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|datbird|termurion|latest|Termurion-*-x86_64.AppImage.zsync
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
