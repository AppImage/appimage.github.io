---
layout: app

permalink: /AIChat-UI/
description: "AIUI Desktop Application"
license: "MIT"

icons:
  - AIChat-UI/icons/1021x1021/aiui.png

screenshots:
  - AIChat-UI/screenshot.png

authors:
  - name: "JHCWColin"
    url: "https://github.com/JHCWColin"

links:
  - type: GitHub
    url: JHCWColin/AIChat-UI
  - type: Download
    url: https://github.com/JHCWColin/AIChat-UI/releases

desktop:
  Desktop Entry:
    Name: AIUI
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: aiui
    StartupWMClass: AIUI
    X-AppImage-Version: 11.2.1
    Comment: AIUI Desktop Application
    Categories: Utility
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT

electron: {"name":"aiui","version":"11.2.1","description":"AIUI Desktop Application","author":"JHCWColin","main":"src/main/main.js","dependencies":{"@supabase/supabase-js":"2.103.0","electron-updater":"^6.8.9","onnxruntime-web":"^1.27.0","unpdf":"2.2.3","ws":"^8.21.1"}}
---
