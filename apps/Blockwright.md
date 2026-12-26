---
layout: app

permalink: /Blockwright/
description: "Self-hosted catalog, map builder and print-plate maker for Dungeon Blocks STL files."
license: "GPL-2.0"

icons:
  - Blockwright/icons/512x512/blockwright.png

screenshots:
  - Blockwright/screenshot.png

authors:
  - name: "accidental-expert"
    url: "https://github.com/accidental-expert"

links:
  - type: GitHub
    url: accidental-expert/blockwright
  - type: Download
    url: https://github.com/accidental-expert/blockwright/releases

desktop:
  Desktop Entry:
    Name: Blockwright
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: blockwright
    StartupWMClass: io.github.accidental_expert.Blockwright
    X-AppImage-Version: 0.1.7
    Comment: Self-hosted catalog, map builder and print-plate maker for Dungeon Blocks
      STL files.
    Categories: Graphics
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: GPL-2.0
---
