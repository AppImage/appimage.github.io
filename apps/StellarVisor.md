---
layout: app

permalink: /StellarVisor/
description: "A very light reader and editor for your files"
license: "GPL-3.0"

icons:
  - StellarVisor/icons/128x128/stellarvisor.png

screenshots:
  - StellarVisor/screenshot.png

authors:
  - name: "estebanarosemena"
    url: "https://github.com/estebanarosemena"

links:
  - type: GitHub
    url: estebanarosemena/StellarVisor
  - type: Download
    url: https://github.com/estebanarosemena/StellarVisor/releases

desktop:
  Desktop Entry:
    Categories: Office
    Comment: A very light reader and editor for your files
    Exec: stellarvisor %F
    StartupWMClass: stellarvisor
    Icon: stellarvisor
    Name: StellarVisor
    Terminal: false
    Type: Application
    MimeType: text/markdown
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
    X-AppImage-Payload-License: GPL-3.0
---
