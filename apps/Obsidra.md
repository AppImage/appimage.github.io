---
layout: app

permalink: /Obsidra/
description: "Browse and organise your files"
license: "MIT"

icons:
  - Obsidra/icons/scalable/io.github.maremon7415.Obsidra.svg

screenshots:
  - Obsidra/screenshot.png

authors:
  - name: "maremon7415"
    url: "https://github.com/maremon7415"

links:
  - type: GitHub
    url: maremon7415/obsidra
  - type: Download
    url: https://github.com/maremon7415/obsidra/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Obsidra
    GenericName: File manager
    GenericName[bn]: ফাইল ম্যানেজার
    Comment: Browse and organise your files
    Comment[bn]: আপনার ফাইল দেখুন আর গুছিয়ে রাখুন
    Exec: obsidra %U
    Icon: io.github.maremon7415.Obsidra
    Terminal: false
    StartupNotify: true
    DBusActivatable: true
    Categories: GTK
    Keywords: folder
    Keywords[bn]: ফোল্ডার
    MimeType: inode/directory
    Actions: new-window
  Desktop Action new-window:
    Name: New window
    Name[bn]: নতুন উইন্ডো
    Exec: obsidra --new-window
  Desktop Action new-tab:
    Name: New tab
    Name[bn]: নতুন ট্যাব
    Exec: obsidra --new-tab
  Desktop Action home:
    Name: Home folder
    Name[bn]: হোম ফোল্ডার
    Exec: obsidra --home
  Desktop Action trash:
    Name: Trash
    Name[bn]: ট্র্যাশ
    Exec: obsidra --trash
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: MIT
---
