---
layout: app

permalink: /Git_City/
description: "Watch your git repository come alive as a 3D city"
license: "MIT"

icons:
  - Git_City/icons/512x512/git-city.png

screenshots:
  - Git_City/screenshot.png

authors:
  - name: "maximalcode"
    url: "https://github.com/maximalcode"

links:
  - type: GitHub
    url: maximalcode/git-city
  - type: Download
    url: https://github.com/maximalcode/git-city/releases

desktop:
  Desktop Entry:
    Name: Git City
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: git-city
    StartupWMClass: Git City
    X-AppImage-Version: 0.9.2
    Comment: Watch your git repository come alive as a 3D city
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
    X-AppImage-Glibc-Required: GLIBC_2.39
    X-AppImage-Payload-License: MIT

electron: {"name":"git-city","version":"0.9.2","description":"Watch your git repository come alive as a 3D city","main":"./out/main/index.js","author":"maximalcode","license":"MIT","dependencies":{"simple-git":"^3.27.0"}}
---
