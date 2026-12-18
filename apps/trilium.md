---
layout: app

permalink: /trilium/
description: "Build your personal knowledge base with Trilium Notes"
license: "AGPL-3.0"

icons:
  - trilium/icons/256x256/trilium.png

screenshots:
  - trilium/screenshot.png

authors:
  - name: "zadam"
    url: "https://github.com/zadam"

links:
  - type: GitHub
    url: zadam/trilium
  - type: Download
    url: https://github.com/zadam/trilium/releases

desktop:
  Desktop Entry:
    Name: Trilium Notes
    Comment: Build your personal knowledge base with Trilium Notes
    Keywords: Trillium
    Exec: trilium %U
    Icon: trilium
    Type: Application
    StartupNotify: true
    StartupWMClass: trilium
    Categories: Office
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
    X-AppImage-Glibc-Required: GLIBC_2.32
    X-AppImage-Payload-License: AGPL-3.0

electron: {"name":"trilium","main":"entry.mjs","version":"0.108.0","author":{"name":"Trilium Notes Team","email":"contact@eliandoran.me","url":"https://triliumnotes.org"},"license":"AGPL-3.0-or-later","description":"Build your personal knowledge base with Trilium Notes","dependencies":{"better-sqlite3":"13.2.0"},"config":{}}
---
