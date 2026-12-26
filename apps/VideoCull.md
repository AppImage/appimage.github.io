---
layout: app

permalink: /VideoCull/
description: "High-performance video culling tool for managing large video collections"
license: "AGPL-3.0"

icons:
  - VideoCull/icons/512x512/videocull.png

screenshots:
  - VideoCull/screenshot.png

authors:
  - name: "StippieDot"
    url: "https://github.com/StippieDot"

links:
  - type: GitHub
    url: StippieDot/VideoCull
  - type: Download
    url: https://github.com/StippieDot/VideoCull/releases

desktop:
  Desktop Entry:
    Name: VideoCull
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: videocull
    StartupWMClass: videocull
    X-AppImage-Version: 2.7.0
    Comment: High-performance video culling tool for managing large video collections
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: AGPL-3.0

electron: {"name":"videocull","version":"2.7.0","description":"High-performance video culling tool for managing large video collections","author":"StippieDot","license":"AGPL-3.0-only","main":"electron/bootstrap.js","desktopName":"videocull.desktop","devEngines":{"packageManager":{"name":"npm","version":">=11.19.0"}},"allowScripts":{"better-sqlite3":false,"electron-winstaller@5.4.0":true},"dependencies":{"@videojs/react":"^10.5.0","better-sqlite3":"^13.2.0","electron-log":"^5.4.4","electron-updater":"^6.8.11","lucide-react":"^1.77.0","react":"^19.3.1","react-dom":"^19.3.1","react-window":"^2.5.3","zustand":"^5.1.0"},"overrides":{"follow-redirects":"^1.16.0"}}
---
