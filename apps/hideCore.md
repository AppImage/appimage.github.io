---
layout: app

permalink: /hideCore/
description: "Docker containers, images and volumes, without root"
license: "Apache-2.0"

icons:
  - hideCore/icons/scalable/io.github.youhide.hidecore.svg

screenshots:
  - hideCore/screenshot.png

authors:
  - name: "youhide"
    url: "https://github.com/youhide"

links:
  - type: GitHub
    url: youhide/hideCore
  - type: Download
    url: https://github.com/youhide/hideCore/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: hideCore
    GenericName: Containers
    Comment: Docker containers, images and volumes, without root
    Exec: hidecore
    Icon: io.github.youhide.hidecore
    Terminal: false
    Categories: Development
    Keywords: docker
    StartupWMClass: io.github.youhide.hidecore
    StartupNotify: true
    X-AppImage-Version: 0.9.2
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
    X-AppImage-Payload-License: Apache-2.0
---
