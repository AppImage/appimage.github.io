---
layout: app

permalink: /Kruftle/
description: "Reclaim disk space from build artifacts across every project on your machine"
license: "GPL-3.0"

icons:
  - Kruftle/icons/128x128/com.dizitart.kruftle.png

screenshots:
  - Kruftle/screenshot.png

authors:
  - name: "dizitart"
    url: "https://github.com/dizitart"

links:
  - type: GitHub
    url: dizitart/kruftle
  - type: Download
    url: https://github.com/dizitart/kruftle/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: Kruftle
    GenericName: Build Artifact Cleaner
    Comment: Reclaim disk space from build artifacts across every project on your machine
    Exec: kruftle
    Icon: com.dizitart.kruftle
    Terminal: false
    Categories: Development
    Keywords: disk
    StartupWMClass: com.dizitart.kruftle
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|dizitart|kruftle|latest|Kruftle-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: GPL-3.0
---
