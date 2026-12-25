---
layout: app

permalink: /reims_studio/
description: "Run macOS Tahoe on Windows and Linux without building anything"
license: "Apache-2.0"

icons:
  - reims_studio/icons/scalable/reims-studio.svg

screenshots:
  - reims_studio/screenshot.png

authors:
  - name: "Fellmonkey"
    url: "https://github.com/Fellmonkey"

links:
  - type: GitHub
    url: Fellmonkey/reims-studio
  - type: Download
    url: https://github.com/Fellmonkey/reims-studio/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Reims Studio
    GenericName: macOS VM launcher
    Comment: Run macOS Tahoe on Windows and Linux without building anything
    Exec: reims-studio
    Icon: reims-studio
    Terminal: false
    Categories: Utility
    StartupNotify: true
    X-AppImage-Version: 0.6.4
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
    X-AppImage-Payload-License: Apache-2.0
---
