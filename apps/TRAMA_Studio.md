---
layout: app

permalink: /TRAMA_Studio/
description: "Estudio de producción audiovisual con IA."

icons:
  - TRAMA_Studio/icons/1024x1024/trama-studio.png

screenshots:
  - TRAMA_Studio/screenshot.png

authors:
  - name: "josechkonn"
    url: "https://github.com/josechkonn"

links:
  - type: GitHub
    url: josechkonn/trama-studio
  - type: Download
    url: https://github.com/josechkonn/trama-studio/releases

desktop:
  Desktop Entry:
    Name: TRAMA Studio
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: trama-studio
    StartupWMClass: TRAMA Studio
    X-AppImage-Version: 1.8.0
    Comment: Estudio de producción audiovisual con IA.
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

electron: {"name":"trama-studio","version":"1.8.0","private":true,"type":"module","main":"electron/main.js","dependencies":{"@anthropic-ai/claude-agent-sdk":"^0.3.319","bluebird":"^3.7.2","clsx":"^2.1.1","cors":"^2.8.5","electron-updater":"^6.8.11","express":"^5.1.0","lucide-react":"^1.16.0","playwright-core":"^1.64.0","react":"^19.2.4","react-dom":"^19.2.4","tailwind-merge":"^3.5.0"},"description":"Estudio de producción audiovisual con IA.","author":{"name":"TRAMA Studio","email":"josealechaconguerrero@gmail.com"}}
---
