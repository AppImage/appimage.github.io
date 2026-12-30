---
layout: app

permalink: /Chipacabra/
description: "Personal software updater for Windows, macOS and Linux"
license: "Apache-2.0"

icons:
  - Chipacabra/icons/128x128/chipacabra-gui.png

screenshots:
  - Chipacabra/screenshot.png

authors:
  - name: "XopoIII"
    url: "https://github.com/XopoIII"

links:
  - type: GitHub
    url: XopoIII/Chipacabra
  - type: Download
    url: https://github.com/XopoIII/Chipacabra/releases

desktop:
  Desktop Entry:
    Categories: Utility
    Comment: Personal software updater for Windows, macOS and Linux
    Exec: chipacabra-gui
    StartupWMClass: chipacabra-gui
    Icon: chipacabra-gui
    Name: Chipacabra
    Terminal: false
    Type: Application
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Xopoiii|Chipacabra|latest|Chipacabra-x86_64.AppImage.zsync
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
