---
layout: app

permalink: /Musical_Clock/
description: "A circular desktop clock that plays music when lyrics match the time"

icons:
  - Musical_Clock/icons/512x512/musical-clock.png

screenshots:
  - Musical_Clock/screenshot.png

authors:
  - name: "rydercalmdown"
    url: "https://github.com/rydercalmdown"

links:
  - type: GitHub
    url: rydercalmdown/musical-clock
  - type: Download
    url: https://github.com/rydercalmdown/musical-clock/releases

desktop:
  Desktop Entry:
    Name: Musical Clock
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: musical-clock
    StartupWMClass: musical-clock
    X-AppImage-Version: 1.4.0
    Comment: A circular desktop clock that plays music when lyrics match the time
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

electron: {"name":"musical-clock","productName":"Musical Clock","version":"1.4.0","description":"A circular desktop clock that plays music when lyrics match the time","author":"Musical Clock contributors","homepage":"https://github.com/rydercalmdown/musical-clock","license":"UNLICENSED","main":"main.cjs","dependencies":{}}
---
