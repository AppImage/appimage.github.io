---
layout: app

permalink: /netease-mini-player/
description: "网易云音乐第三方客户端"
license: "AGPL-3.0-only"

icons:
  - netease-mini-player/icons/256x256/minincm.png

screenshots:
  - netease-mini-player/screenshot.png

authors:
  - name: "xiaquwan1001"
    url: "https://github.com/xiaquwan1001"

links:
  - type: GitHub
    url: xiaquwan1001/netease-mini-player
  - type: Download
    url: https://github.com/xiaquwan1001/netease-mini-player/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: 轻音 MiniNCM
    Name[en]: MiniNCM
    Name[zh_CN]: 轻音 MiniNCM
    GenericName: Music Player
    GenericName[zh_CN]: 音乐播放器
    Comment: 网易云音乐第三方客户端
    Comment[en]: A third-party NetEase Cloud Music client
    Exec: minincm %U
    Icon: minincm
    Terminal: false
    Categories: AudioVideo
    Keywords: music
    StartupWMClass: io.github.xiaquwan1001.MiniNCM
    X-AppImage-Version: 0.48.2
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
