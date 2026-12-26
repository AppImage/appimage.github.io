---
layout: app

permalink: /Font_Cipher/
description: "Obscure your words for social, the web or PDF. Reads normally to people; scrapers copy a jumble."
license: "GPL-3.0"

icons:
  - Font_Cipher/icons/512x512/sans-ai-desktop.png

screenshots:
  - Font_Cipher/screenshot.png

authors:
  - name: "AlvaroManzanas"
    url: "https://github.com/AlvaroManzanas"

links:
  - type: GitHub
    url: AlvaroManzanas/font-cipher
  - type: Download
    url: https://github.com/AlvaroManzanas/font-cipher/releases

desktop:
  Desktop Entry:
    Name: Sans AI Desktop
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: sans-ai-desktop
    StartupWMClass: sans-ai-desktop
    X-AppImage-Version: 1.3.0
    Comment: Obscure your words for social, the web or PDF. Reads normally to people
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"sans-ai-desktop","productName":"Sans AI Desktop","version":"1.3.0","description":"The machine resistant font. Obscure your words for social, the web or PDF.","homepage":"https://www.rmit.edu.au/about/schools-colleges/media-and-communication/industry/sans-ai","main":"electron/main.js","desktopName":"sans-ai-desktop.desktop","author":{"name":"Alvaro Manzanas","email":"contact@amanzanas.com"},"license":"GPL-3.0","private":true,"engines":{"node":">=22"}}
---
