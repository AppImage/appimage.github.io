---
layout: app

permalink: /EstiSketch/
description: "2D/3D architectural drafting, floor-plan design, and building estimation tool"
license: "MIT"

icons:
  - EstiSketch/icons/128x128/estisketch.png

screenshots:
  - EstiSketch/screenshot.png

authors:
  - name: "andyswings"
    url: "https://github.com/andyswings"

links:
  - type: GitHub
    url: andyswings/EstiSketch
  - type: Download
    url: https://github.com/andyswings/EstiSketch/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: EstiSketch
    Comment: 2D/3D architectural drafting, floor-plan design, and building estimation
      tool
    Exec: estisketch
    Icon: estisketch
    Terminal: false
    Categories: Graphics
    Keywords: floorplan
    StartupNotify: true
    StartupWMClass: io.github.andyswings.EstiSketch
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT
---
