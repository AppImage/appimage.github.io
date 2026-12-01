---
layout: app

permalink: /Frond/
description: "Palm OS emulator"
license: "GPL-3.0"

icons:
  - Frond/icons/scalable/frond.svg

screenshots:
  - Frond/screenshot.png

authors:
  - name: "roge-rm"
    url: "https://github.com/roge-rm"

links:
  - type: GitHub
    url: roge-rm/frond
  - type: Download
    url: https://github.com/roge-rm/frond/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Frond
    Comment: Palm OS emulator
    Exec: frond-desktop %f
    Icon: frond
    Terminal: false
    Categories: System
    MimeType: application/x-frond-session
    StartupNotify: true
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
    X-AppImage-Glibc-Required: GLIBC_2.36
    X-AppImage-Payload-License: GPL-3.0
---
