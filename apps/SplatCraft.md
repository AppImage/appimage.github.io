---
layout: app

permalink: /SplatCraft/
description: "Cross-platform Gaussian Splatting studio"
license: "MIT"

icons:
  - SplatCraft/icons/1024x1024/splatcraft.png

screenshots:
  - SplatCraft/screenshot.png

authors:
  - name: "fabianfreund"
    url: "https://github.com/fabianfreund"

links:
  - type: GitHub
    url: fabianfreund/SplatCraft
  - type: Download
    url: https://github.com/fabianfreund/SplatCraft/releases

desktop:
  Desktop Entry:
    Name: SplatCraft
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: splatcraft
    StartupWMClass: SplatCraft
    X-AppImage-Version: 0.1.3
    Comment: Cross-platform Gaussian Splatting studio
    Categories: Graphics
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
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: MIT

electron: {"name":"@splatcraft/desktop","productName":"SplatCraft","version":"0.1.3","description":"Cross-platform Gaussian Splatting studio","author":"Fabian Builds","homepage":"https://github.com/fabianfreund/SplatCraft","private":true,"type":"module","main":"out/main/index.js","dependencies":{"electron-updater":"6.8.11","sharp":"^0.35.5","zod":"^4.6.7"}}
---
