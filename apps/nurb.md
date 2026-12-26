---
layout: app

permalink: /nurb/
description: "The nurb desktop app"

icons:
  - nurb/icons/128x128/nurb.png

screenshots:
  - nurb/screenshot.png

authors:
  - name: "Shpigford"
    url: "https://github.com/Shpigford"

links:
  - type: GitHub
    url: Shpigford/nurb
  - type: Download
    url: https://github.com/Shpigford/nurb/releases

desktop:
  Desktop Entry:
    Categories: Graphics
    Comment: The nurb desktop app
    Exec: nurb %u
    StartupWMClass: nurb
    Icon: nurb
    Name: nurb
    Terminal: false
    Type: Application
    MimeType: x-scheme-handler/nurb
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
---
