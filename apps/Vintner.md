---
layout: app

permalink: /Vintner/
description: "Manage and play your games, with Proton and Wine for Windows games"
license: "GPL-3.0-or-later"

icons:
  - Vintner/icons/scalable/vintner.svg

screenshots:
  - Vintner/screenshot.png

authors:
  - name: "Guang233"
    url: "https://github.com/Guang233"

links:
  - type: GitHub
    url: Guang233/Vintner
  - type: Download
    url: https://github.com/Guang233/Vintner/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Vintner
    GenericName: Game Manager
    GenericName[zh_CN]: 游戏管理器
    GenericName[ja]: ゲームマネージャー
    Comment: Manage and play your games, with Proton and Wine for Windows games
    Comment[zh_CN]: 管理和游玩你的游戏，用 Proton 和 Wine 运行 Windows 游戏
    Comment[ja]: ゲームを管理して遊ぶ。Windows ゲームは Proton と Wine で動かします
    Exec: vintner
    Icon: vintner
    Terminal: false
    Categories: Game
    Keywords: game
    StartupWMClass: Vintner
    StartupNotify: true
    X-AppImage-Version: 0.1.1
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
    X-AppImage-Payload-License: GPL-3.0
---
