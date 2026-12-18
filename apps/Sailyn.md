---
layout: app

permalink: /Sailyn/
description: "Sailyn for Windows, Mac and Linux: the app, reminders and alarms from the tray or the menu bar, and programs, games and sites held shut during a session."

icons:
  - Sailyn/icons/512x512/sailyn.png

screenshots:
  - Sailyn/screenshot.png

authors:

links:
  - type: Download
    url: https://assets.joinsailyn.com/sailyn-linux.AppImage

desktop:
  Desktop Entry:
    Name: Sailyn
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: sailyn
    StartupWMClass: Sailyn
    X-AppImage-Version: 1.0.17
    Comment: 'Sailyn for Windows, Mac and Linux: the app, reminders and alarms from
      the tray or the menu bar, and programs, games and sites held shut during a session.'
    Categories: Office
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

electron: {"name":"sailyn-desktop","productName":"Sailyn","desktopName":"sailyn.desktop","version":"1.0.17","description":"Sailyn for Windows, Mac and Linux: the app, reminders and alarms from the tray or the menu bar, and programs, games and sites held shut during a session.","author":{"name":"Sailyn","email":"hello@joinsailyn.com"},"homepage":"https://joinsailyn.com","private":true,"main":"main.js"}
---
