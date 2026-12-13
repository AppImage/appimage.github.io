---
layout: app

permalink: /Cats_Eye/
description: "Cat’s Eye: New Eden 2D map with routes, jump ranges, sovereignty, killer counts, wormholes and Pochven"

icons:
  - Cats_Eye/icons/512x512/catseye.png

screenshots:
  - Cats_Eye/screenshot.png

authors:
  - name: "CatsEye-EVE"
    url: "https://github.com/CatsEye-EVE"

links:
  - type: GitHub
    url: CatsEye-EVE/CatsEye
  - type: Download
    url: https://github.com/CatsEye-EVE/CatsEye/releases

desktop:
  Desktop Entry:
    Name: CatsEye
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: catseye
    StartupWMClass: catseye
    X-AppImage-Version: 3.13.0
    Comment: 'Cat’s Eye: New Eden 2D map with routes, jump ranges, sovereignty, killer
      counts, wormholes and Pochven'
    Categories: Game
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

electron: {"name":"cats-eye","productName":"CatsEye","version":"3.13.0","description":"Cat's Eye: New Eden 2D map with routes, jump ranges, sovereignty, killer counts, wormholes and Pochven","author":"Enso Mighty","homepage":"https://catseye-eve.github.io/CatsEye/","desktopName":"catseye.desktop","license":"UNLICENSED","private":true,"main":"main.js","overrides":{"tar":"^8.1.7"}}
---
