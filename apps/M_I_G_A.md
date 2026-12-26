---
layout: app

permalink: /M_I_G_A/
description: "M.I.G.A. desktop application"
license: "GPL-3.0"

icons:
  - M_I_G_A/icons/128x128/miga-app.png

screenshots:
  - M_I_G_A/screenshot.png

authors:
  - name: "hugodavion"
    url: "https://github.com/hugodavion"

links:
  - type: GitHub
    url: hugodavion/miga
  - type: Download
    url: https://github.com/hugodavion/miga/releases

desktop:
  Desktop Entry:
    Categories: 
    Comment: M.I.G.A. desktop application
    Exec: miga-app
    StartupWMClass: miga-app
    Icon: miga-app
    Name: MIGA
    Terminal: false
    Type: Application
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
