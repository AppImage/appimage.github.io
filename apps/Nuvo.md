---
layout: app

permalink: /Nuvo/
description: "Local-first music player"
license: "AGPL-3.0"

icons:
  - Nuvo/icons/128x128/nuvo.png

screenshots:
  - Nuvo/screenshot.png

authors:
  - name: "Ziuziuk-Denys"
    url: "https://github.com/Ziuziuk-Denys"

links:
  - type: GitHub
    url: Ziuziuk-Denys/Nuvo
  - type: Download
    url: https://github.com/Ziuziuk-Denys/Nuvo/releases

desktop:
  Desktop Entry:
    Name: Nuvo
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: nuvo
    StartupWMClass: quest.nuvo.Nuvo
    X-AppImage-Version: 0.5.3
    GenericName: Music Player
    Keywords: music
    X-GNOME-SingleWindow: true
    X-GNOME-UsesNotifications: true
    Comment: Local-first music player
    MimeType: x-scheme-handler/nuvo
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: AGPL-3.0

electron: {"name":"nuvo","version":"0.5.3","private":true,"type":"module","description":"Nuvo, a local-first desktop music player","author":{"name":"Denys Ziuziuk","email":"hello@nuvo.quest"},"homepage":"https://nuvo.quest","repository":{"type":"git","url":"https://github.com/Ziuziuk-Denys/nuvo"},"license":"AGPL-3.0-or-later","desktopName":"quest.nuvo.Nuvo.desktop","main":"dist-electron/main.js","dependencies":{"electron-updater":"6.8.12","tiny-pinyin":"^1.3.2"}}
---
