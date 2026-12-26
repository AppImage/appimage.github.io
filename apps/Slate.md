---
layout: app

permalink: /Slate/
description: "Desktop sticky-note task manager"
license: "MIT"

icons:
  - Slate/icons/128x128/slate.png

screenshots:
  - Slate/screenshot.png

authors:
  - name: "rukyti"
    url: "https://github.com/rukyti"

links:
  - type: GitHub
    url: rukyti/Slate
  - type: Download
    url: https://github.com/rukyti/Slate/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Slate
    GenericName: Task Notes
    Comment: Desktop sticky-note task manager
    Exec: slate
    Icon: slate
    Terminal: false
    Categories: Office
    Keywords: tasks
    StartupNotify: false
    StartupWMClass: slate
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
