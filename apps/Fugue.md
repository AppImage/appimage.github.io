---
layout: app

permalink: /Fugue/
description: "Node-based workflows for local AI"

icons:
  - Fugue/icons/scalable/fugue.svg

screenshots:
  - Fugue/screenshot.png

authors:
  - name: "bmaltais"
    url: "https://github.com/bmaltais"

links:
  - type: GitHub
    url: bmaltais/fugue
  - type: Download
    url: https://github.com/bmaltais/fugue/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Fugue
    Comment: Node-based workflows for local AI
    Exec: fugue %f
    Icon: fugue
    Terminal: false
    Categories: Utility
    MimeType: application/x-fugue-workflow
    StartupWMClass: fugue
  AppImageHub:
    X-AppImage-UpdateInformation: zsync|https://raw.githubusercontent.com/bmaltais/fugue/appimage-zsync/Fugue-x86_64.AppImage.zsync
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
---
