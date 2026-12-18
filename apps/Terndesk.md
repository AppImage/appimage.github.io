---
layout: app

permalink: /Terndesk/
description: "A fast, keyboard-first, local-first email client"

icons:
  - Terndesk/icons/128x128/tern.png

screenshots:
  - Terndesk/screenshot.png

authors:
  - name: "terndesk"
    url: "https://github.com/terndesk"

links:
  - type: GitHub
    url: terndesk/tern-releases
  - type: Download
    url: https://github.com/terndesk/tern-releases/releases

desktop:
  Desktop Entry:
    Categories: Office
    Comment: A fast, keyboard-first, local-first email client
    Exec: tern %U
    StartupWMClass: tern
    Icon: tern
    Name: Terndesk
    GenericName: Email
    Keywords: mail
    Terminal: false
    Type: Application
    MimeType: x-scheme-handler/mailto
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
