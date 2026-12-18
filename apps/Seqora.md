---
layout: app

permalink: /Seqora/
description: "A local-first database desktop workbench"

icons:
  - Seqora/icons/128x128/seqora.png

screenshots:
  - Seqora/screenshot.png

authors:

links:
  - type: Download
    url: https://releases.seqora.dev/latest/linux/appimage

desktop:
  Desktop Entry:
    Categories: Development
    Comment: A local-first database desktop workbench
    Exec: seqora %U
    StartupWMClass: seqora
    Icon: seqora
    Name: Seqora
    Terminal: false
    Type: Application
    MimeType: application/sql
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
