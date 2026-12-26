---
layout: app

permalink: /Rufus_for_Linux/
description: "Prepare Windows installers and write disk images to USB"
license: "GPL-3.0"

icons:
  - Rufus_for_Linux/icons/256x256/rufus-linux.png

screenshots:
  - Rufus_for_Linux/screenshot.png

authors:
  - name: "Dezijer"
    url: "https://github.com/Dezijer"

links:
  - type: GitHub
    url: Dezijer/rufus-for-Linux
  - type: Download
    url: https://github.com/Dezijer/rufus-for-Linux/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Rufus for Linux
    Name[ru]: Rufus для Linux
    Comment: Prepare Windows installers and write disk images to USB
    Comment[ru]: Создание установщиков Windows и запись образов на USB
    Exec: rufus-linux gui
    Icon: rufus-linux
    Terminal: false
    Categories: System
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
    X-AppImage-Glibc-Required: GLIBC_2.17
    X-AppImage-Payload-License: GPL-3.0
---
