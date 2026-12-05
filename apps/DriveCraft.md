---
layout: app

permalink: /DriveCraft/
description: "Sync the files of OneDrive, Dropbox, Box, and more with a folder"
license: "MIT OR Apache-2.0"

icons:
  - DriveCraft/icons/128x128/io.github.fballiano.drivecraft.png
screenshots:
- https://drivecraft.fabrizioballiano.com/screenshots/overview.png

authors:
  - name: "fballiano"
    url: "https://github.com/fballiano"

links:
  - type: GitHub
    url: fballiano/drivecraft
  - type: Download
    url: https://github.com/fballiano/drivecraft/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: DriveCraft
    GenericName: Cloud Sync
    Comment: Sync the files of OneDrive, Dropbox, Box, and more with a folder
    Exec: drivecraft
    Icon: io.github.fballiano.drivecraft
    Terminal: false
    Categories: Network
    Keywords: OneDrive
    StartupNotify: true
    StartupWMClass: io.github.fballiano.drivecraft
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
    X-AppImage-Payload-License: Apache-2.0
---
