---
layout: app

permalink: /D2RLoader/
description: "Launch and manage several Diablo II: Resurrected accounts"
license: "MIT"

icons:
  - D2RLoader/icons/scalable/com.someblocks.d2rloader.svg
screenshots:
- https://raw.githubusercontent.com/sh4nks/d2rloader/main/packaging/screenshot.png

authors:
  - name: "sh4nks"
    url: "https://github.com/sh4nks"

links:
  - type: GitHub
    url: sh4nks/d2rloader
  - type: Download
    url: https://github.com/sh4nks/d2rloader/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: D2RLoader
    GenericName: 'Diablo II: Resurrected Loader'
    Comment: 'Launch and manage several Diablo II: Resurrected accounts'
    Exec: d2rloader
    Icon: com.someblocks.d2rloader
    Terminal: false
    Categories: Game
    Keywords: Diablo
    StartupNotify: true
    X-AppImage-Version: 2.0.2
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|sh4nks|d2rloader|latest|D2RLoader-*x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: MIT
---
