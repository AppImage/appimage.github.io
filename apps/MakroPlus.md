---
layout: app

permalink: /MakroPlus/
description: "Keyboard, mouse and touchpad shortcuts, multi-app workflows and clipboard"
license: "GPL-3.0"

icons:
  - MakroPlus/icons/256x256/makroplus.png

screenshots:
  - MakroPlus/screenshot.png

authors:
  - name: "yafermys"
    url: "https://github.com/yafermys"

links:
  - type: GitHub
    url: yafermys/MakroPlus
  - type: Download
    url: https://github.com/yafermys/MakroPlus/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Makro+
    GenericName: Shortcut automation
    Comment: Keyboard, mouse and touchpad shortcuts, multi-app workflows and clipboard
    Comment[tr]: Klavye, fare ve touchpad kısayolları, çok uygulamalı iş akışları ve
      pano
    Exec: makroplus
    Icon: makroplus
    Terminal: false
    Categories: Utility
    Keywords: shortcut
    StartupWMClass: makroplus
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|yafermys|MakroPlus|latest|MakroPlus-*-x86_64.AppImage.zsync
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
