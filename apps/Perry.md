---
layout: app

permalink: /Perry/
description: "Perry on your desktop: your assistant, your to-dos and your meeting notes."
license: "MIT"

icons:
  - Perry/icons/128x128/perry-desktop.png

screenshots:
  - Perry/screenshot.png

authors:
  - name: "TheM1N9"
    url: "https://github.com/TheM1N9"

links:
  - type: GitHub
    url: TheM1N9/perry
  - type: Download
    url: https://github.com/TheM1N9/perry/releases

desktop:
  Desktop Entry:
    Name: Perry
    Exec: AppRun %U
    Terminal: false
    Type: Application
    Icon: perry-desktop
    StartupWMClass: perry-desktop
    X-AppImage-Version: 1.0.0-nightly.556
    Comment: 'Perry on your desktop: your assistant, your to-dos and your meeting notes.'
    MimeType: x-scheme-handler/perry
    Categories: Utility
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
    X-AppImage-Glibc-Required: GLIBC_2.42
    X-AppImage-Payload-License: MIT

electron: {"name":"perry-desktop","productName":"Perry","private":true,"description":"Perry on your desktop: your assistant, your to-dos and your meeting notes.","type":"module","main":"packaged.js","packageManager":"pnpm@10.33.0","dependencies":{"@huggingface/transformers":"4.3.2","electron-updater":"6.8.11","uiohook-napi":"1.5.5"},"version":"1.0.0-nightly.556","author":{"name":"Perry","email":"noreply@github.com"},"homepage":"https://github.com/TheM1N9/perry","license":"MIT","desktopName":"perry-desktop.desktop"}
---
