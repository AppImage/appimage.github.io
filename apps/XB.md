---
layout: app

permalink: /XB/
description: "Experimental Xbox app installer for Linux"
license: "GPL-3.0"

icons:
  - XB/icons/scalable/xblinux.svg

screenshots:
  - XB/screenshot.png

authors:
  - name: "Peterson047"
    url: "https://github.com/Peterson047"

links:
  - type: GitHub
    url: Peterson047/XBLinux
  - type: Download
    url: https://github.com/Peterson047/XBLinux/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: XBLinux
    Comment: Experimental Xbox app installer for Linux
    Exec: xblinux
    Icon: xblinux
    Categories: Game
    Terminal: false
    StartupWMClass: Xblinux
    StartupNotify: true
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
