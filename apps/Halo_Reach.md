---
layout: app

permalink: /Halo_Reach/
description: "Native 64-bit PC Port of Halo: Reach (Xbox 360)"

icons:
  - Halo_Reach/icons/scalable/halo-reach.svg

screenshots:
  - Halo_Reach/screenshot.png

authors:
  - name: "summers-aaron"
    url: "https://github.com/summers-aaron"

links:
  - type: GitHub
    url: summers-aaron/halo-reach
  - type: Download
    url: https://github.com/summers-aaron/halo-reach/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: 'Halo: Reach'
    Comment: 'Native 64-bit PC Port of Halo: Reach (Xbox 360)'
    Exec: halo-reach-launcher %f
    Icon: halo-reach
    Categories: Game
    Terminal: false
    StartupWMClass: halo-reach
    MimeType: application/x-cd-image
    Actions: Setup
  Desktop Action Setup:
    Name: Setup & Maintenance
    Exec: halo-reach-launcher --setup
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
    X-AppImage-Glibc-Required: GLIBC_2.28
---
