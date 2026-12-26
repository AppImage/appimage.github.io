---
layout: app

permalink: /py-wk/
description: "The English Wiktionary on your desktop"
license: "GPL-3.0"

icons:
  - py-wk/icons/scalable/py-wk.svg

screenshots:
  - py-wk/screenshot.png

authors:
  - name: "nivaca"
    url: "https://github.com/nivaca"

links:
  - type: GitHub
    url: nivaca/py-wk
  - type: Download
    url: https://github.com/nivaca/py-wk/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: py-wk
    GenericName: Dictionary
    Comment: The English Wiktionary on your desktop
    Comment[es]: El Wiktionary en inglés en tu escritorio
    Keywords: dictionary
    Categories: Office
    Icon: py-wk
    Exec: py-wk %U
    Terminal: false
    StartupNotify: true
    StartupWMClass: py-wk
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
