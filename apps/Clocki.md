---
layout: app

permalink: /Clocki/
description: "A tiny always-on-top timer overlay for tracking daily focus hours."

icons:
  - Clocki/icons/256x256/clocki.png

screenshots:
  - Clocki/screenshot.png

authors:
  - name: "MasihMoafi"
    url: "https://github.com/MasihMoafi"

links:
  - type: GitHub
    url: MasihMoafi/clocki
  - type: Download
    url: https://github.com/MasihMoafi/clocki/releases

desktop:
  Desktop Entry:
    Name: Clocki
    Exec: AppRun --ozone-platform=x11 %U
    Terminal: false
    Type: Application
    Icon: clocki
    StartupWMClass: Clocki
    X-AppImage-Version: 1.2.1
    Comment: A tiny always-on-top timer overlay for tracking daily focus hours.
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

electron: {"name":"clocki","version":"1.2.1","description":"Minimal floating work timer overlay","author":{"name":"Masih Moafi","email":"hi@masihmoafi.com"},"license":"MIT","homepage":"https://github.com/MasihMoafi/clocki","repository":{"type":"git","url":"https://github.com/MasihMoafi/clocki.git"},"main":"dist/main.js"}
---
