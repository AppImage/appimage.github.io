---
layout: app

permalink: /Jetfin/
description: "Native Jellyfin client"
license: "GPL-3.0"

icons:
  - Jetfin/icons/scalable/kattri.svg

screenshots:
  - Jetfin/screenshot.png

authors:
  - name: "Archerkattri"
    url: "https://github.com/Archerkattri"

links:
  - type: GitHub
    url: Archerkattri/jetfin
  - type: Download
    url: https://github.com/Archerkattri/jetfin/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.4
    Name: Jetfin
    GenericName: Media client
    Comment: Native Jellyfin client
    Exec: kattri %u
    Icon: kattri
    Terminal: false
    Categories: AudioVideo
    StartupNotify: true
    MimeType: x-scheme-handler/jellyfin
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Archerkattri|jetfin|latest|kattri-*-linux-x64.AppImage.zsync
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
    X-AppImage-Payload-License: GPL-3.0
---
