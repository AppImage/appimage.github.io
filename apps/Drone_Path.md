---
layout: app

permalink: /Drone_Path/
description: "Desktop flight-path viewer and overlay renderer for DJI drone recordings."
license: "MIT"

icons:
  - Drone_Path/icons/128x128/drone-path.png

screenshots:
  - Drone_Path/screenshot.png

authors:
  - name: "MrManny"
    url: "https://github.com/MrManny"

links:
  - type: GitHub
    url: MrManny/drone-path
  - type: Download
    url: https://github.com/MrManny/drone-path/releases

desktop:
  Desktop Entry:
    Name: Drone Path
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: drone-path
    StartupWMClass: Drone Path
    X-AppImage-Version: 2.4.0
    Comment: Desktop flight-path viewer and overlay renderer for DJI drone recordings.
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
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: MIT

electron: {"name":"drone-path","version":"2.4.0","private":true,"type":"module","main":"app/main.mjs","imports":{"#shared/*":"./dist/shared/*"},"exports":{"./shared/*":{"types":"./dist/shared/*.d.ts","default":"./dist/shared/*.js"}},"description":"Desktop flight-path viewer and overlay renderer for DJI drone recordings.","author":"Manuel Warum","license":"MIT","engines":{"node":">=24"},"dependencies":{"drone-path-archive":"~2.4.0","drone-path-core":"~2.4.0","drone-path-engine":"~2.4.0","electron-updater":"~6.8.11","polyclip-ts":"~0.16.8","zod":"~4.6.7"},"optionalDependencies":{"ffmpeg-ffprobe-static":"~7.1.0-rc.1"}}
---
