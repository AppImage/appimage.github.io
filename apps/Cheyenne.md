---
layout: app

permalink: /Cheyenne/
description: "Cheyenne OSINT tracking board, as a desktop application"
license: "MIT"

icons:
  - Cheyenne/icons/1024x1024/cheyenne-desktop.png

screenshots:
  - Cheyenne/screenshot.png

authors:
  - name: "MJCruickshank"
    url: "https://github.com/MJCruickshank"

links:
  - type: GitHub
    url: MJCruickshank/cheyenne
  - type: Download
    url: https://github.com/MJCruickshank/cheyenne/releases

desktop:
  Desktop Entry:
    Name: Cheyenne
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: cheyenne-desktop
    StartupWMClass: Cheyenne
    X-AppImage-Version: 0.1.0
    Comment: Cheyenne OSINT tracking board, as a desktop application
    Categories: Science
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT

electron: {"name":"cheyenne-desktop","productName":"Cheyenne","version":"0.1.0","description":"Cheyenne OSINT tracking board, as a desktop application","homepage":"https://github.com/MJCruickshank/cheyenne","author":"Michael Cruickshank","license":"MIT","private":true,"main":"main.js","dependencies":{"electron-updater":"^6.8.11"}}
---
