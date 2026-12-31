---
layout: app

permalink: /TALOS/
description: "Design parts with AI agents and check them in 3D"
license: "MIT"

icons:
  - TALOS/icons/128x128/talos.png

screenshots:
  - TALOS/screenshot.png

authors:
  - name: "talosatelier"
    url: "https://github.com/talosatelier"

links:
  - type: GitHub
    url: talosatelier/talos
  - type: Download
    url: https://github.com/talosatelier/talos/releases

desktop:
  Desktop Entry:
    Name: TALOS
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: talos
    StartupWMClass: talos
    X-AppImage-Version: 0.3.0
    Comment[es]: Diseña piezas con agentes de IA y compruébalas en 3D
    Comment: Design parts with AI agents and check them in 3D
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT

electron: {"name":"talos-ventana-pagina","productName":"TALOS","version":"0.3.0","private":true,"description":"The TALOS desktop app: design parts with AI agents and check them in 3D.","license":"MIT","type":"module","main":"dist/electron/main.cjs","engines":{"node":">=22.18"},"dependencies":{"@fontsource/jetbrains-mono":"5.3.0","fluorokit":"0.2.0","react":"19.3.1","react-dom":"19.3.1","three":"0.187.0"},"homepage":"https://github.com/talosatelier/talos","desktopName":"talos.desktop"}
---
