---
layout: app

permalink: /Dagu/
description: "Run Dagu workflows on this computer"
license: "GPL-3.0"

icons:
  - Dagu/icons/128x128/dagu-desktop.png

screenshots:
  - Dagu/screenshot.png

authors:
  - name: "dagucloud"
    url: "https://github.com/dagucloud"

links:
  - type: GitHub
    url: dagucloud/dagu
  - type: Download
    url: https://github.com/dagucloud/dagu/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: Run Dagu workflows on this computer
    Exec: dagu-desktop
    StartupWMClass: dagu-desktop
    Icon: dagu-desktop
    Name: Dagu Desktop
    Terminal: false
    Type: Application
    X-AppImage-Version: 2.31.1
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
