---
layout: app

permalink: /we_layerd/
description: "Wallpaper Engine helper GUI for Linux"
license: "GPL-2.0"

icons:
  - we_layerd/icons/scalable/we-gui.svg

screenshots:
  - we_layerd/screenshot.png

authors:
  - name: "Aromatic05"
    url: "https://github.com/Aromatic05"

links:
  - type: GitHub
    url: Aromatic05/we-layerd
  - type: Download
    url: https://github.com/Aromatic05/we-layerd/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: WE Layerd
    Comment: Wallpaper Engine helper GUI for Linux
    Comment[zh_CN]: 适用于 Linux 的 Wallpaper Engine 辅助图形界面
    Exec: we-gui
    Icon: we-gui
    Terminal: false
    Categories: Utility
    StartupNotify: true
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
