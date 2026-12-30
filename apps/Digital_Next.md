---
layout: app

permalink: /Digital_Next/
description: "A modern desktop interface for the Digital logic simulator by Helmut Neemann"
license: "GPL-3.0"

icons:
  - Digital_Next/icons/1024x1024/digital-next.png

screenshots:
  - Digital_Next/screenshot.png

authors:
  - name: "lenard-d"
    url: "https://github.com/lenard-d"

links:
  - type: GitHub
    url: lenard-d/digital-next
  - type: Download
    url: https://github.com/lenard-d/digital-next/releases

desktop:
  Desktop Entry:
    Name: Digital Next
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: digital-next
    StartupWMClass: digital-next
    X-AppImage-Version: 0.2.0
    Comment: A modern desktop interface for the Digital logic simulator by Helmut Neemann
    MimeType: application/x-digital-circuit
    Categories: Education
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"digital-next","productName":"Digital Next","version":"0.2.0","description":"A modern desktop interface for the Digital logic simulator by Helmut Neemann","license":"GPL-3.0-only","author":"Digital Next contributors (based on Digital by Helmut Neemann)","homepage":"https://github.com/hneemann/Digital","private":true,"main":"out/main/index.js","desktopName":"digital-next.desktop","repository":{"type":"git","url":"https://github.com/lenard-d/digital.git"},"dependencies":{"electron-updater":"^6.8.11"}}
---
