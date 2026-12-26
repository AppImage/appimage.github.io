---
layout: app

permalink: /Kalm/
description: "Noise cancellation, battery and settings for wireless earbuds"
license: "GPL-3.0"

icons:
  - Kalm/icons/256x256/io.github.kalm.png

screenshots:
  - Kalm/screenshot.png

authors:
  - name: "p4radigma"
    url: "https://github.com/p4radigma"

links:
  - type: GitHub
    url: p4radigma/kalm
  - type: Download
    url: https://github.com/p4radigma/kalm/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Kalm
    GenericName: Wireless Earbuds Manager
    GenericName[ru]: Управление беспроводными наушниками
    Comment: Noise cancellation, battery and settings for wireless earbuds
    Comment[ru]: Режимы шумоподавления, заряд и управление беспроводными наушниками
    Exec: kalm
    Icon: io.github.kalm
    Terminal: false
    Categories: Qt
    Keywords: kalm
    StartupNotify: true
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-3.0
---
