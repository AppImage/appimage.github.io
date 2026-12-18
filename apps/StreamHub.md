---
layout: app

permalink: /StreamHub/
description: "A desktop wrapper that hosts the official streaming websites (Netflix, Prime Video, Disney+, Max, Hulu, YouTube) behind one unified UI. Playback stays on each service’s own site using its own DRM."
license: "MIT"

icons:
  - StreamHub/icons/512x512/streamhub.png

screenshots:
  - StreamHub/screenshot.png

authors:
  - name: "pl0xuee"
    url: "https://github.com/pl0xuee"

links:
  - type: GitHub
    url: pl0xuee/StreamHub
  - type: Download
    url: https://github.com/pl0xuee/StreamHub/releases

desktop:
  Desktop Entry:
    Name: StreamHub
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: streamhub
    StartupWMClass: StreamHub
    X-AppImage-Version: 0.7.0
    Comment: A desktop wrapper that hosts the official streaming websites (Netflix,
      Prime Video, Disney+, Max, Hulu, YouTube) behind one unified UI. Playback stays
      on each service’s own site using its own DRM.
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
    X-AppImage-Payload-License: MIT

electron: {"name":"streamhub","version":"0.7.0","description":"A desktop wrapper that hosts the official streaming websites (Netflix, Prime Video, Disney+, Max, Hulu, YouTube) behind one unified UI. Playback stays on each service's own site using its own DRM.","main":"src/main.js","author":"StreamHub","license":"MIT","private":true,"allowScripts":{"electron":true},"dependencies":{"@ghostery/adblocker-electron":"^2.20.3","@httptoolkit/dbus-native":"^0.1.5","electron-updater":"^6.8.11","tldts-experimental":"^7.6.4"}}
---
