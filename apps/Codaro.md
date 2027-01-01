---
layout: app

permalink: /Codaro/
description: "Notes for programmers and engineers, kept as Markdown files on your computer"
license: "GPL-3.0"

icons:
  - Codaro/icons/128x128/codaro.png

screenshots:
  - Codaro/screenshot.png

authors:
  - name: "marteen-brz"
    url: "https://github.com/marteen-brz"

links:
  - type: GitHub
    url: marteen-brz/Codaro
  - type: Download
    url: https://github.com/marteen-brz/Codaro/releases

desktop:
  Desktop Entry:
    Name: Codaro
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: codaro
    StartupWMClass: codaro
    X-AppImage-Version: 0.2.4
    GenericName: Notes
    Keywords: notes
    StartupNotify: true
    Comment: Notes for programmers and engineers, kept as Markdown files on your computer
    Categories: Office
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"codaro","productName":"Codaro","version":"0.2.4","description":"Notes for programmers and engineers, kept as Markdown files on your computer","homepage":"https://example.com/codaro","author":"Bryann","license":"GPL-3.0-only","private":true,"desktopName":"codaro.desktop","main":"src/main.js"}
---
