---
layout: app

permalink: /ZumiBot/
description: "Manage Claude Code agents and chat with them"

icons:
  - ZumiBot/icons/512x512/zumibot.png

screenshots:
  - ZumiBot/screenshot.png

authors:
  - name: "MhdAljuboori"
    url: "https://github.com/MhdAljuboori"

links:
  - type: GitHub
    url: MhdAljuboori/ZumiBot
  - type: Download
    url: https://github.com/MhdAljuboori/ZumiBot/releases

desktop:
  Desktop Entry:
    Name: ZumiBot
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: zumibot
    StartupWMClass: ZumiBot
    X-AppImage-Version: 0.2.1
    Comment: Manage Claude Code agents and chat with them
    MimeType: x-scheme-handler/zumibot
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
    X-AppImage-Glibc-Required: GLIBC_2.25

electron: {"name":"zumibot","productName":"ZumiBot","version":"0.2.1","private":true,"license":"SEE LICENSE IN ../LICENSE","description":"Manage Claude Code agents and chat with them","author":{"name":"Mohammed Al-Juboori","email":"mohammed.aljuboori@workiom.com"},"homepage":"https://github.com/MhdAljuboori/ZumiBot","main":"out/main/index.js","engines":{"node":">=22"},"dependencies":{"sherpa-onnx":"2.0.3"}}
---
