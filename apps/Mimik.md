---
layout: app

permalink: /Mimik/
description: "Turns your clicks into step-by-step guides with annotated screenshots"
license: "MIT"

icons:
  - Mimik/icons/128x128/mimik.png

screenshots:
  - Mimik/screenshot.png

authors:
  - name: "westpoint-io"
    url: "https://github.com/westpoint-io"

links:
  - type: GitHub
    url: westpoint-io/mimik
  - type: Download
    url: https://github.com/westpoint-io/mimik/releases

desktop:
  Desktop Entry:
    Name: Mimik
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: mimik
    StartupWMClass: Mimik
    X-AppImage-Version: 1.3.0
    Comment: Turns your clicks into step-by-step guides with annotated screenshots
    MimeType: application/x-mimik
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT

electron: {"name":"mimik","version":"1.3.0","private":true,"license":"MIT","type":"module","main":"out/main/index.js","dependencies":{"@fontsource/poppins":"^5.3.0","@mimik/capture-native":"workspace:*","@mimik/core":"workspace:*","@mimik/ui":"workspace:*","dexie":"^4.4.7","electron-updater":"^6.8.11","get-windows":"^9.3.0","lucide-react":"^1.86.0","node-screenshots":"^0.2.8","react":"^19.3.1","react-dom":"^19.3.1","uiohook-napi":"^1.5.5","xstate":"^5.33.4"},"description":"Turns your clicks into step-by-step guides with annotated screenshots","author":{"name":"Westpoint","email":"hello@westpoint.io"},"productName":"Mimik","homepage":"https://github.com/westpoint-io/mimik"}
---
