---
layout: app

permalink: /Chess_Desktop/
description: "Desktop client for Chess.com and Lichess"
license: "MIT"

icons:
  - Chess_Desktop/icons/512x512/chess-desktop.png
screenshots:
- https://chessdesktop.app/chesscom-home-1440.webp

authors:
  - name: "vocaldll"
    url: "https://github.com/vocaldll"

links:
  - type: GitHub
    url: vocaldll/chess-desktop
  - type: Download
    url: https://github.com/vocaldll/chess-desktop/releases

desktop:
  Desktop Entry:
    Name: Chess Desktop
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: chess-desktop
    StartupWMClass: Chess Desktop
    X-AppImage-Version: 1.2.0
    Comment: Desktop client for Chess.com and Lichess
    Categories: Game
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"@chess-desktop/desktop","version":"1.2.0","private":true,"license":"MIT","author":"vocal <contact@chessdesktop.app>","homepage":"https://chessdesktop.app","description":"Desktop client for Chess.com and Lichess","main":"./out/main/index.js","dependencies":{"@sentry/electron":"^8.5.0","electron-updater":"^6.8.11"}}
---
