---
layout: app

permalink: /x21Lab/
description: "x21Lab - poste de travail local : arborescence du projet, vue git, editeur leger, terminal, navigateur integre et agent IA"

icons:
  - x21Lab/icons/128x128/x21lab.png

screenshots:
  - x21Lab/screenshot.png

authors:
  - name: "swisscoretech"
    url: "https://github.com/swisscoretech"

links:
  - type: GitHub
    url: swisscoretech/x21lab
  - type: Download
    url: https://github.com/swisscoretech/x21lab/releases

desktop:
  Desktop Entry:
    Name: x21Lab
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: x21lab
    StartupWMClass: x21lab
    X-AppImage-Version: 1.0.1
    Comment: 'x21Lab - poste de travail local : arborescence du projet, vue git, editeur
      leger, terminal, navigateur integre et agent IA'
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
    X-AppImage-Glibc-Required: GLIBC_2.34

electron: {"name":"x21lab","version":"1.0.1","private":true,"description":"x21Lab - poste de travail local : arborescence du projet, vue git, editeur leger, terminal, navigateur integre et agent IA","main":"./out/main/index.js","license":"UNLICENSED","author":"Swiss Core Tech Sàrl","homepage":"https://x21lab.com","desktopName":"x21lab.desktop","dependencies":{"bytenode":"2.1.0","serialport":"^13.0.0"},"optionalDependencies":{"node-pty":"^1.1.0"},"allowScripts":{"electron@44.7.0":true,"node-pty@1.1.0":true,"esbuild@0.25.12":true,"esbuild@0.28.2":true,"@serialport/bindings-cpp@13.0.0":true,"electron-winstaller@5.4.0":true}}
---
