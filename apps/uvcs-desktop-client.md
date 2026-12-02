---
layout: app

permalink: /uvcs-desktop-client/
description: "A modern desktop client for Unity Version Control, powered by the cm CLI."

icons:
  - uvcs-desktop-client/icons/256x256/uvcs-desktop.png

screenshots:
  - uvcs-desktop-client/screenshot.png

authors:
  - name: "Unity-Technologies"
    url: "https://github.com/Unity-Technologies"

links:
  - type: GitHub
    url: Unity-Technologies/uvcs-desktop-client
  - type: Download
    url: https://github.com/Unity-Technologies/uvcs-desktop-client/releases

desktop:
  Desktop Entry:
    Name: Unity Version Control
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: uvcs-desktop
    StartupWMClass: com.unity.uvcs-desktop
    X-AppImage-Version: 0.3.8
    Comment: A modern desktop client for Unity Version Control, powered by the cm CLI.
    MimeType: x-scheme-handler/uvcs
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

electron: {"name":"uvcs-desktop","productName":"Unity Version Control","desktopName":"com.unity.uvcs-desktop.desktop","version":"0.3.8","description":"A modern desktop client for Unity Version Control, powered by the cm CLI.","author":"Unity Technologies","license":"SEE LICENSE IN LICENSE.md","homepage":"https://github.com/Unity-Technologies/uvcs-desktop-client#readme","repository":{"type":"git","url":"git+https://github.com/Unity-Technologies/uvcs-desktop-client.git"},"bugs":{"url":"https://github.com/Unity-Technologies/uvcs-desktop-client/issues"},"private":true,"main":"out/main/boot.js","engines":{"node":">=22.18"},"allowScripts":{"@parcel/watcher@2.5.6":false,"electron-winstaller@5.4.0":true,"electron@44.4.5":true,"esbuild@0.25.12":true,"esbuild@0.28.2":true,"fsevents@2.3.3":true},"overrides":{"@electron/asar":"^4.1.1","global-agent":"^4.1.3","temp":{"rimraf":"^6.1.3"}}}
---
