---
layout: app

permalink: /Noyau/
description: "Noyau desktop app: a native window onto a Noyau server (this machine, WSL2 or remote)."
license: "AGPL-3.0"

icons:
  - Noyau/icons/128x128/noyau-desktop.png

screenshots:
  - Noyau/screenshot.png

authors:
  - name: "getnoyau"
    url: "https://github.com/getnoyau"

links:
  - type: GitHub
    url: getnoyau/noyau
  - type: Download
    url: https://github.com/getnoyau/noyau/releases

desktop:
  Desktop Entry:
    Name: Noyau
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: noyau-desktop
    StartupWMClass: Noyau
    X-AppImage-Version: 0.313.1
    Comment: 'Noyau desktop app: a native window onto a Noyau server (this machine,
      WSL2 or remote).'
    MimeType: x-scheme-handler/noyau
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
    X-AppImage-Payload-License: AGPL-3.0

electron: {"name":"noyau-desktop","productName":"Noyau","version":"0.313.1","description":"Noyau desktop app: a native window onto a Noyau server (this machine, WSL2 or remote).","license":"AGPL-3.0-only","author":"Noyau","homepage":"https://github.com/getnoyau/noyau#readme","private":true,"type":"commonjs","main":"main.cjs","overrides":{"tar":"^8.1.0","minimatch":"^11.0.10","glob":"^15.0.0"}}
---
