---
layout: app

permalink: /Tasks/
description: "Kanban task board with encrypted local storage"
license: "MIT"

icons:
  - Tasks/icons/scalable/gtasks.svg
screenshots:
- https://raw.githubusercontent.com/LeonibelDev/gtasks/main/screenshots/board-light.png

authors:
  - name: "LeonibelDev"
    url: "https://github.com/LeonibelDev"

links:
  - type: GitHub
    url: LeonibelDev/gtasks
  - type: Download
    url: https://github.com/LeonibelDev/gtasks/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Tasks
    Comment: Kanban task board with encrypted local storage
    Exec: gtasks --open
    Icon: gtasks
    Terminal: false
    Categories: Utility
    Keywords: task
    StartupNotify: true
    StartupWMClass: gtasks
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
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: MIT
---
