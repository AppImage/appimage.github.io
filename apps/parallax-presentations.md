---
layout: app

permalink: /parallax-presentations/
description: "Parallax is a slide editor. Put live graphs, physics and circuit diagrams, equations and 3D molecules on a slide, and move them while you present."
license: "AGPL-3.0"

icons:
  - parallax-presentations/icons/128x128/parallax.png

screenshots:
  - parallax-presentations/screenshot.png

authors:
  - name: "jbirky"
    url: "https://github.com/jbirky"

links:
  - type: GitHub
    url: jbirky/parallax-presentations
  - type: Download
    url: https://github.com/jbirky/parallax-presentations/releases

desktop:
  Desktop Entry:
    Name: Parallax
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: parallax
    StartupWMClass: Parallax
    X-AppImage-Version: 1.1.1
    Comment: Parallax is a slide editor. Put live graphs, physics and circuit diagrams,
      equations and 3D molecules on a slide, and move them while you present.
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
    X-AppImage-Payload-License: AGPL-3.0

electron: {"name":"parallax-presentations","version":"1.1.1","private":true,"description":"A WYSIWYG presentation editor powered by reveal.js","homepage":"https://parallax-presentations.com","author":{"name":"jbirky","email":"jbirky@users.noreply.github.com"},"main":"electron/main.js","workspaces":["server","client"],"productName":"Parallax","desktopName":"parallax.desktop"}
---
