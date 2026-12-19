---
layout: app

permalink: /Wat/
description: "When a terminal command fails, type `wat`. A panel shows one screen that explains it, with real buttons for the fix."
license: "MIT"

icons:
  - Wat/icons/128x128/wat-app.png

screenshots:
  - Wat/screenshot.png

authors:
  - name: "ChloeVPin"
    url: "https://github.com/ChloeVPin"

links:
  - type: GitHub
    url: ChloeVPin/Wat
  - type: Download
    url: https://github.com/ChloeVPin/Wat/releases

desktop:
  Desktop Entry:
    Name: wat
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: wat-app
    StartupWMClass: wat
    X-AppImage-Version: 0.1.7
    Comment: When a terminal command fails, type `wat`. A panel shows one screen that
      explains it, with real buttons for the fix.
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

electron: {"name":"@wat/panel","version":"0.1.7","private":true,"productName":"wat","desktopName":"wat.desktop","description":"wat: a command fails, type wat, get one screen that fixes it","author":"ChloeVPin","homepage":"https://github.com/ChloeVPin/Wat","repository":{"type":"git","url":"https://github.com/ChloeVPin/Wat.git"},"license":"MIT","main":"out/main.cjs"}
---
