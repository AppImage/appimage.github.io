---
layout: app

permalink: /VectorForge/
description: "Model a part and watch its strength update as you edit"
license: "LicenseRef-proprietary"

icons:
  - VectorForge/icons/scalable/org.vectorforge.VectorForge.svg

screenshots:
  - VectorForge/screenshot.png

authors:

links:
  - type: Download
    url: https://vectorforgecad.com/download/VectorForge-x86_64.AppImage

desktop:
  Desktop Entry:
    Type: Application
    Name: VectorForge
    GenericName: CAD with live structural simulation
    Comment: Model a part and watch its strength update as you edit
    Exec: vectorforge %f
    Icon: org.vectorforge.VectorForge
    Terminal: false
    Categories: Graphics
    Keywords: CAD
    MimeType: application/x-vectorforge
    StartupNotify: true
    StartupWMClass: vectorforge
    X-AppImage-Version: 0.20.0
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
    X-AppImage-Glibc-Required: GLIBC_2.29
---
