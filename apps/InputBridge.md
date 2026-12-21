---
layout: app

permalink: /InputBridge/
description: "Share a keyboard, mouse and clipboard between computers"
license: "GPL-3.0-or-later"

icons:
  - InputBridge/icons/256x256/io.github.Fourques.InputBridge.png
screenshots:
- https://fourques.github.io/InputBridge/workspace-en.png

authors:
  - name: "Fourques"
    url: "https://github.com/Fourques"

links:
  - type: GitHub
    url: Fourques/InputBridge
  - type: Download
    url: https://github.com/Fourques/InputBridge/releases

desktop:
  Desktop Entry:
    Name: InputBridge
    Comment: Share a keyboard, mouse and clipboard over a LAN
    Comment[zh_CN]: 在局域网内共享键鼠和剪贴板
    Type: Application
    Exec: inputbridge
    Icon: io.github.Fourques.InputBridge
    Terminal: false
    Categories: Utility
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
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.Fourques.InputBridge
  Name:
    C: InputBridge
  Summary:
    C: Share a keyboard, mouse and clipboard between computers
    zh-CN: 在多台电脑之间共享键鼠与剪贴板
  Description:
    C: >-
      <p>Move your pointer to the next screen and keep typing. Copy text, images and folders between paired computers on your
      local network.</p>
  
      <p>On Linux, use an X11 session. Drag files between Nautilus and Finder on a Mac. Windows supports file transfer through
      copy and paste.</p>
  ProjectLicense: GPL-3.0-or-later
  Url:
    homepage: https://fourques.github.io/InputBridge/
    bugtracker: https://github.com/Fourques/InputBridge/issues
  Launchable:
    desktop-id:
    - io.github.Fourques.InputBridge.desktop
  Provides:
    binaries:
    - inputbridge
  Screenshots:
  - default: true
    caption:
      C: Arrange a Linux workstation and a Mac
    thumbnails: []
    source-image:
      url: https://fourques.github.io/InputBridge/workspace-en.png
      lang: C
  Releases:
  - version: 0.2.2
    unix-timestamp: 1797811200
  ContentRating:
    oars-1.1: {}
---
