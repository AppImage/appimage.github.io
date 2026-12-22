---
layout: app

permalink: /FigSmith/
description: "Local-first MIT biological schematic & multi-panel manuscript figure studio for Desktop, Web WASM, and HPC CLI"
license: "MIT"

icons:
  - FigSmith/icons/128x128/figsmith-desktop.png

screenshots:
  - FigSmith/screenshot.png

authors:
  - name: "jameshyojaelee"
    url: "https://github.com/jameshyojaelee"

links:
  - type: GitHub
    url: jameshyojaelee/FigSmith
  - type: Download
    url: https://github.com/jameshyojaelee/FigSmith/releases

desktop:
  Desktop Entry:
    Categories: Education
    Comment: Local-first MIT biological schematic & multi-panel manuscript figure studio
      for Desktop, Web WASM, and HPC CLI
    Exec: figsmith-desktop %F
    StartupWMClass: figsmith-desktop
    Icon: figsmith-desktop
    Name: FigSmith
    Terminal: false
    Type: Application
    MimeType: application/vnd.figsmith.scene+json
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
