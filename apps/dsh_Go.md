---
layout: app

permalink: /dsh_Go/
description: "DeepSeek Harness desktop companion"
license: "AGPL-3.0"

icons:
  - dsh_Go/icons/256x256/io.github.ccch1mneyyy.dsh_go.png

screenshots:
  - dsh_Go/screenshot.png

authors:
  - name: "ccch1mneyyy"
    url: "https://github.com/ccch1mneyyy"

links:
  - type: GitHub
    url: ccch1mneyyy/dsh-Go
  - type: Download
    url: https://github.com/ccch1mneyyy/dsh-Go/releases

desktop:
  Desktop Entry:
    Type: Application
    Version: 1.0
    Name: DSH Go
    Comment: DeepSeek Harness desktop companion
    Exec: dsh_go
    Icon: io.github.ccch1mneyyy.dsh_go
    Terminal: false
    Categories: Development
    StartupNotify: true
    StartupWMClass: io.github.ccch1mneyyy.dsh_go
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
    X-AppImage-Payload-License: AGPL-3.0
---
