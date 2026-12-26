---
layout: app

permalink: /Cota_PDF/
description: "Fast PDF reader, editor, and CAD measurement tool in pure Rust"
license: "MIT"

icons:
  - Cota_PDF/icons/256x256/cotapdf.png

screenshots:
  - Cota_PDF/screenshot.png

authors:
  - name: "robexe7"
    url: "https://github.com/robexe7"

links:
  - type: GitHub
    url: robexe7/cotapdf
  - type: Download
    url: https://github.com/robexe7/cotapdf/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Cota PDF
    Comment: Fast PDF reader, editor, and CAD measurement tool in pure Rust
    Exec: cotapdf %F
    Icon: cotapdf
    Terminal: false
    Categories: Office
    MimeType: application/pdf
    StartupWMClass: visor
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
