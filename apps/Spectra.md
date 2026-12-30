---
layout: app

permalink: /Spectra/
description: "GPU-accelerated scientific visualization"
license: "MIT"

icons:
  - Spectra/icons/128x128/spectra.png

screenshots:
  - Spectra/screenshot.png

authors:
  - name: "danlil240"
    url: "https://github.com/danlil240"

links:
  - type: GitHub
    url: danlil240/Spectra
  - type: Download
    url: https://github.com/danlil240/Spectra/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Spectra
    Comment: GPU-accelerated scientific visualization
    Icon: spectra
    Exec: spectra %F
    Terminal: false
    Categories: Science
    MimeType: text/csv
    StartupWMClass: Spectra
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
