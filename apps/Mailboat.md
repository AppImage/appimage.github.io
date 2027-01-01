---
layout: app

permalink: /Mailboat/
description: "All your Gmail accounts, in one calm inbox"
license: "GPL-3.0"

icons:
  - Mailboat/icons/128x128/mailboat.png

screenshots:
  - Mailboat/screenshot.png

authors:
  - name: "nwoolls"
    url: "https://github.com/nwoolls"

links:
  - type: GitHub
    url: nwoolls/mailboat
  - type: Download
    url: https://github.com/nwoolls/mailboat/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Mailboat
    Comment: All your Gmail accounts, in one calm inbox
    Exec: mailboat %u
    Icon: mailboat
    StartupWMClass: mailboat
    Terminal: false
    Categories: Network
    Keywords: email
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
    X-AppImage-Payload-License: GPL-3.0
---
