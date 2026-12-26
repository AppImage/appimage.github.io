---
layout: app

permalink: /Percho/
description: "Desktop GUI for the Pi coding agent"
license: "MIT"

icons:
  - Percho/icons/1024x1024/percho.png

screenshots:
  - Percho/screenshot.png

authors:
  - name: "Jaxton07"
    url: "https://github.com/Jaxton07"

links:
  - type: GitHub
    url: Jaxton07/percho
  - type: Download
    url: https://github.com/Jaxton07/percho/releases

desktop:
  Desktop Entry:
    Name: Percho
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: percho
    StartupWMClass: Percho
    X-AppImage-Version: 0.7.13
    Comment: Desktop GUI for the Pi coding agent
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"@percho/desktop","version":"0.7.13","private":true,"description":"Desktop GUI for the Pi coding agent","author":"Jaxton07","license":"MIT","type":"module","main":"./out/main/index.js","dependencies":{"@earendil-works/pi-ai":"1.10.0","@earendil-works/pi-coding-agent":"1.10.0","@percho/backend":"*","@percho/shared":"*","electron-updater":"^6.8.9","esbuild":"0.25.12","qrcode":"^1.5.4","stream-markdown-parser":"^1.1.4"},"releaseChannel":"stable","perchoBuildCommit":"38f8e28d14cc254e137aaca2b0e490dcedcd4926","productName":"Percho"}
---
