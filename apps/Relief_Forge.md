---
layout: app

permalink: /Relief_Forge/
description: "Turn a picture into a carvable relief: height maps and STLs for CNC, laser, 3D printing and moulds."

icons:
  - Relief_Forge/icons/512x512/relief-forge.png

screenshots:
  - Relief_Forge/screenshot.png

authors:
  - name: "SnazzyGaz"
    url: "https://github.com/SnazzyGaz"

links:
  - type: GitHub
    url: SnazzyGaz/Relief-Forge
  - type: Download
    url: https://github.com/SnazzyGaz/Relief-Forge/releases

desktop:
  Desktop Entry:
    Name: Relief Forge
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: relief-forge
    StartupWMClass: relief-forge
    X-AppImage-Version: 3.0.0
    Comment: 'Turn a picture into a carvable relief: height maps and STLs for CNC, laser,
      3D printing and moulds.'
    Categories: Graphics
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

electron: {"name":"relief-forge","productName":"Relief Forge","desktopName":"relief-forge.desktop","version":"3.0.0","description":"Turn a picture into a carvable relief: height maps and STLs for CNC, laser, 3D printing and moulds.","main":"main.js","private":true,"author":"SnazzyGaz","license":"SEE LICENSE IN ../LICENSE","homepage":"https://github.com/SnazzyGaz/Relief-Forge","dependencies":{"electron-updater":"^6.8.11","onnxruntime-node":"1.30.0"},"repository":{"type":"git","url":"https://github.com/SnazzyGaz/Relief-Forge.git"}}
---
