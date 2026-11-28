---
layout: app

permalink: /Penna/
description: "Text-to-image prompt workbench"
license: "MIT"

icons:
  - Penna/icons/256x256/penna.png

screenshots:
  - Penna/screenshot.png

authors:
  - name: "storyAura"
    url: "https://github.com/storyAura"

links:
  - type: GitHub
    url: storyAura/Penna
  - type: Download
    url: https://github.com/storyAura/Penna/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Penna
    Name[zh_CN]: Penna 羽毛笔
    GenericName: Prompt workbench
    GenericName[zh_CN]: 提示词工作台
    Comment: Text-to-image prompt workbench
    Comment[zh_CN]: 文生图提示词工作台
    Exec: penna %U
    Icon: penna
    Categories: Graphics
    Keywords: prompt
    Terminal: false
    StartupWMClass: io.github.storyaura.penna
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT
---
