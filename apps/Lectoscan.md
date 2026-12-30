---
layout: app

permalink: /Lectoscan/
description: "Scan with ScanSnap document scanners"
license: "MIT OR Apache-2.0"

icons:
  - Lectoscan/icons/128x128/lectoscan-app.png
screenshots:
- https://raw.githubusercontent.com/Ariazonaa/lectoscan/main/docs/screenshots/main-en.png

authors:
  - name: "Ariazonaa"
    url: "https://github.com/Ariazonaa"

links:
  - type: GitHub
    url: Ariazonaa/lectoscan
  - type: Download
    url: https://github.com/Ariazonaa/lectoscan/releases

desktop:
  Desktop Entry:
    Categories: Graphics
    Comment: Scan with ScanSnap document scanners
    Exec: lectoscan-app
    StartupWMClass: lectoscan-app
    Icon: lectoscan-app
    Name: Lectoscan
    Terminal: false
    Type: Application
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Ariazonaa|lectoscan|latest|Lectoscan_*_amd64.AppImage.zsync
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
