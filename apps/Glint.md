---
layout: app

permalink: /Glint/
description: "Unofficial Yandex Music client"
license: "GPL-3.0-only"

icons:
  - Glint/icons/128x128/glint.png

screenshots:
  - Glint/screenshot.png

authors:
  - name: "orphytype"
    url: "https://github.com/orphytype"

links:
  - type: GitHub
    url: orphytype/glint
  - type: Download
    url: https://github.com/orphytype/glint/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Glint
    GenericName: Music Player
    GenericName[ru]: Музыкальный проигрыватель
    Comment: Search and play Yandex Music
    Comment[ru]: Поиск и воспроизведение музыки из Яндекс Музыки
    Exec: glint
    Icon: glint
    Terminal: false
    Categories: AudioVideo
    Keywords: music
    Keywords[ru]: музыка
    StartupNotify: true
    StartupWMClass: glint
    SingleMainWindow: true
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
    X-AppImage-Glibc-Required: GLIBC_2.30
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: glint
  Name:
    C: Glint
  Summary:
    ru: Неофициальный клиент Яндекс Музыки
    C: Unofficial Yandex Music client
  Description:
    ru: >-
      <p>Неофициальный клиент Яндекс Музыки для Windows, macOS и Linux. Поиск, плейлисты, альбомы, тексты песен и управление
      воспроизведением в одном приложении.</p>
    C: >-
      <p>Unofficial Yandex Music client for Windows, macOS and Linux. Search, playlists, albums, lyrics and playback controls
      in one desktop app.</p>
  ProjectLicense: GPL-3.0-only
  Categories:
  - AudioVideo
  - Audio
  - Player
  Url:
    homepage: https://github.com/orphytype/glint
  Launchable:
    desktop-id:
    - glint.desktop
  ContentRating:
    oars-1.1: {}
---
