---
layout: app

permalink: /Halfdesk/
description: "Import agent workflows as AI Suites and run them on your own agents."
license: "Apache-2.0"

icons:
  - Halfdesk/icons/128x128/halfdesk.png

screenshots:
  - Halfdesk/screenshot.png

authors:
  - name: "ArtKeyAi"
    url: "https://github.com/ArtKeyAi"

links:
  - type: GitHub
    url: ArtKeyAi/halfdesk
  - type: Download
    url: https://github.com/ArtKeyAi/halfdesk/releases

desktop:
  Desktop Entry:
    Name: Halfdesk
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: halfdesk
    StartupWMClass: halfdesk
    X-AppImage-Version: 0.1.6
    Comment: Import agent workflows as AI Suites and run them on your own agents.
    MimeType: x-scheme-handler/halfdesk
    Categories: Development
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: Apache-2.0

electron: {"name":"halfdesk","productName":"Halfdesk","version":"0.1.6","description":"Import agent workflows as AI Suites and run them on your own agents.","author":"ArtKey AI","license":"Apache-2.0","private":true,"main":"./out/main/index.js","homepage":"https://halfdesk.io","desktopName":"halfdesk.desktop"}
---
