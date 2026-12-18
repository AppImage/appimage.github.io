---
layout: app

permalink: /KaaL_File_Explorer/
description: "Universal Cross-Platform File Explorer with LAN Airdrop, Cleaners & All-in-One Studio"

icons:
  - KaaL_File_Explorer/icons/scalable/kaaal-file-explorer.svg

screenshots:
  - KaaL_File_Explorer/screenshot.png

authors:
  - name: "Kaal581993"
    url: "https://github.com/Kaal581993"

links:
  - type: GitHub
    url: Kaal581993/KAAL-FILE-EXPLORER
  - type: Download
    url: https://github.com/Kaal581993/KAAL-FILE-EXPLORER/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: KaaL File Explorer
    GenericName: File Manager
    Comment: Universal Cross-Platform File Explorer with LAN Airdrop, Cleaners & All-in-One
      Studio
    Exec: kaaal-file-explorer %U
    Icon: kaaal-file-explorer
    Terminal: false
    Categories: System
    Keywords: folder
    StartupNotify: true
    StartupWMClass: kaaal-file-explorer
    MimeType: inode/directory
    Actions: NewWindow
    X-AppImage-Version: 0.1.1
  Desktop Action NewWindow:
    Name: New Window
    Exec: kaaal-file-explorer --new-window
    X-Shani-FileManager: true
    X-Shani-Default-FileManager: true
    X-Shani-Portal-FileChooser: true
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
---
