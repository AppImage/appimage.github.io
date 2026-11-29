---
layout: app

permalink: /OwnBase/
description: "OwnBase — self-hosted team chat"

icons:
  - OwnBase/icons/256x256/ownbase.png

screenshots:
  - OwnBase/screenshot.png

authors:
  - name: "Blazeiscoding"
    url: "https://github.com/Blazeiscoding"

links:
  - type: GitHub
    url: Blazeiscoding/OwnBase
  - type: Download
    url: https://github.com/Blazeiscoding/OwnBase/releases

desktop:
  Desktop Entry:
    Name: OwnBase
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: ownbase
    StartupWMClass: OwnBase
    X-AppImage-Version: 0.2.0-alpha.71
    Comment: OwnBase — self-hosted team chat
    MimeType: x-scheme-handler/ownbase
    Categories: Network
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

electron: {"name":"OwnBase","version":"0.2.0-alpha.71","private":true,"type":"module","main":"./out/main/index.js","description":"OwnBase — self-hosted team chat","author":"OwnBase contributors","homepage":"https://ownbase.site","dependencies":{"@fastify/cors":"^11.4.3","bonjour-service":"^1.3.0","electron-updater":"^6.8.11","fastify":"^5.12.8","ws":"^8.23.0","zod":"^4.6.7"}}
---
