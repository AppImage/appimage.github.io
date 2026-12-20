---
layout: app

permalink: /Archive_Unpacker/
description: "Browse & extract RAR, 7z & ZIP archives effortlessly"

icons:
  - Archive_Unpacker/icons/256x256/sc-archive-unpacker.png

screenshots:
  - Archive_Unpacker/screenshot.png

authors:
  - name: "sc-software-tools"
    url: "https://github.com/sc-software-tools"

links:
  - type: GitHub
    url: sc-software-tools/sc-utility-suite-dist
  - type: Download
    url: https://github.com/sc-software-tools/sc-utility-suite-dist/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Archive Unpacker
    GenericName: Archive Manager
    Comment: Browse & extract RAR, 7z & ZIP archives effortlessly
    Exec: sc-archive-unpacker %F
    Icon: sc-archive-unpacker
    Terminal: false
    Categories: Utility
    StartupWMClass: ArchiveUnpacker.Desktop
    MimeType: application/zip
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
    X-AppImage-Glibc-Required: GLIBC_2.33
---
