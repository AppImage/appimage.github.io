---
layout: app

permalink: /Adar/
description: "Adar — a fast, visual Git client for any repository (public or private)"
license: "MIT"

icons:
  - Adar/icons/1024x1024/adar.png

screenshots:
  - Adar/screenshot.png

authors:
  - name: "mikelgarciaurbina"
    url: "https://github.com/mikelgarciaurbina"

links:
  - type: GitHub
    url: mikelgarciaurbina/adar
  - type: Download
    url: https://github.com/mikelgarciaurbina/adar/releases

desktop:
  Desktop Entry:
    Name: Adar
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: adar
    StartupWMClass: Adar
    X-AppImage-Version: 0.34.1
    Comment: Adar — a fast, visual Git client for any repository (public or private)
    MimeType: text/markdown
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
    X-AppImage-Glibc-Required: GLIBC_2.42
    X-AppImage-Payload-License: MIT

electron: {"name":"adar","productName":"Adar","version":"0.34.1","description":"Adar — a fast, visual Git client for any repository (public or private)","author":"Mikel García","license":"MIT","homepage":"https://github.com/mikelgarciaurbina/adar","repository":{"type":"git","url":"https://github.com/mikelgarciaurbina/adar.git"},"main":"./out/main/index.js","private":true,"type":"commonjs","dependencies":{"node-pty":"^1.1.0"}}
---
