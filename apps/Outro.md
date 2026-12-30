---
layout: app

permalink: /Outro/
description: "Desktop app for browsing movies, series and anime and watching them in your own player"
license: "MIT"

icons:
  - Outro/icons/1024x1024/outro.png

screenshots:
  - Outro/screenshot.png

authors:
  - name: "EvanEnev"
    url: "https://github.com/EvanEnev"

links:
  - type: GitHub
    url: EvanEnev/outro
  - type: Download
    url: https://github.com/EvanEnev/outro/releases

desktop:
  Desktop Entry:
    Name: Outro
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: outro
    StartupWMClass: Outro
    X-AppImage-Version: 1.1.0
    Comment: Desktop app for browsing movies, series and anime and watching them in
      your own player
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

electron: {"name":"outro","version":"1.1.0","private":true,"packageManager":"pnpm@12.24.0","description":"Desktop app for browsing movies, series and anime and watching them in your own player","license":"MIT","main":"./out/main/index.js","author":"Outro contributors","dependencies":{"@electron-toolkit/preload":"^3.0.2","@electron-toolkit/utils":"^4.0.0","electron-updater":"^6.8.9"}}
---
