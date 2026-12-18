---
layout: app

permalink: /LinDVB/
description: "Watch and record TV and radio"
license: "GPL-2.0-or-later"

icons:
  - LinDVB/icons/scalable/lindvb.svg
screenshots:
- https://raw.githubusercontent.com/thommy87/LinDVB/main/docs/screenshots/01-live-tv-osd.png

authors:
  - name: "thommy87"
    url: "https://github.com/thommy87"

links:
  - type: GitHub
    url: thommy87/LinDVB
  - type: Download
    url: https://github.com/thommy87/LinDVB/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: LinDVB
    GenericName: TV Viewer
    Comment: Watch and record TV and radio
    Exec: lindvb %U
    Icon: lindvb
    Terminal: false
    Categories: AudioVideo
    Keywords: DVB
    MimeType: video/mp2t
    StartupNotify: true
    X-AppImage-Version: v0.24.0-87-gfd43a75
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-2.0
---
