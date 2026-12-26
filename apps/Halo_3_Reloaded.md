---
layout: app

permalink: /Halo_3_Reloaded/
description: "The original Halo 3, rebuilt for PC"

icons:
  - Halo_3_Reloaded/icons/scalable/halo3.svg

screenshots:
  - Halo_3_Reloaded/screenshot.png

authors:
  - name: "madebyjordan"
    url: "https://github.com/madebyjordan"

links:
  - type: GitHub
    url: madebyjordan/halo-3-reloaded
  - type: Download
    url: https://github.com/madebyjordan/halo-3-reloaded/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Halo 3 Reloaded
    Comment: The original Halo 3, rebuilt for PC
    Exec: halo3-launcher %f
    Icon: halo3
    Categories: Game
    Terminal: false
    StartupWMClass: halo3
    MimeType: application/x-cd-image
    Actions: Setup
  Desktop Action Setup:
    Name: Setup & Maintenance
    Exec: halo3-launcher --setup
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
