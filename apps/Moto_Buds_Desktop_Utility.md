---
layout: app

permalink: /Moto_Buds_Desktop_Utility/
description: "Open-source desktop utility for configuring and controlling Motorola Moto Buds on Linux."
license: "GPL-3.0"

icons:
  - Moto_Buds_Desktop_Utility/icons/512x512/motobudsdesktoputility.png

screenshots:
  - Moto_Buds_Desktop_Utility/screenshot.png

authors:
  - name: "ThisWasAryan"
    url: "https://github.com/ThisWasAryan"

links:
  - type: GitHub
    url: ThisWasAryan/MotoBudsDesktopUtility
  - type: Download
    url: https://github.com/ThisWasAryan/MotoBudsDesktopUtility/releases

desktop:
  Desktop Entry:
    Name: Moto Buds Utility
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: motobudsdesktoputility
    StartupWMClass: Moto Buds Utility
    X-AppImage-Version: 3.0.0
    Comment: Open-source desktop utility for configuring and controlling Motorola Moto
      Buds on Linux.
    Categories: AudioVideo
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"motobudsdesktoputility","private":true,"version":"3.0.0","description":"Open-source desktop utility for configuring and controlling Motorola Moto Buds on Linux.","homepage":"https://thiswasaryan.in","author":{"name":"Aryan Raj","email":"hi@thiswasaryan.in","url":"https://thiswasaryan.in"},"repository":{"type":"git","url":"https://github.com/ThisWasAryan/MotoBudsDesktopUtility.git"},"main":"dist-electron/main.js","type":"module","dependencies":{"clsx":"^2.1.1","framer-motion":"^12.40.0","lucide-react":"^1.17.0","playwright":"^1.60.0","react":"^19.2.6","react-dom":"^19.2.6","zustand":"^5.0.14"},"overrides":{"nan":"^2.22.0"}}
---
