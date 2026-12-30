---
layout: app

permalink: /Semper/
description: "Semper watches your bots, shows which one needs you, and lets you answer them. Local first."
license: "Apache-2.0"

icons:
  - Semper/icons/256x256/semper-desktop.png

screenshots:
  - Semper/screenshot.png

authors:
  - name: "dalton-hq"
    url: "https://github.com/dalton-hq"

links:
  - type: GitHub
    url: dalton-hq/semper
  - type: Download
    url: https://github.com/dalton-hq/semper/releases

desktop:
  Desktop Entry:
    Name: Semper
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: semper-desktop
    StartupWMClass: semper-desktop
    X-AppImage-Version: 0.1.1
    Comment: Semper watches your bots, shows which one needs you, and lets you answer
      them. Local first.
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
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"semper-desktop","private":true,"version":"0.1.1","description":"The Semper desktop app: the daemon and the chat UI in one window (DECISIONS 046, 048).","author":"Dalton AI","homepage":"https://github.com/dalton-hq/semper","license":"Apache-2.0","desktopName":"semper-desktop.desktop","main":"dist/main.js","packageManager":"pnpm@12.16.1","devEngines":{"runtime":{"name":"node","version":"24.22.3","onFail":"download"}},"dependencies":{"electron-updater":"6.8.11"}}
---
