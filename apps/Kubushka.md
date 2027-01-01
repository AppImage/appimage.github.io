---
layout: app

permalink: /Kubushka/
description: "A launcher for Kubushka notebooks: an overview of them, and each one in a tab."
license: "MIT"

icons:
  - Kubushka/icons/1024x1024/kubushka.png

screenshots:
  - Kubushka/screenshot.png

authors:
  - name: "Kubushka"
    url: "https://github.com/Kubushka"

links:
  - type: GitHub
    url: Kubushka/Kubushka
  - type: Download
    url: https://github.com/Kubushka/Kubushka/releases

desktop:
  Desktop Entry:
    Name: Kubushka
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: kubushka
    StartupWMClass: kubushka
    X-AppImage-Version: 0.5.0
    Comment: 'A launcher for Kubushka notebooks: an overview of them, and each one in
      a tab.'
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
    X-AppImage-Payload-License: MIT

electron: {"name":"kubushka","productName":"Kubushka","version":"0.5.0","description":"A launcher for Kubushka notebooks: an overview of them, and each one in a tab.","license":"MIT","main":"main.js","private":true,"desktopName":"kubushka.desktop","repository":"github:Kubushka/Kubushka"}
---
