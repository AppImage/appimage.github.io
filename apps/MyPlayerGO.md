---
layout: app

permalink: /MyPlayerGO/
description: "Plays local files, network shares and media servers"
license: "GPL-3.0"

icons:
  - MyPlayerGO/icons/128x128/myplayergo.png

screenshots:
  - MyPlayerGO/screenshot.png

authors:
  - name: "WhiteBr1ck"
    url: "https://github.com/WhiteBr1ck"

links:
  - type: GitHub
    url: WhiteBr1ck/MyPlayerGO
  - type: Download
    url: https://github.com/WhiteBr1ck/MyPlayerGO/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: MyPlayerGO
    GenericName: Media Player
    GenericName[zh_CN]: 视频播放器
    Comment: Plays local files, network shares and media servers
    Comment[zh_CN]: 播放本地文件、网络共享和媒体服务器里的影片
    Exec: myplayergo %f
    Icon: myplayergo
    Terminal: false
    Categories: AudioVideo
    Keywords: Video
    MimeType: video/x-matroska
    StartupWMClass: Myplayergo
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
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: GPL-3.0
---
