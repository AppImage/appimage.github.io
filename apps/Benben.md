---
layout: app

permalink: /Benben/
description: "Play music files on the console"
license: "AGPL-3.0"

icons:
  - Benben/icons/128x128/benben.png
screenshots:
- https://chiselapp.com/user/MistressRemilia/repository/benben/uv/benben-0.5.0-dev.png

authors:

links:

desktop:
  Desktop Entry:
    Type: Application
    Name: Benben
    Exec: benben
    Comment: Console Music Player
    Icon: benben
    Categories: AudioVideo
    Terminal: true
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created Signature made Thu Nov  6 07:19:57 2025 UTC                using RSA key
      F46E5A27380463C3 Can''t check signature: No public key'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.18

appdata:
  Type: desktop-application
  ID: benben
  Name:
    C: Benben
  Summary:
    C: Play music files on the console
  Description:
    C: >-
      <p>A command line music player and converter.</p>
  ProjectLicense: AGPL-3.0
  Url:
    homepage: https://chiselapp.com/user/MistressRemilia/repository/benben/
  Launchable:
    desktop-id:
    - benben.desktop
  Screenshots:
  - default: true
    thumbnails: []
    source-image:
      url: https://chiselapp.com/user/MistressRemilia/repository/benben/uv/benben-0.5.0-dev.png
      lang: C
---
