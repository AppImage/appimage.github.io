---
layout: app

permalink: /achu/
description: "A lightweight desktop app for Windows, macOS, and Linux that turns raw screenshots into polished visual assets."
license: "MIT"

icons:
  - achu/icons/256x256/achu.png

screenshots:
  - achu/screenshot.png

authors:
  - name: "QAInsights"
    url: "https://github.com/QAInsights"

links:
  - type: GitHub
    url: QAInsights/achu
  - type: Download
    url: https://github.com/QAInsights/achu/releases

desktop:
  Desktop Entry:
    Name: achu
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: achu
    StartupWMClass: achu
    X-AppImage-Version: 26.12.0
    Comment: A lightweight desktop app for Windows, macOS, and Linux that turns raw
      screenshots into polished visual assets.
    Categories: Graphics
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"achu","version":"26.12.0","description":"A lightweight desktop app for Windows, macOS, and Linux that turns raw screenshots into polished visual assets.","main":"main.js","author":"NaveenKumar Namachivayam <catch.nkn@gmail.com>","license":"MIT","engines":{"node":"^22.13.0 || >=24.0.0"},"dependencies":{"@paper-design/shaders":"0.0.77","@paper-design/shaders-react":"^0.0.77","electron-updater":"6.8.9","geist":"1.7.1","image-size":"2.0.2","jsonrepair":"^3.14.0","lucide-react":"^0.435.0","react":"^18.3.1","react-dom":"^18.3.1","sharp":"^0.34.5","tesseract.js":"^7.0.0"}}
---
