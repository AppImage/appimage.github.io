---
layout: app

permalink: /PodHours_PodsStats/
description: "Private listening reports for Windows and Linux"

icons:
  - PodHours_PodsStats/icons/1024x1024/podhours-desktop.png

screenshots:
  - PodHours_PodsStats/screenshot.png

authors:
  - name: "Matrtex"
    url: "https://github.com/Matrtex"

links:
  - type: GitHub
    url: Matrtex/PodHours-PodsStats
  - type: Download
    url: https://github.com/Matrtex/PodHours-PodsStats/releases

desktop:
  Desktop Entry:
    Name: PodHours
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: podhours-desktop
    StartupWMClass: dev.daipai.podhours
    X-AppImage-Version: 3.2.0
    Comment: Private listening reports for Windows and Linux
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

electron: {"name":"podhours-desktop","version":"3.2.0","private":true,"license":"SEE LICENSE IN LICENSE","description":"Private listening reports for Windows and Linux","author":"PodHours","desktopName":"dev.daipai.podhours.desktop","main":"main.cjs","overrides":{"tar":"^8.1.8","@electron/asar":"^4.3.4","temp":{"rimraf":"^6.1.4"},"minimatch":"^11.0.12","dir-compare":{"minimatch":"^3.1.5"},"filelist":{"minimatch":"^5.1.8"}}}
---
