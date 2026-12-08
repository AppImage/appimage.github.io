---
layout: app

permalink: /stow/
description: "Stow USB-C desktop companion for offline, zero-staging smart-compressed Android phone backup and restore."

icons:
  - stow/icons/1024x1024/stow-desktop.png

screenshots:
  - stow/screenshot.png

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
    X-AppImage-Version: 1.1.1
    Comment: Stow USB-C desktop companion for offline, zero-staging smart-compressed
      Android phone backup and restore.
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

electron: {"name":"stow-desktop","productName":"Stow","version":"1.1.1","description":"Stow USB-C desktop companion for offline, zero-staging smart-compressed Android phone backup and restore.","homepage":"https://github.com/the-geeky-couldron/stow","repository":{"type":"git","url":"https://github.com/the-geeky-couldron/stow.git"},"main":"src/main.js","author":"The Geeky Couldron <noreply@github.com>","license":"MIT","dependencies":{"yauzl":"^3.2.0","yazl":"^3.3.1"}}
---
