---
layout: app

permalink: /ByTune/
description: "ByTune plays YouTube Music in a desktop player of its own: synced lyrics, an equalizer, Replay listening stats, your own music folders, Rooms to listen together, and your library synced through your Google Drive."
license: "GPL-3.0"

icons:
  - ByTune/icons/512x512/bytune.png

screenshots:
  - ByTune/screenshot.png

authors:
  - name: "rishiteja21"
    url: "https://github.com/rishiteja21"

links:
  - type: GitHub
    url: rishiteja21/ByTune
  - type: Download
    url: https://github.com/rishiteja21/ByTune/releases

desktop:
  Desktop Entry:
    Name: ByTune
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: bytune
    StartupWMClass: bytune
    X-AppImage-Version: 1.3.1
    GenericName: Music Player
    Keywords: music
    StartupNotify: true
    Comment: 'ByTune plays YouTube Music in a desktop player of its own: synced lyrics,
      an equalizer, Replay listening stats, your own music folders, Rooms to listen
      together, and your library synced through your Google Drive.'
    MimeType: audio/mpeg
    Categories: AudioVideo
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"bytune-desktop","productName":"ByTune","private":true,"version":"1.3.1","author":"ByTune","description":"ByTune — desktop music player for Windows, macOS & Linux","homepage":"https://bytune.space","license":"GPL-3.0-only","desktopName":"bytune.desktop","main":"dist-electron/main.js","dependencies":{"@supabase/supabase-js":"^2.116.0","bgutils-js":"^4.0.3","electron-updater":"^6.8.11","jsdom":"^29.1.1","music-metadata":"^11.15.0","undici":"^7.29.1"}}
---
