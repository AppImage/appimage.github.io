---
layout: app

permalink: /HankoMail/
description: "A modern, open-source mail app"
license: "GPL-3.0"

icons:
  - HankoMail/icons/128x128/hankomail.png

screenshots:
  - HankoMail/screenshot.png

authors:
  - name: "mhosseinab"
    url: "https://github.com/mhosseinab"

links:
  - type: GitHub
    url: mhosseinab/hanko-mail
  - type: Download
    url: https://github.com/mhosseinab/hanko-mail/releases

desktop:
  Desktop Entry:
    Categories: Office
    Comment: A modern, open-source mail app
    Exec: hankomail
    StartupWMClass: hankomail
    Icon: hankomail
    Name: HankoMail
    Terminal: false
    Type: Application
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|mhosseinab|hanko-mail|latest|hankomail_*_amd64.AppImage.zsync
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
