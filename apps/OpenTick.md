---
layout: app

permalink: /OpenTick/
description: "Open-source TickTick-style task manager"

icons:
  - OpenTick/icons/128x128/opentick.png

screenshots:
  - OpenTick/screenshot.png

authors:
  - name: "JebbyCodes"
    url: "https://github.com/JebbyCodes"

links:
  - type: GitHub
    url: JebbyCodes/OpenTick
  - type: Download
    url: https://github.com/JebbyCodes/OpenTick/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: OpenTick
    Comment: Open-source TickTick-style task manager
    Exec: opentick %u
    Icon: opentick
    Terminal: false
    Categories: 
    StartupNotify: true
    MimeType: x-scheme-handler/opentick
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
