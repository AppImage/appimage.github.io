---
layout: app

permalink: /AULA_Control/
description: "Unofficial companion app for AULA F75, F75 Pro and F87 keyboards: battery, lighting effects and per-key RGB."

icons:
  - AULA_Control/icons/512x512/aula-control.png

screenshots:
  - AULA_Control/screenshot.png

authors:
  - name: "FaizAsta"
    url: "https://github.com/FaizAsta"

links:
  - type: GitHub
    url: FaizAsta/Aula-Control
  - type: Download
    url: https://github.com/FaizAsta/Aula-Control/releases

desktop:
  Desktop Entry:
    Name: Aula Control
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: aula-control
    StartupWMClass: Aula Control
    X-AppImage-Version: 1.5.8
    Comment: 'Unofficial companion app for AULA F75, F75 Pro and F87 keyboards: battery,
      lighting effects and per-key RGB.'
    Categories: Utility
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|FaizAsta|Aula-F75-software|latest|Aula-Control-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25

electron: {"name":"aula-control","productName":"Aula Control","version":"1.5.8","description":"Unofficial companion app for AULA F75, F75 Pro and F87 keyboards: battery, lighting effects and per-key RGB.","main":"main.js","author":"","license":"GPL-3.0-only","homepage":"https://github.com/FaizAsta/Aula-F75-software","aulaControl":{"updateRepo":"FaizAsta/Aula-F75-software"},"private":true}
---
