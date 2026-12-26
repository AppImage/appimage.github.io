---
layout: app

permalink: /Breeze_Code/
description: "Blazing Fast Muti Agent IDE"

icons:
  - Breeze_Code/icons/1000x1000/breeze-code.png

screenshots:
  - Breeze_Code/screenshot.png

authors:
  - name: "itsphatto"
    url: "https://github.com/itsphatto"

links:
  - type: GitHub
    url: itsphatto/BreezeCode
  - type: Download
    url: https://github.com/itsphatto/BreezeCode/releases

desktop:
  Desktop Entry:
    Name: Breeze Code
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: breeze-code
    StartupWMClass: Breeze Code
    X-AppImage-Version: 1.2.6
    Comment: Blazing Fast Muti Agent IDE
    MimeType: x-scheme-handler/breeze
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
    X-AppImage-Glibc-Required: GLIBC_2.34

electron: {"name":"breeze-code","private":true,"version":"1.2.6","description":"Blazing Fast Muti Agent IDE","author":"itsphatto","license":"SEE LICENSE IN LICENSE","main":"src/main/main.js","repository":{"type":"git","url":"https://github.com/itsphatto/BreezeCode.git"},"dependencies":{"electron-updater":"^6.8.9","emmet":"^2.4.11","lib0":"^0.2.120","morphicons":"^2.0.0","y-protocols":"^1.0.7","yjs":"^13.6.33"}}
---
