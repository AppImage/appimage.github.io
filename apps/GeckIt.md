---
layout: app

permalink: /GeckIt/
description: "Correct text, dictate it, and talk to Claude Code, from one small window"

icons:
  - GeckIt/icons/128x128/geckit.png

screenshots:
  - GeckIt/screenshot.png

authors:
  - name: "anetrebskii"
    url: "https://github.com/anetrebskii"

links:
  - type: GitHub
    url: anetrebskii/geckit
  - type: Download
    url: https://github.com/anetrebskii/geckit/releases

desktop:
  Desktop Entry:
    Name: GeckIt
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: geckit
    StartupWMClass: GeckIt
    X-AppImage-Version: 1.356.0
    Comment: Correct text, dictate it, and talk to Claude Code, from one small window
    MimeType: x-scheme-handler/geckit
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
    X-AppImage-Glibc-Required: GLIBC_2.43

electron: {"name":"geckit","version":"1.356.0","description":"Correct text, dictate it, and talk to Claude Code, from one small window","homepage":"https://github.com/anetrebskii/geckit","repository":{"type":"git","url":"git+https://github.com/anetrebskii/geckit.git"},"license":"FSL-1.1-MIT","author":{"name":"Alex Netrebskii","email":"aleks.netrebskii@gmail.com","url":"https://github.com/anetrebskii"},"type":"module","main":"./out/main/index.js","dependencies":{"@sentry/browser":"^11.16.0","@sentry/electron":"^8.4.0","electron-log":"^5.4.4","electron-updater":"^6.8.11","firebase":"^13.4.0","node-datachannel":"0.33.6","playwright-core":"1.62.0","pngjs":"5.0.0","qrcode":"^1.5.4","ws":"^8.23.0"}}
---
