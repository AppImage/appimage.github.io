---
layout: app

permalink: /Worklyn/
description: "Agents plan, build and test; you approve every step"
license: "Apache-2.0"

icons:
  - Worklyn/icons/512x512/worklyn.png

screenshots:
  - Worklyn/screenshot.png

authors:
  - name: "worklyn-ai"
    url: "https://github.com/worklyn-ai"

links:
  - type: GitHub
    url: worklyn-ai/worklyn
  - type: Download
    url: https://github.com/worklyn-ai/worklyn/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Worklyn
    GenericName: AI software team
    Comment: Agents plan, build and test
    Exec: worklyn-desktop %U
    Icon: worklyn
    Terminal: false
    Categories: Development
    Keywords: AI
    MimeType: x-scheme-handler/worklyn
    StartupWMClass: worklyn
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
    X-AppImage-Payload-License: Apache-2.0
---
