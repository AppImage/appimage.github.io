---
layout: app

permalink: /GT3_Revisited/
description: "Open reimplementation of the Gran Turismo 3 engine (needs your own disc image)"
license: "MIT"

icons:
  - GT3_Revisited/icons/1024x1024/gt3r.png

screenshots:
  - GT3_Revisited/screenshot.png

authors:
  - name: "matt-pulsipher"
    url: "https://github.com/matt-pulsipher"

links:
  - type: GitHub
    url: matt-pulsipher/GT3-revisited
  - type: Download
    url: https://github.com/matt-pulsipher/GT3-revisited/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: GT3 Revisited
    Comment: Open reimplementation of the Gran Turismo 3 engine (needs your own disc
      image)
    Exec: gt3r %f
    Icon: gt3r
    Terminal: false
    Categories: Game
    MimeType: application/x-iso9660-image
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
