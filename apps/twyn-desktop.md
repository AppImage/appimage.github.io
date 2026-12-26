---
layout: app

permalink: /twyn-desktop/
description: "A local AI assistant that runs on the hardware you have"
license: "MIT"

icons:
  - twyn-desktop/icons/128x128/twyn-desktop.png

screenshots:
  - twyn-desktop/screenshot.png

authors:
  - name: "realvitali"
    url: "https://github.com/realvitali"

links:
  - type: GitHub
    url: realvitali/twyn-desktop
  - type: Download
    url: https://github.com/realvitali/twyn-desktop/releases

desktop:
  Desktop Entry:
    Categories: Office
    Comment: A local AI assistant that runs on the hardware you have
    Exec: twyn-desktop
    StartupWMClass: twyn-desktop
    Icon: twyn-desktop
    Name: Twyn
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
    X-AppImage-Payload-License: MIT
---
