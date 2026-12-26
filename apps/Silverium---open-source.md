---
layout: app

permalink: /Silverium---open-source/
description: "Silverium: Silver Palace Mod Manager and Graphics Hub"
license: "CC0-1.0"

icons:
  - Silverium---open-source/icons/256x256/silverium.png

screenshots:
  - Silverium---open-source/screenshot.png

authors:
  - name: "Three2001"
    url: "https://github.com/Three2001"

links:
  - type: GitHub
    url: Three2001/Silverium---open-source
  - type: Download
    url: https://github.com/Three2001/Silverium---open-source/releases

desktop:
  Desktop Entry:
    Name: Silverium
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: silverium
    StartupWMClass: Silverium
    X-AppImage-Version: 2.3.0
    Comment: 'Silverium: Silver Palace Mod Manager and Graphics Hub'
    Categories: Game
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
    X-AppImage-Payload-License: CC0-1.0

electron: {"name":"silverium","version":"2.3.0","private":true,"description":"Silverium: Silver Palace Mod Manager and Graphics Hub","author":"3","license":"MIT","main":"dist-electron/main.cjs","dependencies":{"7zip-bin":"^5.2.0","chokidar":"^3.6.0","clsx":"^2.1.1","lucide-react":"^0.468.0","node-unrar-js":"^2.0.2","react":"^18.3.1","react-dom":"^18.3.1"}}
---
