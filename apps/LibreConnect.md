---
layout: app

permalink: /LibreConnect/
description: "Universal desktop client, offline ZIP recording player, batch downloader, and video exporter for Adobe Connect"
license: "GPL-3.0-only"

icons:
  - LibreConnect/icons/128x128/libreconnect.png

screenshots:
  - LibreConnect/screenshot.png

authors:
  - name: "amirreza-a2a"
    url: "https://github.com/amirreza-a2a"

links:
  - type: GitHub
    url: amirreza-a2a/libreconnect
  - type: Download
    url: https://github.com/amirreza-a2a/libreconnect/releases

desktop:
  Desktop Entry:
    Version: 1.0
    Type: Application
    Name: LibreConnect
    GenericName: Adobe Connect Client & Offline Player
    Comment: Universal desktop client, offline ZIP recording player, batch downloader,
      and video exporter for Adobe Connect
    Exec: libreconnect %u
    Icon: libreconnect
    Terminal: false
    Categories: Education
    MimeType: x-scheme-handler/connectpro
    StartupNotify: true
    StartupWMClass: libreconnect
    Keywords: Adobe Connect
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
