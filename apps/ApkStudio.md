---
layout: app

permalink: /ApkStudio/
description: "Open-source, cross-platform Qt based IDE for reverse-engineering Android application packages."
license: "LGPL-3.0"

icons:
  - ApkStudio/icons/512x512/apkstudio.png

screenshots:
  - ApkStudio/screenshot.png

authors:
  - name: "vaibhavpandeyvpz"
    url: "https://github.com/vaibhavpandeyvpz"

links:
  - type: GitHub
    url: vaibhavpandeyvpz/apkstudio
  - type: Download
    url: https://github.com/vaibhavpandeyvpz/apkstudio/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: Open-source, cross-platform Qt based IDE for reverse-engineering Android
      application packages.
    Exec: apkstudio %F
    Name: ApkStudio
    Icon: apkstudio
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: LGPL-3.0
---
