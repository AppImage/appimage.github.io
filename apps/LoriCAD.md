---
layout: app

permalink: /LoriCAD/
description: "LoriCAD, a 2D CAD program"
license: "GPL-3.0"

icons:
  - LoriCAD/icons/128x128/loricad.png

screenshots:
  - LoriCAD/screenshot.png

authors:
  - name: "OpenEngineeringSoftware"
    url: "https://github.com/OpenEngineeringSoftware"

links:
  - type: GitHub
    url: OpenEngineeringSoftware/LoriCAD
  - type: Download
    url: https://github.com/OpenEngineeringSoftware/LoriCAD/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: LoriCAD
    GenericName: 2D CAD
    Comment: LoriCAD, a 2D CAD program
    Exec: loricad %F
    Icon: loricad
    Terminal: false
    Categories: Graphics
    Keywords: CAD
    StartupWMClass: loricad
    MimeType: application/x-loricad-drawing
    X-AppImage-Version: 0.5.0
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
    X-AppImage-Payload-License: GPL-3.0
---
