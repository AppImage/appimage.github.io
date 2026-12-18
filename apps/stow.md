---
layout: app

permalink: /stow/
description: "Offline USB-C backup and restore companion for Android"
license: "MIT"

icons:
  - stow/icons/1024x1024/stow-desktop.png
screenshots:
- https://raw.githubusercontent.com/the-geeky-couldron/stow/main/docs/media/stow-desktop-preview.png

authors:
  - name: "the-geeky-couldron"
    url: "https://github.com/the-geeky-couldron"

links:
  - type: GitHub
    url: the-geeky-couldron/stow
  - type: Download
    url: https://github.com/the-geeky-couldron/stow/releases

desktop:
  Desktop Entry:
    Name: Stow
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: stow-desktop
    StartupWMClass: Stow
    X-AppImage-Version: 1.1.2
    Comment: Stow USB-C desktop companion for offline, zero-staging smart-compressed
      Android phone backup and restore.
    Categories: Utility
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|the-geeky-couldron|stow|latest|Stow-*-x86_64.AppImage.zsync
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

appdata:
  Type: desktop-application
  ID: dev.stow.desktop
  Name:
    C: Stow
  Summary:
    C: Offline USB-C backup and restore companion for Android
  Description:
    C: >-
      <p>Stow is a private, offline, zero-cloud backup and restore companion for Android phones.
            Connect your Android device over USB-C to stream smart-compressed, byte-resumable,
            SHA-256 verified backups directly to Linux, macOS, or Windows with zero temporary
            archive storage used on the phone.</p>
  ProjectLicense: MIT
  Categories:
  - Utility
  - Archiving
  Url:
    homepage: https://github.com/the-geeky-couldron/stow
    bugtracker: https://github.com/the-geeky-couldron/stow/issues
  Launchable:
    desktop-id:
    - dev.stow.desktop.desktop
  Screenshots:
  - default: true
    caption:
      C: Stow USB-C Desktop Companion
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/the-geeky-couldron/stow/main/docs/media/stow-desktop-preview.png
      lang: C
  ContentRating:
    oars-1.1: {}

electron: {"name":"stow-desktop","productName":"Stow","version":"1.1.2","description":"Stow USB-C desktop companion for offline, zero-staging smart-compressed Android phone backup and restore.","homepage":"https://github.com/the-geeky-couldron/stow","repository":{"type":"git","url":"https://github.com/the-geeky-couldron/stow.git"},"main":"src/main.js","author":"The Geeky Couldron <noreply@github.com>","license":"MIT","dependencies":{"yauzl":"^3.2.0","yazl":"^3.3.1"}}
---
