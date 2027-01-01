---
layout: app

permalink: /Uvi/
description: "Personal AI voice companion with a 3D avatar"
license: "MIT"

icons:
  - Uvi/icons/128x128/uvi.png

screenshots:
  - Uvi/screenshot.png

authors:
  - name: "uviapp"
    url: "https://github.com/uviapp"

links:
  - type: GitHub
    url: uviapp/uvi
  - type: Download
    url: https://github.com/uviapp/uvi/releases

desktop:
  Desktop Entry:
    Name: Uvi
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: uvi
    StartupWMClass: Uvi
    X-AppImage-Version: 1.2.0
    Comment: Personal AI voice companion with a 3D avatar
    Categories: Utility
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
    X-AppImage-Glibc-Required: GLIBC_2.27
    X-AppImage-Payload-License: MIT

electron: {"name":"uvi","productName":"Uvi","version":"1.2.0","description":"Personal AI voice companion with a 3D avatar","main":"./out/main/index.js","author":"Uvi","license":"MIT","private":true,"homepage":"https://uviapp.ai","dependencies":{"@ai-sdk/anthropic":"3.0.84","@ai-sdk/google":"3.0.82","@ai-sdk/mcp":"^2.0.2","@ai-sdk/openai":"3.0.71","@ai-sdk/openai-compatible":"^2.0.51","@electron-toolkit/preload":"^3.0.2","@electron-toolkit/utils":"^4.0.0","@elevenlabs/elevenlabs-js":"^2.54.0","@mozilla/readability":"^0.6.0","@npmcli/arborist":"^9.8.0","adm-zip":"^0.5.18","ai":"^6.0.206","any-ascii":"^0.3.3","electron-store":"^8.2.0","electron-updater":"^6.3.9","js-yaml":"^5.2.1","linkedom":"^0.18.12","mammoth":"^1.12.0","officeparser":"^7.8.0","onnxruntime-node":"1.23.2","pacote":"^21.5.1","unpdf":"^1.6.2","zod":"^4.4.3"}}
---
