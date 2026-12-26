---
layout: app

permalink: /mdv/
description: "An offline Markdown viewer."
license: "0BSD"

icons:
  - mdv/icons/scalable/dev.gesslar.mdv.svg
screenshots:
- https://raw.githubusercontent.com/gesslar/mdv/v2.9.0/screenshots/syntax-highlighting.png

authors:
  - name: "gesslar"
    url: "https://github.com/gesslar"

links:
  - type: GitHub
    url: gesslar/mdv
  - type: Download
    url: https://github.com/gesslar/mdv/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: mdv
    GenericName: Markdown Viewer
    Comment: An offline Markdown viewer.
    Exec: mdv %F
    Icon: dev.gesslar.mdv
    Terminal: false
    Categories: Office
    MimeType: text/markdown
    StartupWMClass: dev.gesslar.mdv
    StartupNotify: true
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|gesslar|mdv|latest|mdv-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created Signature made Mon Dec 14 03:30:47 2026 UTC                using RSA key
      CB2E03959ADC73D754EBA1E450B7A915731D8FD4 Can''t check signature: No public key'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: 0BSD
---
