---
layout: app

permalink: /AI_Music_Studio/
description: "AI Music Studio - free, open-source music studio with local AI song and loop generation"
license: "GPL-3.0"

icons:
  - AI_Music_Studio/icons/512x512/ai-music-studio.png

screenshots:
  - AI_Music_Studio/screenshot.png

authors:
  - name: "pierrecinema"
    url: "https://github.com/pierrecinema"

links:
  - type: GitHub
    url: pierrecinema/ai-music-studio
  - type: Download
    url: https://github.com/pierrecinema/ai-music-studio/releases

desktop:
  Desktop Entry:
    Name: AI Music Studio
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: ai-music-studio
    StartupWMClass: AI Music Studio
    X-AppImage-Version: 1.0.25
    Comment: AI Music Studio - free, open-source music studio with local AI song and
      loop generation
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"desktop","version":"1.0.25","description":"AI Music Studio - free, open-source music studio with local AI song and loop generation","homepage":"https://github.com/pierrecinema/ai-music-studio","author":"pierrecinema","private":true,"main":"./out/main/index.js","dependencies":{"@anthropic-ai/sdk":"^0.30.0","electron-log":"^5.1.2","electron-updater":"^6.1.7","i18next":"^23.7.11","i18next-electron-fs-backend":"^3.0.1","nanoid":"^5.0.7","openai":"^4.26.0","react":"^18.2.0","react-dom":"^18.2.0","react-i18next":"^14.0.1","tone":"^14.7.77","zustand":"^4.4.7"}}
---
