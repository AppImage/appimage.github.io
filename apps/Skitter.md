---
layout: app

permalink: /Skitter/
description: "One canvas for you and your agent. A free, open source infinite canvas that AI agents can read, draw on and remember."
license: "MIT"

icons:
  - Skitter/icons/1024x1024/skitter.png

screenshots:
  - Skitter/screenshot.png

authors:
  - name: "ICEQ-JO"
    url: "https://github.com/ICEQ-JO"

links:
  - type: GitHub
    url: ICEQ-JO/skitter
  - type: Download
    url: https://github.com/ICEQ-JO/skitter/releases

desktop:
  Desktop Entry:
    Name: Skitter
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: skitter
    StartupWMClass: skitter
    X-AppImage-Version: 0.12.1
    Comment: One canvas for you and your agent. A free, open source infinite canvas
      that AI agents can read, draw on and remember.
    Categories: Graphics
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

electron: {"name":"skitter","productName":"Skitter","version":"0.12.1","description":"One canvas for you and your agent. A free, open source infinite canvas that AI agents can read, draw on and remember.","license":"MIT","type":"module","main":"main.js","desktopName":"skitter.desktop","author":{"name":"Skitter contributors","email":"noreply@github.com"},"homepage":"https://skitter-canvas.vercel.app","dependencies":{"pdfjs-dist":"6.5.438"}}
---
