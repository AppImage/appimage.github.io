---
layout: app

permalink: /WorkStudio/
description: "WorkStudio desktop application"
license: "MIT"

icons:
  - WorkStudio/icons/128x128/work-studio.png

screenshots:
  - WorkStudio/screenshot.png

authors:
  - name: "Work-Agent"
    url: "https://github.com/Work-Agent"

links:
  - type: GitHub
    url: Work-Agent/WorkStudio
  - type: Download
    url: https://github.com/Work-Agent/WorkStudio/releases

desktop:
  Desktop Entry:
    Name: WorkStudio
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: work-studio
    StartupWMClass: WorkStudio
    X-AppImage-Version: 0.5.12
    Comment: WorkStudio desktop application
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT

electron: {"name":"work-studio","productName":"WorkStudio","version":"0.5.12","private":true,"description":"WorkStudio desktop application","license":"MIT","author":{"name":"qingo","email":"97383102@qq.com"},"main":"out/main/index.js","type":"module","dependencies":{"electron-updater":"^6.8.11","fflate":"^0.8.3","undici":"^8.12.3"},"wsFlavor":"release"}
---
