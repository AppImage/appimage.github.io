---
layout: app

permalink: /Outlo/
description: "Mail client for the Linux desktop. Works with Outlook.com and Microsoft 365 accounts."
license: "GPL-3.0"

icons:
  - Outlo/icons/128x128/outlo.png

screenshots:
  - Outlo/screenshot.png

authors:
  - name: "SiroxCW"
    url: "https://github.com/SiroxCW"

links:
  - type: GitHub
    url: SiroxCW/Outlo
  - type: Download
    url: https://github.com/SiroxCW/Outlo/releases

desktop:
  Desktop Entry:
    Name: Outlo Mail
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: outlo
    StartupWMClass: outlo
    X-AppImage-Version: 1.0.0
    Keywords: mail
    Comment: Mail client for the Linux desktop. Works with Outlook.com and Microsoft
      365 accounts.
    Categories: Office
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: GPL-3.0

electron: {"name":"outlo","productName":"Outlo Mail","version":"1.0.0","description":"Mail client for the Linux desktop. Works with Outlook.com, Microsoft 365, Gmail and IMAP accounts.","license":"GPL-3.0-only","author":"SiroxCW <75880834+SiroxCW@users.noreply.github.com>","homepage":"https://github.com/SiroxCW/Outlo","repository":"github:SiroxCW/Outlo","private":true,"main":"./out/main/index.js","desktopName":"outlo.desktop","engines":{"node":">=22.12"}}
---
