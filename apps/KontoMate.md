---
layout: app

permalink: /KontoMate/
description: "Free, open-source personal finance and investment tracker that keeps your data on your own computer."
license: "MIT"

icons:
  - KontoMate/icons/1024x1024/kontomate.png

screenshots:
  - KontoMate/screenshot.png

authors:
  - name: "hadesflow-ai"
    url: "https://github.com/hadesflow-ai"

links:
  - type: GitHub
    url: hadesflow-ai/kontomate
  - type: Download
    url: https://github.com/hadesflow-ai/kontomate/releases

desktop:
  Desktop Entry:
    Name: KontoMate
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: kontomate
    StartupWMClass: KontoMate
    X-AppImage-Version: 0.1.2
    Comment: Free, open-source personal finance and investment tracker that keeps your
      data on your own computer.
    Categories: Finance
  AppImageHub:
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
    X-AppImage-Payload-License: MIT

electron: {"name":"kontomate","productName":"KontoMate","version":"0.1.2","description":"Free, open-source personal finance and investment tracker that keeps your data on your own computer.","author":"HadesFlow","license":"MIT","homepage":"https://kontomate.com","type":"module","main":"dist-electron/main.mjs","dependencies":{"@electric-sql/pglite":"^0.2.17","electron-updater":"^6.8.11"}}
---
