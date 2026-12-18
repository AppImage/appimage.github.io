---
layout: app

permalink: /Open_Game_Master/
description: "Desktop client for Open Game Master: connect to any server, or play fully offline"

icons:
  - Open_Game_Master/icons/1024x1024/open-game-master-client.png

screenshots:
  - Open_Game_Master/screenshot.png

authors:
  - name: "Lebbitheplow"
    url: "https://github.com/Lebbitheplow"

links:
  - type: GitHub
    url: Lebbitheplow/open-game-master-client
  - type: Download
    url: https://github.com/Lebbitheplow/open-game-master-client/releases

desktop:
  Desktop Entry:
    Name: Open Game Master
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: open-game-master-client
    StartupWMClass: Open Game Master
    X-AppImage-Version: 0.33.3
    Comment: 'Desktop client for Open Game Master: connect to any server, or play fully
      offline'
    MimeType: x-scheme-handler/odm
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
    X-AppImage-Glibc-Required: GLIBC_2.38

electron: {"name":"open-game-master-client","version":"0.33.3","private":true,"description":"Desktop client for Open Game Master: connect to any server, or play fully offline","license":"MIT","author":{"name":"Kaleb Lutterman","email":"kaleblutterman@gmail.com"},"homepage":"https://opengamemaster.com","repository":{"type":"git","url":"https://github.com/Lebbitheplow/open-game-master-client.git"},"main":"dist/main/index.js","engines":{"node":">=22"},"dependencies":{"electron-updater":"^6.8.9"}}
---
