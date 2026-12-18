---
layout: app

permalink: /lolPing/
description: "League of Legends style ping wheel for your Windows, macOS and Linux desktop"

icons:
  - lolPing/icons/1024x1024/lolping.png

screenshots:
  - lolPing/screenshot.png

authors:
  - name: "darrenprx"
    url: "https://github.com/darrenprx"

links:
  - type: GitHub
    url: darrenprx/lolPing
  - type: Download
    url: https://github.com/darrenprx/lolPing/releases

desktop:
  Desktop Entry:
    Name: lolPing
    Exec: AppRun --ozone-platform=x11 --force-device-scale-factor=1 %U
    Terminal: false
    Type: Application
    Icon: lolping
    StartupWMClass: lolping
    X-AppImage-Version: 0.6.1
    Comment: League of Legends style ping wheel for your Windows, macOS and Linux desktop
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
    X-AppImage-Glibc-Required: GLIBC_2.38

electron: {"name":"lolping","productName":"lolPing","version":"0.6.1","private":true,"description":"League of Legends style ping wheel for your Windows, macOS and Linux desktop","author":"Danrui Meng (https://github.com/darrenprx)","license":"MIT","homepage":"https://github.com/darrenprx/lolPing#readme","repository":{"type":"git","url":"https://github.com/darrenprx/lolPing.git"},"bugs":"https://github.com/darrenprx/lolPing/issues","main":"out/main/index.js","engines":{"node":">=22.12.0"},"desktopName":"lolping.desktop"}
---
