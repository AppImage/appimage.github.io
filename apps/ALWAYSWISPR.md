---
layout: app

permalink: /ALWAYSWISPR/
description: "Wispr for Windows, macOS and Linux: speak in Hinglish, Hindi, English or 25+ languages and it types into any app."
license: "Apache-2.0"

icons:
  - ALWAYSWISPR/icons/1024x1024/wispr-desktop.png

screenshots:
  - ALWAYSWISPR/screenshot.png

authors:
  - name: "DeepuExplainsAi"
    url: "https://github.com/DeepuExplainsAi"

links:
  - type: GitHub
    url: DeepuExplainsAi/ALWAYSWISPR
  - type: Download
    url: https://github.com/DeepuExplainsAi/ALWAYSWISPR/releases

desktop:
  Desktop Entry:
    Name: Wispr
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: wispr-desktop
    StartupWMClass: Wispr
    X-AppImage-Version: 5.10.1
    Comment: 'Wispr for Windows, macOS and Linux: speak in Hinglish, Hindi, English
      or 25+ languages and it types into any app.'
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"wispr-desktop","productName":"Wispr","version":"5.10.1","description":"Wispr for Windows, macOS and Linux: speak in Hinglish, Hindi, English or 25+ languages and it types into any app.","author":"Deepu Gupta","license":"Apache-2.0","homepage":"https://github.com/DeepuExplainsAi/ALWAYSWISPR","main":"main/main.js","dependencies":{"electron-updater":"^6.8.11","uiohook-napi":"^1.5.5"}}
---
