---
layout: app

permalink: /Nirvana_Desktop/
description: "Nirvana Desktop: the desktop workspace for Nirvana-OS."

icons:
  - Nirvana_Desktop/icons/1024x1024/nirvana-desktop.png

screenshots:
  - Nirvana_Desktop/screenshot.png

authors:
  - name: "gutomec"
    url: "https://github.com/gutomec"

links:
  - type: GitHub
    url: gutomec/nirvana-desktop
  - type: Download
    url: https://github.com/gutomec/nirvana-desktop/releases

desktop:
  Desktop Entry:
    Name: Nirvana Desktop
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: nirvana-desktop
    StartupWMClass: Nirvana Desktop
    X-AppImage-Version: 0.1.36
    Comment: 'Nirvana Desktop: the desktop workspace for Nirvana-OS.'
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
    X-AppImage-Glibc-Required: GLIBC_2.28

electron: {"name":"nirvana-desktop","productName":"Nirvana Desktop","version":"0.1.36","description":"Nirvana Desktop: the desktop workspace for Nirvana-OS.","license":"Apache-2.0","author":"Luiz Gustavo Vieira Rodrigues","homepage":"https://squads.sh","main":"out/main/index.js","dependencies":{"@lydell/node-pty":"1.2.0-beta.18","@lydell/node-pty-linux-x64":"1.2.0-beta.18","sherpa-onnx-node":"2.0.3","sherpa-onnx-linux-x64":"2.0.3"}}
---
