---
layout: app

permalink: /tilecast/
description: "Tilecast Player for Linux kiosk devices"
license: "AGPL-3.0"

icons:
  - tilecast/icons/128x128/tilecast-player.png

screenshots:
  - tilecast/screenshot.png

authors:
  - name: "gbyo"
    url: "https://github.com/gbyo"

links:
  - type: GitHub
    url: gbyo/tilecast
  - type: Download
    url: https://github.com/gbyo/tilecast/releases

desktop:
  Desktop Entry:
    Name: Tilecast Player
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: tilecast-player
    StartupWMClass: Tilecast Player
    X-AppImage-Version: 0.17.0
    Comment: Tilecast Player for Linux kiosk devices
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
    X-AppImage-Payload-License: AGPL-3.0

electron: {"name":"@gibsonmb71/tilecast-player-linux","version":"0.17.0","license":"AGPL-3.0-only","description":"Tilecast Player for Linux kiosk devices","author":"Gibsonmb71","main":"dist/main/index.js","dependencies":{"bonjour-service":"^1.4.3","qrcode-generator":"^2.0.4","ws":"^8.21.1"},"allowScripts":{"electron@39.8.5":true},"files":["dist/**","static/**"],"repository":{"type":"git","url":"https://github.com/Gibsonmb71/tilecast.git","directory":"apps/player-linux"},"publishConfig":{"registry":"https://npm.pkg.github.com"}}
---
