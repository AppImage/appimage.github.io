---
layout: app

permalink: /MustardOS_R36S_Installer/
description: "Installs and updates MustardOS for R36S/R35S (unofficial port) on a microSD card"
license: "GPL-2.0"

icons:
  - MustardOS_R36S_Installer/icons/512x512/mustardos-r36s-installer.png

screenshots:
  - MustardOS_R36S_Installer/screenshot.png

authors:
  - name: "laurorual"
    url: "https://github.com/laurorual"

links:
  - type: GitHub
    url: laurorual/MustardOS-R36S-Installer
  - type: Download
    url: https://github.com/laurorual/MustardOS-R36S-Installer/releases

desktop:
  Desktop Entry:
    Categories: Utility
    Comment: Installs and updates MustardOS for R36S/R35S (unofficial port) on a microSD
      card
    Exec: mustardos-r36s-installer
    StartupWMClass: mustardos-r36s-installer
    Icon: mustardos-r36s-installer
    Name: MustardOS R36S Installer
    Terminal: false
    Type: Application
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
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: GPL-2.0
---
