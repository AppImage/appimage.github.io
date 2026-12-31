---
layout: app

permalink: /KiteSpaces/
description: "Lightweight iGPU-first PDF reader, Sketch-Vector annotator, Snappy math recognizer, and offline toolkit"
license: "MIT OR Apache-2.0"

icons:
  - KiteSpaces/icons/256x256/kitespaces.png

screenshots:
  - KiteSpaces/screenshot.png

authors:
  - name: "AmanBanik"
    url: "https://github.com/AmanBanik"

links:
  - type: GitHub
    url: AmanBanik/KiteSpaces
  - type: Download
    url: https://github.com/AmanBanik/KiteSpaces/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: KiteSpaces
    GenericName: PDF Reader & Sketch Studio
    Comment: Lightweight iGPU-first PDF reader, Sketch-Vector annotator, Snappy math
      recognizer, and offline toolkit
    Exec: kitespaces %U
    TryExec: kitespaces
    Icon: kitespaces
    Terminal: false
    MimeType: application/pdf
    Categories: Office
    Keywords: PDF
    StartupNotify: true
    StartupWMClass: kitespaces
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
