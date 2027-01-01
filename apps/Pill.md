---
layout: app

permalink: /Pill/
description: "Pill for the desktop: starts the hub and its node on loopback and shows the app the hub serves."
license: "MIT"

icons:
  - Pill/icons/128x128/pill-desktop.png

screenshots:
  - Pill/screenshot.png

authors:
  - name: "pill-tech"
    url: "https://github.com/pill-tech"

links:
  - type: GitHub
    url: pill-tech/pill
  - type: Download
    url: https://github.com/pill-tech/pill/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: 'Pill for the desktop: starts the hub and its node on loopback and shows
      the app the hub serves.'
    Exec: pill-desktop
    StartupWMClass: pill-desktop
    Icon: pill-desktop
    Name: Pill
    Terminal: false
    Type: Application
    X-AppImage-Version: 1.0.4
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
