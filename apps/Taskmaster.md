---
layout: app

permalink: /Taskmaster/
description: "One master plans, cheap workers build in parallel, every page is checked before it is done."
license: "MIT"

icons:
  - Taskmaster/icons/128x128/taskmaster-desktop.png

screenshots:
  - Taskmaster/screenshot.png

authors:
  - name: "narensen"
    url: "https://github.com/narensen"

links:
  - type: GitHub
    url: narensen/Taskmaster
  - type: Download
    url: https://github.com/narensen/Taskmaster/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: One master plans, cheap workers build in parallel, every page is checked
      before it is done.
    Exec: taskmaster-desktop
    StartupWMClass: taskmaster-desktop
    Icon: taskmaster-desktop
    Name: Taskmaster
    Terminal: false
    Type: Application
    X-AppImage-Version: 2.1.0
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
