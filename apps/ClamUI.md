---
layout: app

permalink: /ClamUI/
description: "A graphical interface for ClamAV antivirus"
license: "MIT"

icons:
  - ClamUI/icons/scalable/io.github.linx_systems.ClamUI.svg
screenshots:
- https://raw.githubusercontent.com/linx-systems/clamui/986c25d6497d5cd20cb48ff68a7a3ecbe1339a1e/screenshots/main_view.png

authors:
  - name: "linx-systems"
    url: "https://github.com/linx-systems"

links:
  - type: GitHub
    url: linx-systems/clamui
  - type: Download
    url: https://github.com/linx-systems/clamui/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: ClamUI
    GenericName: Antivirus Scanner
    Comment: A graphical interface for ClamAV antivirus
    Exec: clamui %U
    Icon: io.github.linx_systems.ClamUI
    Terminal: false
    Categories: GTK
    Keywords: antivirus
    StartupNotify: true
    StartupWMClass: io.github.linx_systems.ClamUI
    NoDisplay: false
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|linx-systems|clamui|latest|ClamUI-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created Signature made Sat Nov 28 20:01:22 2026 UTC                using RSA key
      037273A518BE90BA6EA27B3CDEF2A3E473DE1E26 Can''t check signature: No public key'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT
---
