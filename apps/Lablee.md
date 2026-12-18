---
layout: app

permalink: /Lablee/
description: "Label images for detection, segmentation, oriented boxes and 3D cuboids"
license: "MIT"

icons:
  - Lablee/icons/128x128/io.lablee.Lablee.png

screenshots:
  - Lablee/screenshot.png

authors:
  - name: "eulercodes"
    url: "https://github.com/eulercodes"

links:
  - type: GitHub
    url: eulercodes/Lablee
  - type: Download
    url: https://github.com/eulercodes/Lablee/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Lablee
    GenericName: Image annotation tool
    Comment: Label images for detection, segmentation, oriented boxes and 3D cuboids
    Exec: lablee %F
    Icon: io.lablee.Lablee
    Terminal: false
    Categories: Graphics
    Keywords: annotation
    StartupWMClass: Lablee
    X-AppImage-Version: 0.1.23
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
    X-AppImage-Payload-License: MIT
---
