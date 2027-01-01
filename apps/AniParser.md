---
layout: app

permalink: /AniParser/
license: "GPL-3.0"

icons:
  - AniParser/icons/512x512/aniparser.png

screenshots:
  - AniParser/screenshot.png

authors:
  - name: "Sinedka"
    url: "https://github.com/Sinedka"

links:
  - type: GitHub
    url: Sinedka/aniparser
  - type: Download
    url: https://github.com/Sinedka/aniparser/releases

desktop:
  Desktop Entry:
    Name: aniparser
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: aniparser
    StartupWMClass: aniparser
    X-AppImage-Version: 0.4.1
    Categories: Utility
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"aniparser","version":"0.4.1","author":{"name":"sinedka","email":"dennnn888@gmail.com"},"main":"dist-electron/main.js","dependencies":{"@tanstack/react-query":"^5.83.0","@silvermine/videojs-quality-selector":"^1.3.1","react-loading-skeleton":"^3.4.0","electron-window-state":"^5.0.3","react":"^19.0.0","react-dom":"^19.0.0","react-icons":"^5.5.0","react-router-dom":"^6.29.0","zustand":"^4.5.2","video.js":"^8.22.0"}}
---
