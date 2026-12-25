---
layout: app

permalink: /Capturador/
description: "Capture, annotate and save screenshots"
license: "MIT"

icons:
  - Capturador/icons/scalable/capturador.svg

screenshots:
  - Capturador/screenshot.png

authors:
  - name: "javicordero"
    url: "https://github.com/javicordero"

links:
  - type: GitHub
    url: javicordero/capturador
  - type: Download
    url: https://github.com/javicordero/capturador/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Capturador
    GenericName: Screen Capture Tool
    GenericName[es]: Herramienta de captura de pantalla
    Comment: Capture, annotate and save screenshots
    Comment[es]: Captura, anota y guarda capturas de pantalla
    Exec: capturador
    Icon: capturador
    Terminal: false
    Categories: Utility
    Keywords: screenshot
    Keywords[es]: captura
    StartupNotify: true
    StartupWMClass: com.capturador.Capturador
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|javicordero|capturador|latest|Capturador-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT
---
