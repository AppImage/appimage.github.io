---
layout: app

permalink: /Noteelus/
description: "Offline notebook with live math tables, charts, offline maps, and encrypted vaults"

icons:
  - Noteelus/icons/256x256/noteelus.png

screenshots:
  - Noteelus/screenshot.png

authors:
  - name: "Noteelus"
    url: "https://github.com/Noteelus"

links:
  - type: GitHub
    url: Noteelus/noteelus.github.io
  - type: Download
    url: https://github.com/Noteelus/noteelus.github.io/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Noteelus
    Comment: Offline notebook with live math tables, charts, offline maps, and encrypted
      vaults
    Exec: AppRun %F
    Icon: noteelus
    Categories: Office
    Terminal: false
    StartupWMClass: com-melanoxy-noteelus-MainKt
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
    X-AppImage-Glibc-Required: GLIBC_2.17

appdata:
  Type: desktop-application
  ID: com.melanoxy.noteelus
  Name:
    C: Noteelus
  Summary:
    C: Offline notebook with live math tables, charts, offline maps, and encrypted vaults
  Url:
    homepage: https://noteelus.github.io/
  Launchable:
    desktop-id:
    - noteelus.desktop
  Releases:
  - version: 1.0.255
    unix-timestamp: 1797724800
---
