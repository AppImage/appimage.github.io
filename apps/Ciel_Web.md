---
layout: app

permalink: /Ciel_Web/
description: "Ciel for Windows, macOS and Linux"
license: "GPL-3.0"

icons:
  - Ciel_Web/icons/1024x1024/ciel.png

screenshots:
  - Ciel_Web/screenshot.png

authors:
  - name: "diimhaze"
    url: "https://github.com/diimhaze"

links:
  - type: GitHub
    url: diimhaze/Ciel-Web
  - type: Download
    url: https://github.com/diimhaze/Ciel-Web/releases

desktop:
  Desktop Entry:
    Name: Ciel
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: ciel
    StartupWMClass: Ciel
    X-AppImage-Version: 2.0.6.7
    Comment: Ciel for Windows, macOS and Linux
    MimeType: x-scheme-handler/ciel
    Categories: AudioVideo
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

electron: {"name":"@ciel/desktop","private":true,"version":"2.0.6","description":"Ciel for Windows, macOS and Linux","homepage":"https://ciel.party","author":{"name":"haze","email":"369184796+diimhaze@users.noreply.github.com"},"main":"out/main.cjs","versionCode":7}
---
