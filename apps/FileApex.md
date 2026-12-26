---
layout: app

permalink: /FileApex/
description: "Local-first file explorer for your own devices"
license: "MIT"

icons:
  - FileApex/icons/1024x1024/fileapex.png

screenshots:
  - FileApex/screenshot.png

authors:
  - name: "byhowiecreations"
    url: "https://github.com/byhowiecreations"

links:
  - type: GitHub
    url: byhowiecreations/FileApex
  - type: Download
    url: https://github.com/byhowiecreations/FileApex/releases

desktop:
  Desktop Entry:
    Name: FileApex
    Comment: Local-first file explorer for your own devices
    Exec: fileapex %U
    Icon: fileapex
    Terminal: false
    Type: Application
    Categories: Utility
    MimeType: x-scheme-handler/fileapex
    StartupWMClass: FileApex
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
    X-AppImage-Payload-License: MIT
---
