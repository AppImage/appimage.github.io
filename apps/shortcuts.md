---
layout: app

permalink: /shortcuts/
description: "CoC desktop app (Electron) — boots the CoC server in a forked child and points a native window at the served SPA"
license: "MIT"

icons:
  - shortcuts/icons/512x512/coc.png

screenshots:
  - shortcuts/screenshot.png

authors:
  - name: "plusplusoneplusplus"
    url: "https://github.com/plusplusoneplusplus"

links:
  - type: GitHub
    url: plusplusoneplusplus/shortcuts
  - type: Download
    url: https://github.com/plusplusoneplusplus/shortcuts/releases

desktop:
  Desktop Entry:
    Name: CoC
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: coc
    StartupWMClass: CoC
    X-AppImage-Version: 3.5.79
    Comment: CoC desktop app (Electron) — boots the CoC server in a forked child and
      points a native window at the served SPA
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
    X-AppImage-Payload-License: MIT

electron: {"name":"@plusplusoneplusplus/coc-desktop","productName":"CoC","version":"3.5.79","private":true,"description":"CoC desktop app (Electron) — boots the CoC server in a forked child and points a native window at the served SPA","main":"dist/main.js","dependencies":{"@plusplusoneplusplus/coc-api":"^0.1.0","@plusplusoneplusplus/coc-native":"^0.1.0","@plusplusoneplusplus/coc":"^1.2.0","@plusplusoneplusplus/devtunnel":"^0.1.0"},"engines":{"node":">=24"}}
---
