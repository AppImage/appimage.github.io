---
layout: app

permalink: /RTX-FG-Manager/
description: "Configure NVIDIA frame generation per game"
license: "MIT"

icons:
  - RTX-FG-Manager/icons/256x256/rtx-fg-manager.png

screenshots:
  - RTX-FG-Manager/screenshot.png

authors:
  - name: "pandaligx"
    url: "https://github.com/pandaligx"

links:
  - type: GitHub
    url: pandaligx/RTX-FG-Manager
  - type: Download
    url: https://github.com/pandaligx/RTX-FG-Manager/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: RTX 帧生成管理器
    Name[en]: RTX Frame Generation Manager
    GenericName: Frame Generation Manager
    Comment: Configure NVIDIA frame generation per game
    Comment[en]: Configure NVIDIA frame generation per game
    Exec: RTXManager %U
    Icon: rtx-fg-manager
    Terminal: false
    Categories: Settings
    Keywords: nvidia
    StartupNotify: true
    StartupWMClass: rtx-fg-manager
    X-AppImage-Name: RTXFrameGenerationManager
    X-AppImage-Version: 4.3.48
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
