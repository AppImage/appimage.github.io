---
layout: app

permalink: /ODST_Reloaded/
description: "ODST Reloaded, a native PC port of Halo 3: ODST (Xbox 360)"

icons:
  - ODST_Reloaded/icons/scalable/halo3-odst.svg

screenshots:
  - ODST_Reloaded/screenshot.png

authors:
  - name: "madebyjordan"
    url: "https://github.com/madebyjordan"

links:
  - type: GitHub
    url: madebyjordan/odst-reloaded
  - type: Download
    url: https://github.com/madebyjordan/odst-reloaded/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: 'Halo 3: ODST'
    Comment: 'ODST Reloaded, a native PC port of Halo 3: ODST (Xbox 360)'
    Exec: halo3-odst-launcher %f
    Icon: halo3-odst
    Categories: Game
    Terminal: false
    StartupWMClass: io.github.summers_aaron.Halo3ODST
    MimeType: application/x-cd-image
    Actions: Setup
  Desktop Action Setup:
    Name: Setup & Maintenance
    Exec: halo3-odst-launcher --setup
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
    X-AppImage-Glibc-Required: GLIBC_2.30
---
