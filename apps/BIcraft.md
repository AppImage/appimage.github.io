---
layout: app

permalink: /BIcraft/
description: "Open, read and edit Power BI reports and models"
license: "MIT OR Apache-2.0"

icons:
  - BIcraft/icons/scalable/io.github.digorpeptra.bicraft.svg

screenshots:
  - BIcraft/screenshot.png

authors:
  - name: "digorpeptra"
    url: "https://github.com/digorpeptra"

links:
  - type: GitHub
    url: digorpeptra/BIcraft
  - type: Download
    url: https://github.com/digorpeptra/BIcraft/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: BIcraft
    GenericName: Report reader
    Comment: Open, read and edit Power BI reports and models
    Exec: bicraft %f
    TryExec: bicraft
    Icon: io.github.digorpeptra.bicraft
    Terminal: false
    Categories: Office
    MimeType: application/x-pbix
    Keywords: pbix
    StartupWMClass: io.github.digorpeptra.bicraft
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
