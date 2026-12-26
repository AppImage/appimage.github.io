---
layout: app

permalink: /Shelfish/
description: "Shelfish: save the things worth your free time, then do them one at a time."
license: "GPL-3.0"

icons:
  - Shelfish/icons/512x512/shelfish.png

screenshots:
  - Shelfish/screenshot.png

authors:
  - name: "yuvraj-malethia"
    url: "https://github.com/yuvraj-malethia"

links:
  - type: GitHub
    url: yuvraj-malethia/Shelfish
  - type: Download
    url: https://github.com/yuvraj-malethia/Shelfish/releases

desktop:
  Desktop Entry:
    Name: Shelfish
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: shelfish
    StartupWMClass: Shelfish
    X-AppImage-Version: 3.3.0
    Keywords: bookmarks
    Comment: 'Shelfish: save the things worth your free time, then do them one at a
      time.'
    Categories: Office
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"shelfish","productName":"Shelfish","version":"3.3.0","description":"Shelfish: save the things worth your free time, then do them one at a time.","main":"src/main.js","author":"Yuvraj Malethia","private":true,"homepage":"https://github.com/yuvraj-malethia/Shelfish","bugs":{"url":"https://github.com/yuvraj-malethia/Shelfish/issues/new?template=problem.yml"},"license":"GPL-3.0-or-later","repository":{"type":"git","url":"https://github.com/yuvraj-malethia/Shelfish.git"}}
---
