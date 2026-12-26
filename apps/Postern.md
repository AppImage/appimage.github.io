---
layout: app

permalink: /Postern/
description: "Postern connects to your own Hub and keeps every mailbox in sync across devices."

icons:
  - Postern/icons/128x128/postern.png

screenshots:
  - Postern/screenshot.png

authors:
  - name: "TheOriUHD"
    url: "https://github.com/TheOriUHD"

links:
  - type: GitHub
    url: TheOriUHD/postern
  - type: Download
    url: https://github.com/TheOriUHD/postern/releases

desktop:
  Desktop Entry:
    Name: Postern
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: postern
    StartupWMClass: postern
    X-AppImage-Version: 0.11.1
    Comment: Postern connects to your own Hub and keeps every mailbox in sync across
      devices.
    MimeType: x-scheme-handler/mailto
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

electron: {"name":"@postern/desktop","productName":"Postern","desktopName":"postern.desktop","version":"0.11.1","private":true,"description":"Postern for Linux: connects to your own Hub.","author":"The Postern authors","license":"SEE LICENSE IN ../../LICENSE.md","homepage":"https://github.com/TheOriUHD/postern","main":"dist/main/index.js"}
---
