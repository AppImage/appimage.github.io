---
layout: app

permalink: /SimpleOffice4Me/
description: "Electron desktop wrapper for SimpleOffice4Me"
license: "GPL-3.0"

icons:
  - SimpleOffice4Me/icons/128x128/simpleoffice4me-desktop.png

screenshots:
  - SimpleOffice4Me/screenshot.png

authors:
  - name: "JensKapitza"
    url: "https://github.com/JensKapitza"

links:
  - type: GitHub
    url: JensKapitza/SimpleOffice4Me
  - type: Download
    url: https://github.com/JensKapitza/SimpleOffice4Me/releases

desktop:
  Desktop Entry:
    Name: SimpleOffice4Me
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: simpleoffice4me-desktop
    StartupWMClass: SimpleOffice4Me
    X-AppImage-Version: 3.0.0
    Comment: Electron desktop wrapper for SimpleOffice4Me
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"simpleoffice4me-desktop","version":"3.0.0","private":true,"description":"Electron desktop wrapper for SimpleOffice4Me","homepage":"https://github.com/JensKapitza/SimpleOffice4Me","author":{"name":"Jens Kapitza","email":"j.kapitza@schwarze-allianz.de"},"engines":{"node":">=24"},"main":"main.js","overrides":{"minimatch":"11.0.10","glob":"14.0.6","cross-spawn":"7.1.2","@electron/asar":"4.3.0","dir-compare":"5.0.0","filelist":"2.0.2","jake":"13.0.3","rimraf":"6.1.3","temp":"0.9.4","tar":"8.0.2","semver@^5":"5.7.3","semver@^6":"6.3.2","semver@^7":"7.8.6","plist":"5.2.2"}}
---
