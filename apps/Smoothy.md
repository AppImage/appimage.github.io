---
layout: app

permalink: /Smoothy/
description: "Free, open-source editing toolkit: speaker-based multicam, local captions, noise removal and voice/music separation for DaVinci Resolve (and Premiere Pro on Windows and macOS). Everything local, no account required. Optional cloud AI can be turned off in Settings."

icons:
  - Smoothy/icons/1024x1024/smoothyedit.png

screenshots:
  - Smoothy/screenshot.png

authors:
  - name: "alibahrawy"
    url: "https://github.com/alibahrawy"

links:
  - type: GitHub
    url: alibahrawy/smoothyapp
  - type: Download
    url: https://github.com/alibahrawy/smoothyapp/releases

desktop:
  Desktop Entry:
    Name: SmoothyEdit
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: smoothyedit
    StartupWMClass: SmoothyEdit
    X-AppImage-Version: 3.7.0
    Comment: 'Free, open-source editing toolkit: speaker-based multicam, local captions,
      noise removal and voice/music separation for DaVinci Resolve (and Premiere Pro
      on Windows and macOS). Everything local, no account required. Optional cloud AI
      can be turned off in Settings.'
    Categories: Video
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

electron: {"name":"smoothyedit","version":"3.7.0","description":"SmoothyEdit - local multicam editing for Premiere Pro and Resolve Free","main":"out/main/index.js","author":"SmoothyEdit","dependencies":{"@xmldom/xmldom":"0.9.12","adm-zip":"0.6.1","electron-store":"^8.1.0","electron-updater":"^6.8.11","ffmpeg-static":"^5.3.0","ffprobe-static":"^3.1.0","mammoth":"1.13.0","onnxruntime-node":"1.31.1","qrcode-generator":"^2.0.4","sharp":"0.35.6","unpdf":"1.8.1","ws":"^8.23.1"},"homepage":"https://smoothyedit.com"}
---
