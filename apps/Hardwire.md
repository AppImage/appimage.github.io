---
layout: app

permalink: /Hardwire/
description: "Hardwire in the menu bar or the tray"
license: "MIT"

icons:
  - Hardwire/icons/128x128/hardwire-tray.png

screenshots:
  - Hardwire/screenshot.png

authors:
  - name: "Keven-Crick"
    url: "https://github.com/Keven-Crick"

links:
  - type: GitHub
    url: Keven-Crick/hardwire
  - type: Download
    url: https://github.com/Keven-Crick/hardwire/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: Hardwire in the menu bar or the tray
    Exec: hardwire-tray
    StartupWMClass: hardwire-tray
    Icon: hardwire-tray
    Name: Hardwire
    Terminal: false
    Type: Application
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Keven-Crick|hardwire|latest|Hardwire_*_amd64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT
---
