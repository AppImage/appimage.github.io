---
layout: app

permalink: /MultiView/
description: "MultiView — floating multi-stream WHEP/WebRTC viewer"
license: "MIT"

icons:
  - MultiView/icons/512x512/multiview.png

screenshots:
  - MultiView/screenshot.png

authors:
  - name: "Aeternoxx"
    url: "https://github.com/Aeternoxx"

links:
  - type: GitHub
    url: Aeternoxx/MultiView
  - type: Download
    url: https://github.com/Aeternoxx/MultiView/releases

desktop:
  Desktop Entry:
    Name: MultiView
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: multiview
    StartupWMClass: MultiView
    X-AppImage-Version: 1.6.0
    Comment: MultiView — floating multi-stream WHEP/WebRTC viewer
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"multiview","desktopName":"MultiView","version":"1.6.0","description":"MultiView — floating multi-stream WHEP/WebRTC viewer","main":"./out/main/index.js","author":"Aeternoxx","license":"MIT","repository":{"type":"git","url":"git+https://github.com/Aeternoxx/MultiView.git"},"homepage":"https://github.com/Aeternoxx/MultiView","dependencies":{"@electron-toolkit/utils":"^4.0.0","electron-updater":"^6.8.11"}}
---
