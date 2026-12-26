---
layout: app

permalink: /hongguo-drama/
description: "红果短剧播放与下载"
license: "GPL-3.0"

icons:
  - hongguo-drama/icons/1024x1024/hongguo-drama.png

screenshots:
  - hongguo-drama/screenshot.png

authors:
  - name: "jackotom"
    url: "https://github.com/jackotom"

links:
  - type: GitHub
    url: jackotom/hongguo-drama
  - type: Download
    url: https://github.com/jackotom/hongguo-drama/releases

desktop:
  Desktop Entry:
    Name: 红果短剧
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: hongguo-drama
    StartupWMClass: hongguo-drama
    X-AppImage-Version: 9.5.1
    Comment: 红果短剧播放与下载
    Categories: AudioVideo
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"hongguo-downloader","version":"9.5.0","description":"红果短剧播放与下载","main":"main.js","license":"GPL-3.0","dependencies":{"axios":"1.20.0","electron-updater":"6.8.9","openhongguo":"0.4.1"},"overrides":{"shell-quote":"1.12.0","joi":"17.13.9","source-map-js":"1.2.2"},"engines":{"node":">=22.12"},"desktopName":"hongguo-drama.desktop","homepage":"https://github.com/jackotom/hongguo-drama","bugs":"https://github.com/jackotom/hongguo-drama/issues"}
---
