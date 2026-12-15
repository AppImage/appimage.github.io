---
layout: app

permalink: /Opensky/
description: "Control your desktop by voice or text"
license: "MIT"

icons:
  - Opensky/icons/1024x1024/opensky.png

screenshots:
  - Opensky/screenshot.png

authors:
  - name: "saadkamal"
    url: "https://github.com/saadkamal"

links:
  - type: GitHub
    url: saadkamal/opensky
  - type: Download
    url: https://github.com/saadkamal/opensky/releases

desktop:
  Desktop Entry:
    Name: Opensky
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: opensky
    StartupWMClass: Opensky
    X-AppImage-Version: 0.6.2
    Comment: Control your desktop by voice or text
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
    X-AppImage-Payload-License: MIT

electron: {"name":"opensky","productName":"Opensky","version":"0.6.2","private":true,"description":"Control your desktop by voice or text","author":"Saad Kamal and Opensky contributors","main":"app/main.js","dependencies":{"@tesseract.js-data/eng":"1.0.0","electron-updater":"6.8.11","koffi":"^3.5.0","tesseract-wasm":"0.11.0","ws":"^8.23.2"},"license":"MIT","repository":{"type":"git","url":"git+https://github.com/saadkamal/opensky.git"},"homepage":"https://github.com/saadkamal/opensky","bugs":{"url":"https://github.com/saadkamal/opensky/issues"},"engines":{"node":">=22.13.0"},"overrides":{"tar":"8.1.8","minimatch@>=7":"11.0.13"}}
---
