---
layout: app

permalink: /Vesper/
description: "Vesper desktop app: an AI agent for your folders and documents."
license: "MIT"

icons:
  - Vesper/icons/1024x1024/vesper.png

screenshots:
  - Vesper/screenshot.png

authors:
  - name: "Kernel-Hunter"
    url: "https://github.com/Kernel-Hunter"

links:
  - type: GitHub
    url: Kernel-Hunter/vesper
  - type: Download
    url: https://github.com/Kernel-Hunter/vesper/releases

desktop:
  Desktop Entry:
    Name: Vesper
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: vesper
    StartupWMClass: Vesper
    X-AppImage-Version: 0.58.1
    Comment: 'Vesper desktop app: an AI agent for your folders and documents.'
    Categories: Office
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT

electron: {"name":"vesper-desktop","productName":"Vesper","version":"0.58.1","private":true,"description":"Vesper desktop app: an AI agent for your folders and documents.","author":"Karim Masmoudi","homepage":"https://github.com/Kernel-Hunter/vesper","main":"dist/main.js"}
---
