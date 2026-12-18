---
layout: app

permalink: /Serika_Code/
description: "A fast, native coding agent: chat with any model, edit your project, review every change"
license: "Apache-2.0"

icons:
  - Serika_Code/icons/128x128/serika-code.png
screenshots:
- https://raw.githubusercontent.com/serika-dev/serika-code/main/docs/screenshots/chat.png

authors:
  - name: "serika-dev"
    url: "https://github.com/serika-dev"

links:
  - type: GitHub
    url: serika-dev/serika-code
  - type: Download
    url: https://github.com/serika-dev/serika-code/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Serika Code
    GenericName: Coding Agent
    Comment: 'A fast, native coding agent: chat with any model, edit your project, review
      every change'
    Exec: serika-code %U
    Icon: serika-code
    Terminal: false
    Categories: Development
    Keywords: ai
    StartupWMClass: serika-code
    StartupNotify: true
    Actions: software
  Desktop Action software:
    Name: Open without GPU drawing
    Exec: serika-code --software
  Desktop Action x11:
    Name: Open on X11 (XWayland)
    Exec: serika-code --x11
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|serika-dev|serika-code|latest|serika-code-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: Apache-2.0
---
