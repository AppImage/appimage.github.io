---
layout: app

permalink: /OpenWick/
description: "OpenWick: a private, local trading terminal."
license: "MIT"

icons:
  - OpenWick/icons/1024x1024/openwick.png

screenshots:
  - OpenWick/screenshot.png

authors:
  - name: "openwickhq"
    url: "https://github.com/openwickhq"

links:
  - type: GitHub
    url: openwickhq/OpenWick
  - type: Download
    url: https://github.com/openwickhq/OpenWick/releases

desktop:
  Desktop Entry:
    Name: OpenWick
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: openwick
    StartupWMClass: OpenWick
    X-AppImage-Version: 0.4.3
    Comment: 'OpenWick: a private, local trading terminal.'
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
    X-AppImage-Glibc-Required: GLIBC_2.25
    X-AppImage-Payload-License: MIT
---
