---
layout: app

permalink: /HookEcho/
description: "Advanced NEXRAD weather radar viewer"
license: "GPL-3.0-only"

icons:
  - HookEcho/icons/128x128/hookecho.png
screenshots:
- https://raw.githubusercontent.com/d4vid87/hookecho/main/docs/shots/alltilts.jpg

authors:
  - name: "d4vid87"
    url: "https://github.com/d4vid87"

links:
  - type: GitHub
    url: d4vid87/hookecho
  - type: Download
    url: https://github.com/d4vid87/hookecho/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: HookEcho
    Comment: Advanced NEXRAD weather radar viewer
    Exec: hookecho %u
    Icon: hookecho
    Terminal: false
    Categories: Science
    Keywords: weather
    MimeType: x-scheme-handler/hookecho
    StartupWMClass: hookecho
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
