---
layout: app

permalink: /Monochrome_Desktop/
description: "Unofficial Linux, Windows x64, and macOS Apple Silicon desktop client for Monochrome Music"

icons:
  - Monochrome_Desktop/icons/512x512/monochrome-desktop.png

screenshots:
  - Monochrome_Desktop/screenshot.png

authors:
  - name: "tahzibshikhor"
    url: "https://github.com/tahzibshikhor"

links:
  - type: GitHub
    url: tahzibshikhor/Monochrome-Desktop
  - type: Download
    url: https://github.com/tahzibshikhor/Monochrome-Desktop/releases

desktop:
  Desktop Entry:
    Name: Monochrome
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: monochrome-desktop
    StartupWMClass: Monochrome
    X-AppImage-Version: 0.2.32
    entry: "[object Object]"
    Comment: Unofficial Linux, Windows x64, and macOS Apple Silicon desktop client for
      Monochrome Music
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
    X-AppImage-Glibc-Required: GLIBC_2.34

electron: {"name":"monochrome-desktop","productName":"Monochrome","version":"0.2.32","description":"Unofficial Linux, Windows x64, and macOS Apple Silicon desktop client for Monochrome Music","main":"main.js","author":"Monochrome Desktop Port","license":"Apache-2.0","dependencies":{}}
---
