---
layout: app

permalink: /SpelaionDB/
description: "Desktop database client with first-class SSH tunnels and an MCP server"
license: "Apache-2.0"

icons:
  - SpelaionDB/icons/128x128/spelaion-desktop.png

screenshots:
  - SpelaionDB/screenshot.png

authors:
  - name: "spelaion-dev"
    url: "https://github.com/spelaion-dev"

links:
  - type: GitHub
    url: spelaion-dev/spelaiondb
  - type: Download
    url: https://github.com/spelaion-dev/spelaiondb/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: Desktop database client with first-class SSH tunnels and an MCP server
    Exec: spelaion-desktop
    StartupWMClass: spelaion-desktop
    Icon: spelaion-desktop
    Name: SpelaionDB
    Terminal: false
    Type: Application
    MimeType: application/sql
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
    X-AppImage-Payload-License: Apache-2.0
---
