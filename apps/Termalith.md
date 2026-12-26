---
layout: app

permalink: /Termalith/
description: "Termalith desktop shell (Tauri boundary only; no domain logic here)."
license: "MIT"

icons:
  - Termalith/icons/128x128/termalith-desktop.png

screenshots:
  - Termalith/screenshot.png

authors:
  - name: "mehaskari"
    url: "https://github.com/mehaskari"

links:
  - type: GitHub
    url: mehaskari/Termalith
  - type: Download
    url: https://github.com/mehaskari/Termalith/releases

desktop:
  Desktop Entry:
    Categories: 
    Comment: Termalith desktop shell (Tauri boundary only
    Exec: termalith-desktop
    StartupWMClass: termalith-desktop
    Icon: termalith-desktop
    Name: Termalith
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
