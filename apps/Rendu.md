---
layout: app

permalink: /Rendu/
description: "Lightweight desktop Markdown viewer"
license: "MIT"

icons:
  - Rendu/icons/128x128/rendu.png

screenshots:
  - Rendu/screenshot.png

authors:
  - name: "kashioka"
    url: "https://github.com/kashioka"

links:
  - type: GitHub
    url: kashioka/Rendu
  - type: Download
    url: https://github.com/kashioka/Rendu/releases

desktop:
  Desktop Entry:
    Categories: Utility
    Comment: Lightweight desktop Markdown viewer
    Exec: rendu
    StartupWMClass: rendu
    Icon: rendu
    Name: Rendu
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
    X-AppImage-Payload-License: MIT
---
