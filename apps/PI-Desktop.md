---
layout: app

permalink: /PI-Desktop/
description: "PI-Desktop Electron application"
license: "LGPL-3.0"

icons:
  - PI-Desktop/icons/512x512/pi-desktop.png

screenshots:
  - PI-Desktop/screenshot.png

authors:
  - name: "vastsa"
    url: "https://github.com/vastsa"

links:
  - type: GitHub
    url: vastsa/PI-Desktop
  - type: Download
    url: https://github.com/vastsa/PI-Desktop/releases

desktop:
  Desktop Entry:
    Name: PI-Desktop
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: pi-desktop
    StartupWMClass: pi-desktop
    X-AppImage-Version: 0.24.0
    Comment: PI-Desktop Electron application
    Categories: Development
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
    X-AppImage-Payload-License: LGPL-3.0

electron: {"name":"@pi-desktop/desktop","version":"0.24.0","desktopName":"pi-desktop.desktop","private":true,"description":"PI-Desktop Electron application","homepage":"https://github.com/vastsa/PI-Desktop","author":{"name":"vastsa","email":"hhxk666@gmail.com"},"main":"./out/main/index.js","type":"module","dependencies":{"@picovoice/pvrecorder-node":"1.2.9","transcribe-cpp":"0.2.2","electron-updater":"^6.8.9"},"piDistribution":"installed"}
---
