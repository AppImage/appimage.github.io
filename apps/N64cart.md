---
layout: app

permalink: /N64cart/
description: "Manage files on N64cart over USB or remote proxy"
license: "BSD-2-Clause"

icons:
  - N64cart/icons/scalable/romfs-manager.svg
screenshots:
- https://raw.githubusercontent.com/pdaxrom/N64cart/main/pics/romfs-manager.png

authors:
  - name: "pdaxrom"
    url: "https://github.com/pdaxrom"

links:
  - type: GitHub
    url: pdaxrom/N64cart
  - type: Download
    url: https://github.com/pdaxrom/N64cart/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: ROMFS Manager
    Comment: Manage files on N64cart over USB or remote proxy
    Exec: romfs-manager %F
    Icon: romfs-manager
    Terminal: false
    Categories: Utility
    StartupWMClass: ROMFS Manager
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: BSD-2-Clause

appdata:
  Type: desktop-application
  ID: org.pdaxrom.romfsmanager
  Name:
    C: ROMFS Manager
  Summary:
    C: Manage files on N64cart over USB or remote proxy
  Description:
    C: >-
      <p>ROMFS Manager is the desktop utility for N64cart, allowing you to browse,
            upload, download, and organize ROMs and files on the cartridge flash over
            USB or through a remote proxy.</p>
  ProjectLicense: BSD-2-Clause
  Url:
    homepage: https://github.com/pdaxrom/N64cart
    bugtracker: https://github.com/pdaxrom/N64cart/issues
  Launchable:
    desktop-id:
    - org.pdaxrom.romfsmanager.desktop
  Provides:
    binaries:
    - romfs-manager
  Screenshots:
  - default: true
    caption:
      C: ROMFS Manager main window
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/pdaxrom/N64cart/main/pics/romfs-manager.png
      lang: C
  Releases:
  - version: '2.0'
    unix-timestamp: 1798588800
  ContentRating:
    oars-1.1: {}
---
