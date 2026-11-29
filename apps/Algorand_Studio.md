---
layout: app

permalink: /Algorand_Studio/
description: "Graphic IDE for Algorand smart contract development"
license: "GPL-3.0"

icons:
  - Algorand_Studio/icons/128x128/algorand-studio.png

screenshots:
  - Algorand_Studio/screenshot.png

authors:
  - name: "ObsidianLabs"
    url: "https://github.com/ObsidianLabs"

links:
  - type: GitHub
    url: ObsidianLabs/AlgorandStudio
  - type: Download
    url: https://github.com/ObsidianLabs/AlgorandStudio/releases

desktop:
  Desktop Entry:
    Name: Algorand Studio
    Exec: AppRun
    Terminal: false
    Type: Application
    Icon: algorand-studio
    StartupWMClass: Algorand Studio
    X-AppImage-Version: 0.3.0
    Comment: Graphic IDE for Algorand smart contract development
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
    X-AppImage-Glibc-Required: GLIBC_2.16
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"algorand-studio","description":"Graphic IDE for Algorand smart contract development","version":"0.3.0","author":{"name":"Algorand Studio","email":"phil.li@obsidians.io","url":"https://obsidians.io"},"license":"GPL-3.0","private":true,"homepage":"./","main":"build/main/index.js","engines":{"node":"12"},"dependencies":{"algosdk":"1.7.2","fs-extra":"^8.1.0","keytar":"^5.6.0","monaco-ace-tokenizer":"^0.2.0","node-pty":"^0.9.0","node-sass":"^4.14.1","strip-ansi":"^6.0.0","trash":"^6.0.0"},"workspaces":["../electron-components/packages/*","../algorand-components/packages/*"],"browserslist":{"production":[">0.2%","not dead","not ie <= 11","not op_mini all"],"development":["last 1 chrome version","last 1 firefox version","last 1 safari version"]}}
---
