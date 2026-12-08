---
layout: app

permalink: /Firelink/
description: "A fast cross-platform desktop download manager powered by Rust and Tauri"
license: "MIT"

icons:
  - Firelink/icons/128x128/firelink.png

screenshots:
  - Firelink/screenshot.png

authors:
  - name: "nimbold"
    url: "https://github.com/nimbold"

links:
  - type: GitHub
    url: nimbold/Firelink
  - type: Download
    url: https://github.com/nimbold/Firelink/releases

desktop:
  Desktop Entry:
    Categories: 
    Comment: A fast cross-platform desktop download manager powered by Rust and Tauri
    Exec: firelink %U
    StartupWMClass: firelink
    Icon: firelink
    Name: Firelink
    Terminal: false
    Type: Application
    MimeType: application/x-bittorrent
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
