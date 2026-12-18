---
layout: app

permalink: /GDE_Groningen/
description: "GDE Groningen – Zomer vol misdaad (GDE: Grootste Diefstal Ever)"
license: "GPL-3.0"

icons:
  - GDE_Groningen/icons/1024x1024/gde-groningen.png

screenshots:
  - GDE_Groningen/screenshot.png

authors:
  - name: "NatusPella"
    url: "https://github.com/NatusPella"

links:
  - type: GitHub
    url: NatusPella/GDE-Groningen
  - type: Download
    url: https://github.com/NatusPella/GDE-Groningen/releases

desktop:
  Desktop Entry:
    Name: GDE Groningen
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: gde-groningen
    StartupWMClass: gde-groningen
    X-AppImage-Version: 0.69.0
    Comment: 'GDE Groningen – Zomer vol misdaad (GDE: Grootste Diefstal Ever)'
    Categories: Game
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

electron: {"name":"gde-groningen","productName":"GDE Groningen","version":"0.69.0","description":"GDE Groningen – Zomer vol misdaad (GDE: Grootste Diefstal Ever)","author":"NatusPella","license":"GPL-3.0-or-later","private":true,"main":"main.js","desktopName":"gde-groningen.desktop","overrides":{"http-cache-semantics":"^4.3.0","global-agent":"^4.1.3","@electron/universal":"3.0.6","minimatch@^9.0.3":"11.0.8","minimatch@^10.2.5":"11.0.8"}}
---
