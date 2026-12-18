---
layout: app

permalink: /MuseLink/
description: "MuseLink remotely connects multiple Muses to authorized files across Windows, Linux, and macOS devices with per-Muse tokens, folder-tree scoping, and optional Windows sandboxed commands."
license: "MIT"

icons:
  - MuseLink/icons/128x128/muse-connector.png

screenshots:
  - MuseLink/screenshot.png

authors:
  - name: "Aenvo"
    url: "https://github.com/Aenvo"

links:
  - type: GitHub
    url: Aenvo/MuseLink
  - type: Download
    url: https://github.com/Aenvo/MuseLink/releases

desktop:
  Desktop Entry:
    Categories: 
    Comment: MuseLink remotely connects multiple Muses to authorized files across Windows,
      Linux, and macOS devices with per-Muse tokens, folder-tree scoping, and optional
      Windows sandboxed commands.
    Exec: muse-connector
    StartupWMClass: muse-connector
    Icon: muse-connector
    Name: MuseLink
    Terminal: false
    Type: Application
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Aenvo|MuseLink|latest|MuseLink-*-x86_64.AppImage.zsync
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
