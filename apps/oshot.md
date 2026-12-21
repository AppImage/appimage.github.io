---
layout: app

permalink: /oshot/
description: "Take a screenshot, extract its text and scan QR codes and barcodes"
license: "BSD-3-Clause"

icons:
  - oshot/icons/scalable/oshot.svg
screenshots:
- https://raw.githubusercontent.com/Toni500github/oshot/main/assets/screenshots/ocr.png

authors:
  - name: "Toni500github"
    url: "https://github.com/Toni500github"

links:
  - type: GitHub
    url: Toni500github/oshot
  - type: Download
    url: https://github.com/Toni500github/oshot/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: oshot
    GenericName: Screenshot Tool
    Comment: Take a screenshot, extract its text and scan QR codes and barcodes
    Exec: oshot
    Icon: oshot
    Terminal: false
    StartupNotify: false
    Categories: Utility
    Keywords: screenshot
    Actions: Tray
    X-KDE-DBUS-Restricted-Interfaces: org.kde.KWin.ScreenShot2
  Desktop Action Tray:
    Name: Start in the System Tray
    Exec: oshot --tray
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Toni500github|oshot|latest|oshot-x86_64-plugins-v*.AppImage.zsync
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
    X-AppImage-Payload-License: BSD-3-Clause
---
