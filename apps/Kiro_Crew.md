---
layout: app

permalink: /Kiro_Crew/
description: "Kiro Crew — AI agent desktop app"
license: "Apache-2.0"

icons:
  - Kiro_Crew/icons/128x128/kirocrew-desktop.png

screenshots:
  - Kiro_Crew/screenshot.png

authors:
  - name: "kirodotdev"
    url: "https://github.com/kirodotdev"

links:
  - type: GitHub
    url: kirodotdev/KiroCrew
  - type: Download
    url: https://github.com/kirodotdev/KiroCrew/releases

desktop:
  Desktop Entry:
    Name: Kiro Crew
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: kirocrew-desktop
    StartupWMClass: kirocrew-desktop
    X-AppImage-Version: 0.16.1
    Comment: Kiro Crew — AI agent desktop app
    MimeType: x-scheme-handler/kirocrew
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

electron: {"name":"kirocrew-desktop","version":"0.16.1","description":"Kiro Crew — AI agent desktop app","homepage":"https://github.com/kirodotdev/KiroCrew","desktopName":"kirocrew-desktop.desktop","main":"main.js","dependencies":{"electron-store":"^8.2.0","electron-updater":"^6.8.9"},"overrides":{"fast-uri":"3.1.9","js-yaml":"4.3.2"},"author":"Kiro Crew"}
---
