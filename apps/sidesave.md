---
layout: app

permalink: /sidesave/
description: "Edit your GTA VI story-mode save on a PS5 from this computer. No jailbreak; only a spare save is edited. Based on Save Garage by NotHGM."
license: "GPL-3.0"

icons:
  - sidesave/icons/512x512/gta6unlocks.png

screenshots:
  - sidesave/screenshot.png

authors:
  - name: "Gabaniasty"
    url: "https://github.com/Gabaniasty"

links:
  - type: GitHub
    url: Gabaniasty/sidesave
  - type: Download
    url: https://github.com/Gabaniasty/sidesave/releases

desktop:
  Desktop Entry:
    Name: GTA 6 Unlocks
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: gta6unlocks
    StartupWMClass: GTA 6 Unlocks
    X-AppImage-Version: 0.4.1
    Comment: Edit your GTA VI story-mode save on a PS5 from this computer. No jailbreak
    Keywords: GTA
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"sidesave","productName":"GTA 6 Unlocks","description":"Edit your GTA VI story save on PS5 from a Windows PC, a Mac or a Linux computer, no jailbreak. Based on Save Garage by NotHGM.","private":true,"version":"0.4.1","license":"GPL-3.0-only","repository":"github:Gabaniasty/sidesave","author":"JTA2K","type":"module","main":"electron/main.cjs","dependencies":{"electron-updater":"^6.8.11"}}
---
