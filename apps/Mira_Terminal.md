---
layout: app

permalink: /Mira_Terminal/
description: "The map of your project, and one coding agent per branch"
license: "MIT"

icons:
  - Mira_Terminal/icons/1024x1024/mira-terminal.png

screenshots:
  - Mira_Terminal/screenshot.png

authors:
  - name: "mira-foundry"
    url: "https://github.com/mira-foundry"

links:
  - type: GitHub
    url: mira-foundry/mira-terminal
  - type: Download
    url: https://github.com/mira-foundry/mira-terminal/releases

desktop:
  Desktop Entry:
    Name: Mira Terminal
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: mira-terminal
    StartupWMClass: Mira Terminal
    X-AppImage-Version: 0.1.33
    Comment: The map of your project, and one coding agent per branch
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
    X-AppImage-Payload-License: MIT

electron: {"name":"mira-terminal","productName":"Mira Terminal","version":"0.1.33","private":true,"description":"The map of your project, and one coding agent per branch","license":"MIT","author":"Mira Foundry","homepage":"https://github.com/mira-foundry/mira-terminal#readme","repository":{"type":"git","url":"git+https://github.com/mira-foundry/mira-terminal.git"},"bugs":{"url":"https://github.com/mira-foundry/mira-terminal/issues"},"main":"./out/main/index.js","packageManager":"pnpm@12.14.0","engines":{"node":">=24"},"dependencies":{"@xterm/addon-fit":"0.11.0","@xterm/addon-web-links":"0.12.0","@xterm/addon-webgl":"0.19.0","@xterm/xterm":"6.0.0","electron-updater":"^6.8.11","monaco-editor":"0.58.0","node-pty":"1.1.0","qrcode":"1.5.4","sherpa-onnx-node":"2.0.3","ws":"8.23.1","zustand":"^5.1.0"}}
---
