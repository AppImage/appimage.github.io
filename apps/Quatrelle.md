---
layout: app

permalink: /Quatrelle/
description: "Read, write and organise your email"
license: "MIT OR Apache-2.0"

icons:
  - Quatrelle/icons/scalable/ai.storyteller.quatrelle.svg

screenshots:
  - Quatrelle/screenshot.png

authors:
  - name: "dgaudin"
    url: "https://github.com/dgaudin"

links:
  - type: GitHub
    url: dgaudin/quatrelle
  - type: Download
    url: https://github.com/dgaudin/quatrelle/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Quatrelle
    GenericName: Email
    Comment: Read, write and organise your email
    Exec: quatrelle %U
    TryExec: quatrelle
    Icon: ai.storyteller.quatrelle
    Terminal: false
    StartupNotify: false
    StartupWMClass: ai.storyteller.quatrelle
    Categories: Network
    Keywords: email
    MimeType: x-scheme-handler/mailto
    X-AppImage-Version: 1.16.0
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|dgaudin|quatrelle|latest|quatrelle-*-linux-x86_64.AppImage.zsync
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
