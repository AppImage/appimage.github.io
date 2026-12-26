---
layout: app

permalink: /ScreenCraft/
description: "100% Free Hybrid Electron + WebCodecs auto-zoom screen recorder and multi-clip studio editor"
license: "MIT"

icons:
  - ScreenCraft/icons/1024x1024/screencraft.png

screenshots:
  - ScreenCraft/screenshot.png

authors:
  - name: "toolcraft-labs"
    url: "https://github.com/toolcraft-labs"

links:
  - type: GitHub
    url: toolcraft-labs/screencraft
  - type: Download
    url: https://github.com/toolcraft-labs/screencraft/releases

desktop:
  Desktop Entry:
    Name: ScreenCraft
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: screencraft
    StartupWMClass: ScreenCraft
    X-AppImage-Version: 0.1.0
    Comment: 100% Free Hybrid Electron + WebCodecs auto-zoom screen recorder and multi-clip
      studio editor
    Categories: AudioVideo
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

electron: {"name":"screencraft","version":"0.1.0","description":"100% Free Hybrid Electron + WebCodecs auto-zoom screen recorder and multi-clip studio editor","author":"ScreenCraft Contributors","license":"MIT","main":"dist-electron/main.cjs","private":true,"dependencies":{"immer":"^10.1.1","lucide-react":"^0.475.0","mediabunny":"^1.24.0","react":"^19.0.0","react-dom":"^19.0.0","uiohook-napi":"^1.5.4","zundo":"^2.3.0","zustand":"^5.0.3"}}
---
