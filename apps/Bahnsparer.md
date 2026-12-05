---
layout: app

permalink: /Bahnsparer/
description: "Bahnpreise, Fahrten und Zuverlässigkeit vergleichen"
license: "GPL-3.0"

icons:
  - Bahnsparer/icons/1024x1024/bahnsparer.png

screenshots:
  - Bahnsparer/screenshot.png

authors:
  - name: "maxritter"
    url: "https://github.com/maxritter"

links:
  - type: GitHub
    url: maxritter/bahnsparer
  - type: Download
    url: https://github.com/maxritter/bahnsparer/releases

desktop:
  Desktop Entry:
    Name: Bahnsparer
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: bahnsparer
    StartupWMClass: de.bahnsparer.app
    X-AppImage-Version: 1.28.5
    Keywords: Bahn
    StartupNotify: true
    Comment: Bahnpreise, Fahrten und Zuverlässigkeit vergleichen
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
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"bahnsparer","version":"1.28.5","private":true,"license":"GPL-3.0-only","desktopName":"de.bahnsparer.app.desktop","description":"Backend-free rail fare comparison, alerts and journey companion","homepage":"https://bahnsparer.de","repository":{"type":"git","url":"https://github.com/maxritter/bahnsparer.git"},"author":{"name":"Max Ritter","email":"mail@maxritter.net"},"type":"module","imports":{"#bahnsparer-i18n/*":"./src/i18n-jsx-runtime/*.ts"},"main":"desktop-dist/main.cjs","dependencies":{"@capacitor-community/in-app-review":"^8.0.0","@capacitor/android":"^8.5.2","@capacitor/app":"^8.1.2","@capacitor/app-launcher":"^8.0.1","@capacitor/background-runner":"3.0.0","@capacitor/browser":"^8.0.5","@capacitor/core":"^8.5.2","@capacitor/ios":"^8.5.2","@capacitor/local-notifications":"^8.3.1","@capacitor/preferences":"^8.0.1","@capacitor/share":"^8.0.3","@capgo/capacitor-inappbrowser":"8.21.1","electron-updater":"^6.8.9","maplibre-gl":"6.14.0","node-fetch":"2.7.0","react":"^19.3.0","react-dom":"^19.3.0"},"overrides":{"@electron/get":{"global-agent":"4.1.3"},"js-yaml":"^4.3.2","xcode":{"uuid":"11.1.1"}}}
---
