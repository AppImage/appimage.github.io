---
layout: app

permalink: /purr/
description: "purr's desktop shell: a native window over the server"

icons:
  - purr/icons/128x128/purr.png

screenshots:
  - purr/screenshot.png

authors:
  - name: "purr-labs"
    url: "https://github.com/purr-labs"

links:
  - type: GitHub
    url: purr-labs/purr
  - type: Download
    url: https://github.com/purr-labs/purr/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: 'purr''s desktop shell: a native window over the server'
    Exec: purr
    StartupWMClass: purr
    Icon: purr
    Name: purr
    Terminal: false
    Type: Application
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
---
