---
layout: app

permalink: /Picasso/
description: "Fast local photo library, viewer, and editor"
license: "MIT"

icons:
  - Picasso/icons/256x256/picasso.png

screenshots:
  - Picasso/screenshot.png

authors:
  - name: "kuopinghsu"
    url: "https://github.com/kuopinghsu"

links:
  - type: GitHub
    url: kuopinghsu/Picasso
  - type: Download
    url: https://github.com/kuopinghsu/Picasso/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Picasso
    GenericName: Photo Library
    Comment: Fast local photo library, viewer, and editor
    Exec: picasso %F
    Icon: picasso
    Terminal: false
    StartupWMClass: picasso
    Categories: Graphics
    Keywords: photo
    MimeType: inode/directory
    X-AppImage-Version: 0.9.6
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
    X-AppImage-Glibc-Required: GLIBC_2.28
    X-AppImage-Payload-License: MIT
---
