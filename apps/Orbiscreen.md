---
layout: app

permalink: /Orbiscreen/
description: "Stream a virtual display to an Android device"
license: "GPL-3.0-or-later"

icons:
  - Orbiscreen/icons/scalable/orbiscreen.svg
screenshots:
- https://raw.githubusercontent.com/shadow-x78/orbiscreen/main/assets/screenshots/control-panel.png

authors:
  - name: "shadow-x78"
    url: "https://github.com/shadow-x78"

links:
  - type: GitHub
    url: shadow-x78/orbiscreen
  - type: Download
    url: https://github.com/shadow-x78/orbiscreen/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Orbiscreen
    GenericName: Virtual Secondary Display
    Comment: Stream a virtual display to an Android device
    Exec: orbiscreen-gui
    Icon: orbiscreen
    Terminal: false
    Categories: Utility
    Keywords: monitor
    StartupNotify: true
    StartupWMClass: orbiscreen-gui
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|shadow-x78|orbiscreen|latest|orbiscreen-*x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: GPL-3.0
---
