---
layout: app

permalink: /OpenLapwing/
description: "Local Multi-Protocol AI Gateway for Coding Agents"
license: "MIT"

icons:
  - OpenLapwing/icons/512x512/lapwing.png

screenshots:
  - OpenLapwing/screenshot.png

authors:
  - name: "open-free-llm-api"
    url: "https://github.com/open-free-llm-api"

links:
  - type: GitHub
    url: open-free-llm-api/openlapwing
  - type: Download
    url: https://github.com/open-free-llm-api/openlapwing/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: OpenLapwing
    Comment: Local Multi-Protocol AI Gateway for Coding Agents
    Exec: lapwing-desktop %u
    Icon: lapwing
    Terminal: false
    Categories: Development
    MimeType: x-scheme-handler/lapwing
    StartupNotify: true
    StartupWMClass: Lapwing
    X-AppImage-Version: 0.1.19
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
