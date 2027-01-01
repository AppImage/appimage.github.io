---
layout: app

permalink: /Cromaleta/
description: "Customize folder icons locally"
license: "MIT"

icons:
  - Cromaleta/icons/128x128/io.github.sleepyyhctrr.cromaleta.png

screenshots:
  - Cromaleta/screenshot.png

authors:
  - name: "sleepyyhctrr"
    url: "https://github.com/sleepyyhctrr"

links:
  - type: GitHub
    url: sleepyyhctrr/cromaleta
  - type: Download
    url: https://github.com/sleepyyhctrr/cromaleta/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Cromaleta
    Comment: Customize folder icons locally
    Comment[es]: Personaliza los iconos de las carpetas localmente
    Comment[zh_CN]: 在本地自定义文件夹图标
    Exec: cromaleta %F
    Icon: io.github.sleepyyhctrr.cromaleta
    Terminal: false
    Categories: Utility
    StartupNotify: true
    StartupWMClass: Cromaleta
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
    X-AppImage-Glibc-Required: GLIBC_2.27
    X-AppImage-Payload-License: MIT
---
