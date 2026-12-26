---
layout: app

permalink: /MXterm/
description: "Personal desktop SSH/SFTP client"
license: "MIT"

icons:
  - MXterm/icons/128x128/m-xterm.png

screenshots:
  - MXterm/screenshot.png

authors:
  - name: "syscryer"
    url: "https://github.com/syscryer"

links:
  - type: GitHub
    url: syscryer/mxterm
  - type: Download
    url: https://github.com/syscryer/mxterm/releases

desktop:
  Desktop Entry:
    Categories: 
    Comment: Personal desktop SSH/SFTP client
    Exec: m-xterm
    StartupWMClass: m-xterm
    Icon: m-xterm
    Name: MXterm
    Terminal: false
    Type: Application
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
    X-AppImage-Payload-License: MIT
---
