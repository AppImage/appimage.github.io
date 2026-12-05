---
layout: app

permalink: /Dupster/
description: "Find duplicate files and free up space, safely"
license: "Apache-2.0"

icons:
  - Dupster/icons/512x512/dupster.png

screenshots:
  - Dupster/screenshot.png

authors:
  - name: "karimz1"
    url: "https://github.com/karimz1"

links:
  - type: GitHub
    url: karimz1/dupster
  - type: Download
    url: https://github.com/karimz1/dupster/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Dupster
    GenericName: Duplicate File Finder
    GenericName[de]: Doppelte Dateien finden
    GenericName[zh_CN]: 重复文件查找器
    Comment: Find duplicate files and free up space, safely
    Comment[de]: Findet doppelte Dateien und schafft sicher Platz
    Comment[zh_CN]: 安全地查找重复文件并释放空间
    Exec: Dupster %F
    Icon: dupster
    Terminal: false
    Categories: Utility
    Keywords: duplicate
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
