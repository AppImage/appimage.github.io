---
layout: app

permalink: /GPUTube/
description: "Lightweight, configurable YouTube desktop client"
license: "AGPL-3.0"

icons:
  - GPUTube/icons/256x256/gputube.png

screenshots:
  - GPUTube/screenshot.png

authors:
  - name: "antlis"
    url: "https://github.com/antlis"

links:
  - type: GitHub
    url: antlis/gputube
  - type: Download
    url: https://github.com/antlis/gputube/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: GPUTube
    GenericName: YouTube client
    Comment: Lightweight, configurable YouTube desktop client
    Exec: gputube
    Icon: gputube
    Terminal: false
    Categories: AudioVideo
    Keywords: youtube
    StartupWMClass: gputube
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|antlis|gputube|latest|gputube-*-x86_64.AppImage.zsync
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
    X-AppImage-Payload-License: AGPL-3.0
---
