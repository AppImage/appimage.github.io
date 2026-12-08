---
layout: app

permalink: /FitGirl-Repacks-Downloader/
description: "Free desktop app that turns a repack page into direct FuckingFast download links, then downloads them or exports them for JDownloader, IDM or aria2."
license: "MIT"

icons:
  - FitGirl-Repacks-Downloader/icons/128x128/fr-downloader.png

screenshots:
  - FitGirl-Repacks-Downloader/screenshot.png

authors:
  - name: "csdgamage"
    url: "https://github.com/csdgamage"

links:
  - type: GitHub
    url: csdgamage/FitGirl-Repacks-Downloader
  - type: Download
    url: https://github.com/csdgamage/FitGirl-Repacks-Downloader/releases

desktop:
  Desktop Entry:
    Name: FR Downloader
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: fr-downloader
    StartupWMClass: fr-downloader
    X-AppImage-Version: 1.0.3
    Comment: Free desktop app that turns a repack page into direct FuckingFast download
      links, then downloads them or exports them for JDownloader, IDM or aria2.
    Categories: Network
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
    X-AppImage-Payload-License: MIT

electron: {"name":"fr-downloader","productName":"FR Downloader","version":"1.0.3","description":"Free desktop app that turns a repack page into direct FuckingFast download links, then downloads them or exports them for JDownloader, IDM or aria2.","main":"src/main/main.js","desktopName":"fr-downloader.desktop","author":{"name":"FR Downloader contributors","email":"fr-downloader@users.noreply.github.com"},"license":"MIT","homepage":"https://github.com/csdgamage/FitGirl-Repacks-Downloader#readme","repository":{"type":"git","url":"https://github.com/csdgamage/FitGirl-Repacks-Downloader.git"},"bugs":{"url":"https://github.com/csdgamage/FitGirl-Repacks-Downloader/issues"},"dependencies":{"electron-updater":"^6.8.11"}}
---
