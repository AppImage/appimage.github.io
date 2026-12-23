---
layout: app

permalink: /anclav/
description: "Isolated Linux microVMs with private networking and built-in browser"
license: "AGPL-3.0"

icons:
  - anclav/icons/256x256/anclav.png

screenshots:
  - anclav/screenshot.png

authors:
  - name: "anclav-dev"
    url: "https://github.com/anclav-dev"

links:
  - type: GitHub
    url: anclav-dev/anclav
  - type: Download
    url: https://github.com/anclav-dev/anclav/releases

desktop:
  Desktop Entry:
    Name: anclav
    Comment: Isolated Linux microVMs with private networking and built-in browser
    Exec: anclav-desktop
    Icon: anclav
    Terminal: false
    Type: Application
    Categories: Development
    StartupWMClass: anclav-desktop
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
    X-AppImage-Payload-License: AGPL-3.0
---
