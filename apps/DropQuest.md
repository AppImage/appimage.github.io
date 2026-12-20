---
layout: app

permalink: /DropQuest/
description: "DropQuest - Impstudio: A lanterna que te guia pelos jogos. Nenhuma quest no escuro!"

icons:
  - DropQuest/icons/512x512/guia-poe2-mano-imp.png

screenshots:
  - DropQuest/screenshot.png

authors:
  - name: "manoimp"
    url: "https://github.com/manoimp"

links:
  - type: GitHub
    url: manoimp/DropQuest
  - type: Download
    url: https://github.com/manoimp/DropQuest/releases

desktop:
  Desktop Entry:
    Name: DropQuest
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: guia-poe2-mano-imp
    StartupWMClass: DropQuest
    X-AppImage-Version: 1.9.31
    Comment: 'DropQuest - Impstudio: A lanterna que te guia pelos jogos. Nenhuma quest
      no escuro!'
    MimeType: x-scheme-handler/dropquest
    Categories: Game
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
    X-AppImage-Glibc-Required: GLIBC_2.36

electron: {"name":"guia-poe2-mano-imp","productName":"DropQuest","version":"1.9.31","description":"DropQuest - Impstudio: A lanterna que te guia pelos jogos. Nenhuma quest no escuro!","main":"src/main.js","author":"Mano Imp","license":"SEE LICENSE IN LICENSE","dependencies":{"electron-updater":"^6.8.11","koffi":"^2.16.4"},"repository":{"type":"git","url":"https://github.com/manoimp/DropQuest.git"},"homepage":"https://github.com/manoimp/DropQuest"}
---
