---
layout: app

permalink: /Psiche/
description: "Write books in Markdown, with their history in Git"
license: "GPL-3.0"

icons:
  - Psiche/icons/256x256/psiche.png

screenshots:
  - Psiche/screenshot.png

authors:
  - name: "davide-truzzi"
    url: "https://github.com/davide-truzzi"

links:
  - type: GitHub
    url: davide-truzzi/psiche
  - type: Download
    url: https://github.com/davide-truzzi/psiche/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Psiche Writer
    GenericName: Book editor
    Comment: Write books in Markdown, with their history in Git
    Exec: psiche %f
    Icon: psiche
    Terminal: false
    Categories: Office
    StartupWMClass: it.infog.psiche.ui.WriterApp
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
    X-AppImage-Payload-License: GPL-3.0
---
