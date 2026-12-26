---
layout: app

permalink: /ColorSmith/
description: "Pick colors, make palettes and gradients, and check contrast"
license: "GPL-3.0-or-later"

icons:
  - ColorSmith/icons/scalable/com.ktechpit.colorsmith.svg
screenshots:
- https://raw.githubusercontent.com/keshavbhatt/ColorSmith/main/dist/screenshots/store/01-color-picker.png

authors:
  - name: "keshavbhatt"
    url: "https://github.com/keshavbhatt"

links:
  - type: GitHub
    url: keshavbhatt/ColorSmith
  - type: Download
    url: https://github.com/keshavbhatt/ColorSmith/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: ColorSmith
    GenericName: Color Picker
    Comment: Pick colors, make palettes and gradients, and check contrast
    Keywords: color
    Exec: colorsmith
    Icon: com.ktechpit.colorsmith
    Terminal: false
    Categories: Graphics
    StartupNotify: true
    StartupWMClass: colorsmith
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
    X-AppImage-Glibc-Required: GLIBC_2.34
---
